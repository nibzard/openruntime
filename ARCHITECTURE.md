# OpenRuntime Architecture

## Executive Summary

OpenRuntime is a protocol-first, universal standard for compute sandboxes that solves the fragmentation problem in the sandbox ecosystem. It provides a single, production-ready API that works across providers (E2B, Modal, Vercel, etc.) with built-in pooling, retry, circuit breakers, and observability.

## Core Innovations

### 1. Capability Negotiation Protocol

**Problem**: Current solutions require manual provider selection with no automatic matching.

**Solution**: Netflix-style capability negotiation that automatically finds the best provider.

```json
{
  "requirements": {
    "runtime": "python",
    "min_memory_gb": 4,
    "features_required": ["filesystem", "terminal"],
    "features_optional": ["gpu"],
    "constraints": {
      "max_cost_per_hour": 0.50,
      "min_availability_sla": 99.9
    }
  }
}
```

**Scoring Algorithm**:
- Runtime support: +25 points
- Required features: +20 points
- Optional features: +5 each
- Resource availability: +10 points
- Cost efficiency: +15 points (proportional to budget)
- Region match: +10 points
- SLA compliance: +5 points

Implementation: `server/internal/capability/negotiator.go`

### 2. Production-Grade Connection Pooling

**Features**:
- **LRU Eviction**: Least-recently-used sandboxes evicted when pool is full
- **TTL Management**: Automatic cleanup of expired sandboxes
- **Label-Based Reuse**: Smart reuse based on label matching
- **Configurable Strategies**: FIFO, LIFO, label-match
- **Idle Timeout**: Destroy sandboxes after inactivity period

**Configuration**:
```json
{
  "pool_config": {
    "min_idle": 2,
    "max_total": 10,
    "idle_timeout_seconds": 600,
    "ttl_seconds": 3600,
    "reuse_strategy": "label_match",
    "eviction_policy": "lru"
  }
}
```

**Implementation Details**:
- Thread-safe with RWMutex
- Label index for O(1) lookup
- Background cleanup goroutine
- Graceful shutdown with 30s timeout

Location: `server/internal/pool/pool.go`

### 3. OpenRPC-Based Protocol

**Why OpenRPC?**
- Machine-readable specification (like OpenAPI but for JSON-RPC)
- Auto-generates SDKs for all languages
- Built-in documentation
- Contract-first development

**Key Methods**:

1. **capabilities.list** - Discover available providers
2. **sandbox.create** - Create with capability negotiation
3. **sandbox.execute** - Run code
4. **sandbox.execute.stream** - Stream output via SSE
5. **filesystem.{read,write,list}** - File operations
6. **pool.{create,acquire,release}** - Connection pooling

**Transport**:
- HTTP/2 for efficiency
- WebSocket for streaming
- Server-Sent Events for real-time output

Location: `spec/openruntime.json`

## Architecture Layers

```
┌─────────────────────────────────────────────────────────┐
│ L4: Application Layer                                   │
│ ┌─────────┐ ┌─────────┐ ┌──────┐ ┌────────┐           │
│ │ Next.js │ │ Django  │ │  CLI │ │Jupyter │           │
│ └─────────┘ └─────────┘ └──────┘ └────────┘           │
└─────────────────────┬───────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────┐
│ L3: SDK Layer (Auto-Generated from OpenRPC)             │
│ ┌────────┐ ┌────────────┐ ┌──────┐ ┌────────┐         │
│ │ Python │ │ TypeScript │ │  Go  │ │  Rust  │         │
│ └────────┘ └────────────┘ └──────┘ └────────┘         │
│ • Connection pooling built-in                           │
│ • Retry + circuit breakers                              │
│ • Secret management                                     │
│ • OpenTelemetry hooks                                   │
└─────────────────────┬───────────────────────────────────┘
                      │ JSON-RPC 2.0
┌─────────────────────▼───────────────────────────────────┐
│ L2: Control Plane (Go Reference Server)                 │
│ ┌──────────────┐ ┌──────────┐ ┌────────────┐          │
│ │ Capability   │ │ Router   │ │ Cost       │          │
│ │ Negotiator   │ │          │ │ Optimizer  │          │
│ └──────────────┘ └──────────┘ └────────────┘          │
│ ┌──────────────┐ ┌──────────┐ ┌────────────┐          │
│ │ Pool Manager │ │ Retry    │ │ Metrics    │          │
│ │              │ │ Handler  │ │ Collector  │          │
│ └──────────────┘ └──────────┘ └────────────┘          │
└─────────────────────┬───────────────────────────────────┘
                      │ Plugin API (gRPC)
┌─────────────────────▼───────────────────────────────────┐
│ L1: Provider Adapters (WebAssembly + gRPC)              │
│ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐       │
│ │   E2B   │ │  Modal  │ │ Vercel  │ │ Custom  │       │
│ │ Adapter │ │ Adapter │ │ Adapter │ │ Adapter │       │
│ └─────────┘ └─────────┘ └─────────┘ └─────────┘       │
└─────────────────────────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────┐
│ L0: Provider Infrastructure                             │
│ E2B Cloud • Modal Labs • Vercel Runtime • Custom        │
└─────────────────────────────────────────────────────────┘
```

