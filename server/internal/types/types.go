// ABOUTME: Core type definitions for OpenRuntime protocol
// ABOUTME: Includes sandbox, execution, capability, and provider types

package types

import "time"

// Runtime represents a supported execution environment
type Runtime string

const (
	RuntimePython Runtime = "python"
	RuntimeNode   Runtime = "node"
	RuntimeBash   Runtime = "bash"
	RuntimeRuby   Runtime = "ruby"
	RuntimeRust   Runtime = "rust"
	RuntimeGo     Runtime = "go"
	RuntimeJava   Runtime = "java"
	RuntimeDeno   Runtime = "deno"
)

// Region represents a geographical region
type Region string

const (
	RegionUSEast1      Region = "us-east-1"
	RegionUSWest2      Region = "us-west-2"
	RegionEUWest1      Region = "eu-west-1"
	RegionEUCentral1   Region = "eu-central-1"
	RegionAPSoutheast1 Region = "ap-southeast-1"
	RegionAPNortheast1 Region = "ap-northeast-1"
)

// SandboxState represents the lifecycle state of a sandbox
type SandboxState string

const (
	StateCreating SandboxState = "creating"
	StateStarting SandboxState = "starting"
	StateRunning  SandboxState = "running"
	StateStopping SandboxState = "stopping"
	StateStopped  SandboxState = "stopped"
	StateError    SandboxState = "error"
)

// ProviderCapabilities describes what a provider can do
type ProviderCapabilities struct {
	ID                string                `json:"id"`
	Name              string                `json:"name"`
	Region            Region                `json:"region,omitempty"`
	Features          ProviderFeatures      `json:"features"`
	Limits            ProviderLimits        `json:"limits"`
	Pricing           PricingModel          `json:"pricing"`
	LatencyMS         int                   `json:"latency_ms"`
	AvailabilitySLA   float64               `json:"availability_sla"`
}

// ProviderFeatures describes available features
type ProviderFeatures struct {
	Execution  []Runtime           `json:"execution"`
	Filesystem []string            `json:"filesystem,omitempty"`
	Network    []string            `json:"network,omitempty"`
	Terminal   []string            `json:"terminal,omitempty"`
	GPU        *GPUCapabilities    `json:"gpu,omitempty"`
}

// GPUCapabilities describes GPU availability
type GPUCapabilities struct {
	Types    []string `json:"types"`
	MemoryGB float64  `json:"memory_gb"`
}

// ProviderLimits describes resource limits
type ProviderLimits struct {
	MaxCPUCores            int `json:"max_cpu_cores"`
	MaxMemoryGB            float64 `json:"max_memory_gb"`
	MaxDiskGB              float64 `json:"max_disk_gb"`
	MaxConcurrentSandboxes int `json:"max_concurrent_sandboxes"`
}

// PricingModel describes provider pricing
type PricingModel struct {
	Model             string  `json:"model"` // per_second, per_minute, per_hour, per_execution
	CPUHour           float64 `json:"cpu_hour,omitempty"`
	MemoryGBHour      float64 `json:"memory_gb_hour,omitempty"`
	StorageGBMonth    float64 `json:"storage_gb_month,omitempty"`
	ExecutionBase     float64 `json:"execution_base,omitempty"`
}

// CapabilityFilters for discovering providers
type CapabilityFilters struct {
	Features           []string `json:"features,omitempty"`
	Runtime            Runtime  `json:"runtime,omitempty"`
	Regions            []Region `json:"regions,omitempty"`
	MaxCostPerHour     float64  `json:"max_cost_per_hour,omitempty"`
	MinAvailabilitySLA float64  `json:"min_availability_sla,omitempty"`
}

