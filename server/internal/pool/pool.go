// ABOUTME: Connection pool implementation with LRU eviction and TTL
// ABOUTME: Provides sandbox reuse with label matching and lifecycle management

package pool

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/openruntime/openruntime/server/internal/types"
)

var (
	ErrPoolFull     = errors.New("pool is at maximum capacity")
	ErrPoolTimeout  = errors.New("timeout acquiring sandbox from pool")
	ErrPoolClosed   = errors.New("pool is closed")
)

// PoolEntry represents a sandbox in the pool with metadata
type PoolEntry struct {
	Sandbox      *types.Sandbox
	Labels       map[string]string
	CreatedAt    time.Time
	LastAccessed time.Time
	AccessCount  int
	IsIdle       bool
}

// SandboxProvider interface for pool operations
type SandboxProvider interface {
	CreateSandbox(ctx context.Context, req types.SandboxRequirements, config *types.SandboxConfig) (*types.Sandbox, error)
	DestroySandbox(ctx context.Context, sandboxID string) error
}

// Pool manages a collection of sandboxes for reuse
type Pool struct {
	config   *types.PoolConfig
	provider SandboxProvider

	mu              sync.RWMutex
	sandboxes       map[string]*PoolEntry
	idleSandboxes   map[string]struct{}
	busySandboxes   map[string]struct{}
	labelIndex      map[string]map[string]struct{} // label -> sandbox IDs

	stats struct {
		TotalCreated int
		TotalReused  int
		TotalEvicted int
	}

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// New creates a new sandbox pool
func New(config *types.PoolConfig, provider SandboxProvider) (*Pool, error) {
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid pool config: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	p := &Pool{
		config:        config,
		provider:      provider,
		sandboxes:     make(map[string]*PoolEntry),
		idleSandboxes: make(map[string]struct{}),
		busySandboxes: make(map[string]struct{}),
		labelIndex:    make(map[string]map[string]struct{}),
		ctx:           ctx,
		cancel:        cancel,
	}

	// Start cleanup goroutine
	p.wg.Add(1)
	go p.cleanupLoop()

	return p, nil
}

// Acquire gets a sandbox from the pool or creates a new one
func (p *Pool) Acquire(ctx context.Context, labels map[string]string, timeout time.Duration) (*types.Sandbox, error) {
	deadline := time.Now().Add(timeout)

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-p.ctx.Done():
			return nil, ErrPoolClosed
		default:
		}

		if time.Now().After(deadline) {
			return nil, ErrPoolTimeout
		}

		p.mu.Lock()

		// Try to find reusable sandbox
		if p.config.ReuseStrategy == "label_match" && len(labels) > 0 {
			if sandbox := p.findReusableLocked(labels); sandbox != nil {
				p.markBusyLocked(sandbox.ID)
				p.mu.Unlock()
				return sandbox, nil
			}
		}

		// Check if we can create a new sandbox
		if len(p.sandboxes) < p.config.MaxTotal {
			// Create new sandbox
			p.mu.Unlock()
			sandbox, err := p.createSandbox(ctx, labels)
			if err != nil {
				return nil, err
			}
			return sandbox, nil
		}

		// Try to evict an idle sandbox
		if evicted := p.evictIdleLocked(); evicted != nil {
			sandboxID := evicted.Sandbox.ID
			p.mu.Unlock()

			// Destroy evicted sandbox
			if err := p.provider.DestroySandbox(ctx, sandboxID); err != nil {
				// Log error but continue
			}
			p.stats.TotalEvicted++

			// Retry acquire
			continue
		}

		p.mu.Unlock()

		// Pool is full and no idle sandboxes, wait a bit
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
			// Retry
		}
	}
}

