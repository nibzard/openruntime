// ABOUTME: Capability negotiation system for matching requirements to providers
// ABOUTME: Implements scoring algorithm to find best-fit provider

package capability

import (
	"fmt"
	"math"
	"sort"

	"github.com/openruntime/openruntime/server/internal/types"
)

// Negotiator handles provider selection based on requirements
type Negotiator struct {
	providers []types.ProviderCapabilities
}

// NewNegotiator creates a capability negotiator
func NewNegotiator(providers []types.ProviderCapabilities) *Negotiator {
	return &Negotiator{
		providers: providers,
	}
}

// MatchResult contains the matched provider and scoring details
type MatchResult struct {
	Provider        types.ProviderCapabilities
	Score           float64
	DegradedFeatures []string
	EstimatedCost   float64
	Reasons         []string
}

// FindBestMatch finds the best provider for given requirements
func (n *Negotiator) FindBestMatch(req types.SandboxRequirements) (*MatchResult, error) {
	matches := n.FindMatches(req)
	if len(matches) == 0 {
		return nil, &types.RPCError{
			Code:    types.ErrorCodeNoProvider,
			Message: "No provider available matching requirements",
			Data: map[string]any{
				"requirements": req,
			},
		}
	}

	// Return the highest scoring match
	return &matches[0], nil
}

// FindMatches returns all matching providers, sorted by score
func (n *Negotiator) FindMatches(req types.SandboxRequirements) []MatchResult {
	var matches []MatchResult

	for _, provider := range n.providers {
		if match, ok := n.evaluateProvider(provider, req); ok {
			matches = append(matches, match)
		}
	}

	// Sort by score (highest first)
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})

	return matches
}

// evaluateProvider checks if a provider meets requirements and calculates score
func (n *Negotiator) evaluateProvider(
	provider types.ProviderCapabilities,
	req types.SandboxRequirements,
) (MatchResult, bool) {
	result := MatchResult{
		Provider: provider,
		Score:    0,
		Reasons:  []string{},
	}

	// 1. Check runtime support (REQUIRED)
	if !n.supportsRuntime(provider, req.Runtime) {
		return result, false
	}
	result.Score += 25
	result.Reasons = append(result.Reasons, fmt.Sprintf("Supports %s runtime", req.Runtime))

	// 2. Check required features (REQUIRED)
	for _, feature := range req.FeaturesRequired {
		if !n.hasFeature(provider, feature) {
			return result, false
		}
	}
	if len(req.FeaturesRequired) > 0 {
		result.Score += 20
		result.Reasons = append(result.Reasons, "All required features available")
	}

	// 3. Check optional features (NICE TO HAVE)
	optionalScore := 0
	for _, feature := range req.FeaturesOptional {
		if !n.hasFeature(provider, feature) {
			result.DegradedFeatures = append(result.DegradedFeatures, feature)
		} else {
			optionalScore += 5
		}
	}
	result.Score += float64(optionalScore)
	if optionalScore > 0 {
		result.Reasons = append(result.Reasons, "Optional features available")
	}

	// 4. Check resource requirements
	if req.MinCPUCores > 0 {
		if float64(provider.Limits.MaxCPUCores) < req.MinCPUCores {
			return result, false
		}
		result.Score += 10
	}

	if req.MinMemoryGB > 0 {
		if provider.Limits.MaxMemoryGB < req.MinMemoryGB {
			return result, false
		}
		result.Score += 10
	}

	if req.MinDiskGB > 0 {
		if provider.Limits.MaxDiskGB < req.MinDiskGB {
			return result, false
		}
		result.Score += 5
	}

	// 5. Check constraints
	if req.Constraints != nil {
		// Cost constraint
		estimatedCost := n.estimateCost(provider, req)
		result.EstimatedCost = estimatedCost

		if req.Constraints.MaxCostPerHour > 0 {
			if estimatedCost > req.Constraints.MaxCostPerHour {
				return result, false
			}
			// Bonus for being under budget
			costRatio := 1 - (estimatedCost / req.Constraints.MaxCostPerHour)
			result.Score += costRatio * 15
			result.Reasons = append(result.Reasons,
				fmt.Sprintf("Cost $%.4f/hr under budget", estimatedCost))
		}

		// Region preference
		if len(req.Constraints.PreferredRegions) > 0 {
			for _, preferred := range req.Constraints.PreferredRegions {
				if provider.Region == preferred {
					result.Score += 10
					result.Reasons = append(result.Reasons,
						fmt.Sprintf("In preferred region %s", preferred))
					break
				}
			}
		}

		// SLA requirement
		if req.Constraints.MinAvailabilitySLA > 0 {
			if provider.AvailabilitySLA < req.Constraints.MinAvailabilitySLA {
				return result, false
			}
			result.Score += 5
			result.Reasons = append(result.Reasons,
				fmt.Sprintf("SLA %.1f%% meets requirement", provider.AvailabilitySLA))
		}

		// Latency requirement
		if req.Constraints.MaxColdStartMS > 0 {
			if provider.LatencyMS > req.Constraints.MaxColdStartMS {
				// Penalize but don't disqualify
				result.Score -= 5
			} else {
				result.Score += 5
				result.Reasons = append(result.Reasons, "Low latency provider")
			}
		}
	}

	return result, true
}