## Core Components

### Capability Negotiator

**Purpose**: Match user requirements to best provider.

**Algorithm**:
1. Filter providers by required features
2. Score each provider based on multiple factors
3. Return ranked list of matches
4. Identify degraded features (optional features not available)

**Key Features**:
- Multi-factor scoring (cost, latency, SLA, region)
- Configurable weights
- Detailed reasoning for selection
- Fallback handling

**Code**: `server/internal/capability/negotiator.go`

### Connection Pool

**Purpose**: Reuse sandboxes to reduce cold-start latency and costs.

**Design Patterns**:
- **Object Pool Pattern**: Manage reusable resources
- **Label-Based Routing**: Match sandboxes by labels
- **LRU Cache**: Evict least-recently-used when full
- **TTL Expiration**: Automatic lifecycle management

**Thread Safety**:
```go
type Pool struct {
    mu              sync.RWMutex
    sandboxes       map[string]*PoolEntry
    idleSandboxes   map[string]struct{}
    busySandboxes   map[string]struct{}
    labelIndex      map[string]map[string]struct{}
}
```

**Label Index**:
- O(1) lookup for label-based reuse
- Intersection algorithm for multi-label matching
- Automatic index maintenance

**Code**: `server/internal/pool/pool.go`

### Type System

**Core Types**:
- **Runtime**: Python, Node, Bash, Rust, Go, Java, Deno
- **Region**: us-east-1, eu-west-1, ap-southeast-1, etc.
- **SandboxState**: creating, starting, running, stopping, stopped, error
- **ProviderCapabilities**: Feature declaration
- **SandboxRequirements**: User needs
- **ExecutionResult**: Command output

**JSON-RPC Errors**:
- `-32001`: NoProviderAvailable
- `-32002`: QuotaExceeded
- `-32003`: SandboxNotFound
- `-32004`: ExecutionFailed

**Code**: `server/internal/types/types.go`

## Provider Integration

### Provider Manifest

Providers declare capabilities via YAML manifest:

```yaml
apiVersion: openruntime.io/v1
kind: ProviderManifest

spec:
  capabilities:
    execution:
      runtimes: [python, node, bash]
      streaming: true
    filesystem:
      operations: [read, write, mkdir, list, snapshot]
    compute:
      cpu:
        max_cores: 32
      memory:
        max_gb: 128
  pricing:
    model: per_second
    rates:
      cpu_core_hour: 0.05
      memory_gb_hour: 0.01
  sla:
    availability: 99.9
    latency:
      cold_start_p99: 200
```

### Adapter Interface

Providers implement a standard gRPC interface:

```protobuf
service ProviderAdapter {
  rpc CreateSandbox(CreateRequest) returns (Sandbox);
  rpc Execute(ExecuteRequest) returns (ExecutionResult);
  rpc StreamExecute(ExecuteRequest) returns (stream Output);
  rpc Destroy(DestroyRequest) returns (Empty);
}
```

### WebAssembly Support

**Benefits**:
- Sandboxed provider code
- Portable across platforms
- Hot-reload capabilities
- Security isolation

## Production Patterns

### 1. Retry Logic

**Strategy**: Exponential backoff with jitter

```
attempt_delay = base_delay * (exponential_base ^ attempt)
jitter = delay * random(0, 0.25)
final_delay = min(delay + jitter, max_delay)
```

**Retryable Errors**:
- ProviderUnavailable
- RateLimitExceeded
- TemporaryFailure

**Non-Retryable Errors**:
- AuthenticationFailed
- QuotaExceeded
- SandboxNotFound

### 2. Circuit Breaker

**States**:
- **CLOSED**: Normal operation
- **OPEN**: Failures exceeded threshold, fail fast
- **HALF-OPEN**: Testing recovery with limited requests

**Configuration**:
```yaml
circuit_breaker:
  failure_threshold: 5      # Open after 5 failures
  recovery_timeout: 60      # Wait 60s before testing
  half_open_requests: 1     # Allow 1 request in half-open
  success_threshold: 1      # Close after 1 success
```

### 3. Secret Management

**Features**:
- Secret references: `env: { API_KEY: "secret:api_key_v1" }`
- Vault integration (HashiCorp, AWS Secrets Manager)
- Automatic rotation
- Output masking