// SandboxRequirements defines what a user needs
type SandboxRequirements struct {
	Runtime          Runtime             `json:"runtime"`
	MinCPUCores      float64             `json:"min_cpu_cores,omitempty"`
	MinMemoryGB      float64             `json:"min_memory_gb,omitempty"`
	MinDiskGB        float64             `json:"min_disk_gb,omitempty"`
	FeaturesRequired []string            `json:"features_required,omitempty"`
	FeaturesOptional []string            `json:"features_optional,omitempty"`
	Constraints      *SandboxConstraints `json:"constraints,omitempty"`
}

// SandboxConstraints for cost and performance
type SandboxConstraints struct {
	MaxCostPerHour     float64  `json:"max_cost_per_hour,omitempty"`
	PreferredRegions   []Region `json:"preferred_regions,omitempty"`
	MinAvailabilitySLA float64  `json:"min_availability_sla,omitempty"`
	MaxColdStartMS     int      `json:"max_cold_start_ms,omitempty"`
}

// SandboxConfig for creating a sandbox
type SandboxConfig struct {
	TemplateID     string            `json:"template_id,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"`
	WorkingDir     string            `json:"working_dir,omitempty"`
}

// Sandbox represents a running sandbox instance
type Sandbox struct {
	ID          string            `json:"id"`
	Provider    string            `json:"provider"`
	Region      Region            `json:"region,omitempty"`
	State       SandboxState      `json:"state"`
	Runtime     Runtime           `json:"runtime,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	CostPerHour float64           `json:"cost_per_hour,omitempty"`
	Metadata    map[string]any    `json:"metadata,omitempty"`
}

// ExecutionRequest for running code or commands
type ExecutionRequest struct {
	Code           string            `json:"code,omitempty"`
	Command        string            `json:"command,omitempty"`
	Args           []string          `json:"args,omitempty"`
	Runtime        Runtime           `json:"runtime,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
}

// ExecutionResult from running code
type ExecutionResult struct {
	ExitCode   int    `json:"exit_code"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	Truncated  bool   `json:"truncated,omitempty"`
	TimedOut   bool   `json:"timed_out,omitempty"`
}

// ExecutionStream event types
type ExecutionStreamEvent struct {
	Type      string `json:"type"` // stdout, stderr, complete, error
	Data      string `json:"data,omitempty"`
	Timestamp int64  `json:"timestamp"`
	ExitCode  *int   `json:"exit_code,omitempty"`
}

// FileEntry represents a filesystem entry
type FileEntry struct {
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	IsDirectory bool      `json:"is_directory"`
	SizeBytes   int64     `json:"size_bytes,omitempty"`
	ModifiedAt  time.Time `json:"modified_at,omitempty"`
}

// PoolConfig for connection pooling
type PoolConfig struct {
	Name               string                `json:"name"`
	MinIdle            int                   `json:"min_idle"`
	MaxTotal           int                   `json:"max_total"`
	IdleTimeoutSeconds int                   `json:"idle_timeout_seconds"`
	TTLSeconds         int                   `json:"ttl_seconds"`
	ReuseStrategy      string                `json:"reuse_strategy"` // label_match, any, fifo, lifo
	EvictionPolicy     string                `json:"eviction_policy"` // lru, lfu, fifo
	Template           *SandboxRequirements  `json:"template"`
}

// Pool represents a managed pool of sandboxes
type Pool struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	Config *PoolConfig `json:"config"`
	Stats  *PoolStats  `json:"stats,omitempty"`
}

// PoolStats tracks pool metrics
type PoolStats struct {
	TotalSandboxes int `json:"total_sandboxes"`
	IdleSandboxes  int `json:"idle_sandboxes"`
	BusySandboxes  int `json:"busy_sandboxes"`
	TotalCreated   int `json:"total_created"`
	TotalReused    int `json:"total_reused"`
}

// JSON-RPC error codes
const (
	ErrorCodeNoProvider       = -32001
	ErrorCodeQuotaExceeded    = -32002
	ErrorCodeSandboxNotFound  = -32003
	ErrorCodeExecutionFailed  = -32004
)

// RPCError represents a JSON-RPC error
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *RPCError) Error() string {
	return e.Message
}