// supportsRuntime checks if provider supports the runtime
func (n *Negotiator) supportsRuntime(provider types.ProviderCapabilities, runtime types.Runtime) bool {
	for _, r := range provider.Features.Execution {
		if r == runtime {
			return true
		}
	}
	return false
}

// hasFeature checks if provider has a specific feature
func (n *Negotiator) hasFeature(provider types.ProviderCapabilities, feature string) bool {
	// Check filesystem features
	for _, f := range provider.Features.Filesystem {
		if f == feature {
			return true
		}
	}

	// Check network features
	for _, f := range provider.Features.Network {
		if f == feature {
			return true
		}
	}

	// Check terminal features
	for _, f := range provider.Features.Terminal {
		if f == feature {
			return true
		}
	}

	// Check GPU (special case)
	if feature == "gpu" && provider.Features.GPU != nil {
		return true
	}

	return false
}

// estimateCost calculates estimated hourly cost
func (n *Negotiator) estimateCost(
	provider types.ProviderCapabilities,
	req types.SandboxRequirements,
) float64 {
	cost := 0.0

	// CPU cost
	cpuCores := math.Max(req.MinCPUCores, 1.0)
	cost += cpuCores * provider.Pricing.CPUHour

	// Memory cost
	memoryGB := math.Max(req.MinMemoryGB, 0.5)
	cost += memoryGB * provider.Pricing.MemoryGBHour

	// Base execution cost
	if provider.Pricing.ExecutionBase > 0 {
		// Assume continuous execution for hourly estimate
		cost += provider.Pricing.ExecutionBase * 3600 // per second * 3600 seconds
	}

	return cost
}

// FilterByCapabilities filters providers based on filters
func (n *Negotiator) FilterByCapabilities(filters types.CapabilityFilters) []types.ProviderCapabilities {
	var filtered []types.ProviderCapabilities

	for _, provider := range n.providers {
		if n.matchesFilters(provider, filters) {
			filtered = append(filtered, provider)
		}
	}

	return filtered
}

// matchesFilters checks if provider matches capability filters
func (n *Negotiator) matchesFilters(provider types.ProviderCapabilities, filters types.CapabilityFilters) bool {
	// Runtime filter
	if filters.Runtime != "" {
		if !n.supportsRuntime(provider, filters.Runtime) {
			return false
		}
	}

	// Features filter
	for _, feature := range filters.Features {
		if !n.hasFeature(provider, feature) {
			return false
		}
	}

	// Region filter
	if len(filters.Regions) > 0 {
		matched := false
		for _, region := range filters.Regions {
			if provider.Region == region {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// Cost filter (rough estimate)
	if filters.MaxCostPerHour > 0 {
		estimatedCost := provider.Pricing.CPUHour + provider.Pricing.MemoryGBHour
		if estimatedCost > filters.MaxCostPerHour {
			return false
		}
	}

	// SLA filter
	if filters.MinAvailabilitySLA > 0 {
		if provider.AvailabilitySLA < filters.MinAvailabilitySLA {
			return false
		}
	}

	return true
}