// Release returns a sandbox to the pool
func (p *Pool) Release(sandboxID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	entry, exists := p.sandboxes[sandboxID]
	if !exists {
		return fmt.Errorf("sandbox %s not in pool", sandboxID)
	}

	entry.IsIdle = true
	entry.LastAccessed = time.Now()

	delete(p.busySandboxes, sandboxID)
	p.idleSandboxes[sandboxID] = struct{}{}

	// Check if we have too many idle sandboxes
	maxIdle := p.config.MaxTotal / 2 // Keep max 50% idle
	if len(p.idleSandboxes) > maxIdle {
		if evicted := p.evictIdleLocked(); evicted != nil {
			// Destroy in background
			go func() {
				if err := p.provider.DestroySandbox(p.ctx, evicted.Sandbox.ID); err != nil {
					// Log error
				}
			}()
		}
	}

	return nil
}

// Destroy removes a sandbox from the pool and destroys it
func (p *Pool) Destroy(ctx context.Context, sandboxID string) error {
	p.mu.Lock()
	entry := p.sandboxes[sandboxID]
	if entry != nil {
		p.removeLocked(sandboxID)
	}
	p.mu.Unlock()

	if entry == nil {
		return fmt.Errorf("sandbox %s not found in pool", sandboxID)
	}

	return p.provider.DestroySandbox(ctx, sandboxID)
}

// Close shuts down the pool and destroys all sandboxes
func (p *Pool) Close() error {
	p.cancel()
	p.wg.Wait()

	p.mu.Lock()
	sandboxIDs := make([]string, 0, len(p.sandboxes))
	for id := range p.sandboxes {
		sandboxIDs = append(sandboxIDs, id)
	}
	p.mu.Unlock()

	// Destroy all sandboxes
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, id := range sandboxIDs {
		if err := p.provider.DestroySandbox(ctx, id); err != nil {
			// Log error but continue
		}
	}

	return nil
}

// Stats returns current pool statistics
func (p *Pool) Stats() types.PoolStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return types.PoolStats{
		TotalSandboxes: len(p.sandboxes),
		IdleSandboxes:  len(p.idleSandboxes),
		BusySandboxes:  len(p.busySandboxes),
		TotalCreated:   p.stats.TotalCreated,
		TotalReused:    p.stats.TotalReused,
	}
}

// Private methods

func (p *Pool) createSandbox(ctx context.Context, labels map[string]string) (*types.Sandbox, error) {
	// Create sandbox using template requirements
	sandbox, err := p.provider.CreateSandbox(ctx, *p.config.Template, &types.SandboxConfig{
		Labels: labels,
	})
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	entry := &PoolEntry{
		Sandbox:      sandbox,
		Labels:       labels,
		CreatedAt:    time.Now(),
		LastAccessed: time.Now(),
		AccessCount:  1,
		IsIdle:       false,
	}

	p.sandboxes[sandbox.ID] = entry
	p.busySandboxes[sandbox.ID] = struct{}{}

	// Update label index
	for key, value := range labels {
		labelKey := fmt.Sprintf("%s:%s", key, value)
		if p.labelIndex[labelKey] == nil {
			p.labelIndex[labelKey] = make(map[string]struct{})
		}
		p.labelIndex[labelKey][sandbox.ID] = struct{}{}
	}

	p.stats.TotalCreated++

	return sandbox, nil
}