**Masking**:
```go
// Automatically masks in logs and output
if strings.Contains(key, "PASSWORD") ||
   strings.Contains(key, "TOKEN") ||
   strings.Contains(key, "SECRET") {
    masked = value[:2] + "***" + value[len(value)-2:]
}
```

### 4. Observability

**OpenTelemetry Native**:

**Traces**:
```
runtime.sandbox.create
  ├─ capability.negotiate (25ms)
  ├─ provider.e2b.create (150ms)
  └─ pool.register (5ms)
```

**Metrics**:
```
runtime_sandbox_create_duration_seconds{provider="e2b"}
runtime_sandbox_active_count{provider="e2b",template="python"}
runtime_execution_errors_total{error_type="timeout"}
runtime_cost_total_usd{cost_center="engineering"}
```

**Logs** (Structured JSON):
```json
{
  "timestamp": "2025-10-03T10:24:00Z",
  "level": "info",
  "message": "sandbox_created",
  "sandbox_id": "sbx_123",
  "provider": "e2b",
  "cost_per_hour": 0.25,
  "trace_id": "abc123"
}
```

## Comparison to Existing Solutions

### vs cased-sandboxes (Python)

**OpenRuntime Advantages**:
- ✅ Protocol-first (language-agnostic)
- ✅ Capability negotiation
- ✅ Cost awareness
- ✅ Provider marketplace
- ✅ WebAssembly adapters

**Shares**:
- ✅ Connection pooling with LRU
- ✅ Circuit breakers + retry
- ✅ Secret masking
- ✅ Label-based reuse

### vs computesdk (TypeScript)

**OpenRuntime Advantages**:
- ✅ Protocol-based (not SDK-specific)
- ✅ Connection pooling
- ✅ Capability negotiation
- ✅ Multi-language support
- ✅ Production resilience patterns

**Shares**:
- ✅ Provider abstraction
- ✅ Type safety
- ✅ Web framework integration
- ✅ Factory pattern

### Unique to OpenRuntime

1. **Protocol-First**: OpenRPC spec generates everything
2. **Capability Negotiation**: Automatic provider matching
3. **Cost Optimizer**: Route based on cost constraints
4. **Provider Marketplace**: Certified providers registry
5. **WebAssembly Plugins**: Portable, sandboxed adapters
6. **Multi-Tenancy**: Built-in RBAC and quotas
7. **Audit Logging**: Compliance-ready tracking

## Next Steps

### Phase 1 (Current)
- [x] OpenRPC specification
- [x] Type system
- [x] Capability negotiator
- [x] Connection pool
- [ ] Retry + circuit breaker
- [ ] E2B adapter
- [ ] Reference server

### Phase 2
- [ ] Python SDK generator
- [ ] TypeScript SDK generator
- [ ] Go SDK
- [ ] Next.js integration
- [ ] Django middleware

### Phase 3
- [ ] Provider marketplace
- [ ] Cost optimizer
- [ ] Cross-provider migration
- [ ] Enterprise features (RBAC, SSO, audit)

## File Structure

```
openruntime/
├── spec/
│   ├── openruntime.json              # OpenRPC specification
│   └── capabilities/
│       └── provider-manifest.yaml    # Provider capability schema
├── server/                            # Go reference server
│   ├── internal/
│   │   ├── types/types.go            # Core types
│   │   ├── capability/negotiator.go  # Capability matching
│   │   ├── pool/pool.go              # Connection pooling
│   │   ├── retry/                    # Retry + circuit breaker
│   │   └── api/                      # JSON-RPC handlers
│   └── cmd/main.go                   # Server entrypoint
├── providers/
│   ├── e2b/
│   │   ├── manifest.yaml             # E2B capabilities
│   │   └── adapter/                  # E2B adapter
│   └── modal/
│       └── manifest.yaml
└── sdk/                              # Auto-generated SDKs
    ├── python/
    ├── typescript/
    └── go/
```

## Design Principles

1. **Protocol-First**: Spec drives implementation
2. **Production-Ready**: Built-in resilience patterns
3. **Cost-Aware**: Route based on cost constraints
4. **Observable**: OpenTelemetry native
5. **Secure**: mTLS, secrets, audit logs
6. **Extensible**: WebAssembly plugins
7. **Type-Safe**: Generated SDKs with full types
8. **Cloud-Native**: K8s ready, 12-factor

## Success Metrics

- **Adoption**: 3+ major providers supporting OpenRuntime
- **Community**: 10,000+ GitHub stars
- **Production**: 100+ companies using in production
- **Performance**: Sub-100ms p99 latency
- **Reliability**: 99.9% uptime SLA
- **Cost Savings**: 30%+ reduction via intelligent routing

---

Built with lessons learned from analyzing cased-sandboxes and computesdk.