func (p *Pool) findReusableLocked(labels map[string]string) *types.Sandbox {
	// Build label keys to search
	labelKeys := make([]string, 0, len(labels))
	for key, value := range labels {
		labelKeys = append(labelKeys, fmt.Sprintf("%s:%s", key, value))
	}

	if len(labelKeys) == 0 {
		return nil
	}

	// Find sandboxes with ALL matching labels (intersection)
	var candidateIDs map[string]struct{}
	for i, labelKey := range labelKeys {
		sandboxIDs := p.labelIndex[labelKey]
		if sandboxIDs == nil {
			return nil
		}

		if i == 0 {
			candidateIDs = make(map[string]struct{}, len(sandboxIDs))
			for id := range sandboxIDs {
				candidateIDs[id] = struct{}{}
			}
		} else {
			// Intersection
			for id := range candidateIDs {
				if _, exists := sandboxIDs[id]; !exists {
					delete(candidateIDs, id)
				}
			}
		}
	}

	// Find an idle sandbox from candidates
	var mostRecentlyUsed *PoolEntry
	var mostRecentTime time.Time

	for id := range candidateIDs {
		if _, isIdle := p.idleSandboxes[id]; !isIdle {
			continue
		}

		entry := p.sandboxes[id]
		if mostRecentlyUsed == nil || entry.LastAccessed.After(mostRecentTime) {
			mostRecentlyUsed = entry
			mostRecentTime = entry.LastAccessed
		}
	}

	if mostRecentlyUsed != nil {
		mostRecentlyUsed.AccessCount++
		mostRecentlyUsed.LastAccessed = time.Now()
		p.stats.TotalReused++
		return mostRecentlyUsed.Sandbox
	}

	return nil
}

func (p *Pool) markBusyLocked(sandboxID string) {
	entry := p.sandboxes[sandboxID]
	if entry != nil {
		entry.IsIdle = false
		delete(p.idleSandboxes, sandboxID)
		p.busySandboxes[sandboxID] = struct{}{}
	}
}

func (p *Pool) evictIdleLocked() *PoolEntry {
	if len(p.idleSandboxes) == 0 {
		return nil
	}

	// Find LRU (least recently used) idle sandbox
	var lruEntry *PoolEntry
	var lruTime time.Time

	for id := range p.idleSandboxes {
		entry := p.sandboxes[id]
		if lruEntry == nil || entry.LastAccessed.Before(lruTime) {
			lruEntry = entry
			lruTime = entry.LastAccessed
		}
	}

	if lruEntry != nil {
		p.removeLocked(lruEntry.Sandbox.ID)
	}

	return lruEntry
}

func (p *Pool) removeLocked(sandboxID string) {
	entry := p.sandboxes[sandboxID]
	if entry == nil {
		return
	}

	// Remove from collections
	delete(p.sandboxes, sandboxID)
	delete(p.idleSandboxes, sandboxID)
	delete(p.busySandboxes, sandboxID)

	// Remove from label index
	for key, value := range entry.Labels {
		labelKey := fmt.Sprintf("%s:%s", key, value)
		if idSet := p.labelIndex[labelKey]; idSet != nil {
			delete(idSet, sandboxID)
			if len(idSet) == 0 {
				delete(p.labelIndex, labelKey)
			}
		}
	}
}

func (p *Pool) cleanupLoop() {
	defer p.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			p.cleanupExpired()
		}
	}
}

func (p *Pool) cleanupExpired() {
	now := time.Now()

	p.mu.Lock()
	var toDestroy []string

	for id, entry := range p.sandboxes {
		// Check TTL
		if entry.CreatedAt.Add(time.Duration(p.config.TTLSeconds) * time.Second).Before(now) {
			toDestroy = append(toDestroy, id)
			p.removeLocked(id)
			continue
		}

		// Check idle timeout
		if entry.IsIdle {
			idleTimeout := time.Duration(p.config.IdleTimeoutSeconds) * time.Second
			if entry.LastAccessed.Add(idleTimeout).Before(now) {
				toDestroy = append(toDestroy, id)
				p.removeLocked(id)
			}
		}
	}

	p.mu.Unlock()

	// Destroy expired sandboxes
	for _, id := range toDestroy {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := p.provider.DestroySandbox(ctx, id); err != nil {
			// Log error
		}
		cancel()
	}
}

func validateConfig(config *types.PoolConfig) error {
	if config.MaxTotal <= 0 {
		return errors.New("max_total must be positive")
	}
	if config.MinIdle < 0 {
		return errors.New("min_idle cannot be negative")
	}
	if config.MinIdle > config.MaxTotal {
		return errors.New("min_idle cannot exceed max_total")
	}
	if config.Template == nil {
		return errors.New("template is required")
	}
	return nil
}
