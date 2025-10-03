# OpenRuntime Providers

This directory contains provider manifests and adapters for all supported sandbox environments.

## Provider Manifests Created

✅ **9 Complete Provider Manifests**

1. **E2B** (`e2b/manifest.yaml`) - AI-optimized, fastest cold starts
2. **Modal** (`modal/manifest.yaml`) - GPU powerhouse, ML workloads
3. **Daytona** (`daytona/manifest.yaml`) - Docker-native, dev environments
4. **Vercel** (`vercel/manifest.yaml`) - Serverless, edge deployment
5. **Cloudflare** (`cloudflare/manifest.yaml`) - Ultra-low latency, edge
6. **CodeSandbox** (`codesandbox/manifest.yaml`) - Prototyping, VSCode-like
7. **Runloop** (`runloop/manifest.yaml`) - GPU + streaming, production-ready
8. **Morph** (`morph/manifest.yaml`) - Browser-based, free tier
9. **Blaxel** (`blaxel/manifest.yaml`) - Simple API, cost-effective

## Manifest Structure

Each manifest follows the `openruntime.io/v1` specification:

```yaml
apiVersion: openruntime.io/v1
kind: ProviderManifest

metadata:
  name: provider-name
  displayName: Provider Display Name
  version: 1.0.0
  description: Short description
  website: https://provider.com
  documentation: https://provider.com/docs
  contact:
    email: support@provider.com

spec:
  capabilities:      # What the provider can do
  pricing:           # Cost model
  sla:               # Service level agreements
  regions:           # Geographical availability
  compliance:        # Certifications
  limits:            # Rate limits and quotas
  integration:       # API details
  observability:     # Metrics, logs, traces
  features:          # Advanced features
```

## Capability Highlights

### Fastest Cold Starts
- **Cloudflare**: 5ms p50 (edge isolates)
- **E2B**: 50ms p50 (AI-optimized)
- **Blaxel**: 500ms p50

### GPU Support
- **Modal**: T4, A10G, A100-40/80GB, H100 (up to 80GB VRAM)
- **Runloop**: T4, A10 (up to 24GB VRAM)

### Largest Storage
- **Modal**: 500GB
- **Daytona**: 100GB
- **E2B**: 100GB

### Best Free Tier
- **Morph**: Unlimited executions (browser-based)
- **Vercel**: 1M executions/month
- **Cloudflare**: 100K executions/month

### Multi-Language Support
- **Daytona**: Python, Node, Bash, Ruby, Rust, Go, Java
- **All Others**: Python, Node, Bash (minimum)

### Streaming Support
- **Vercel**: Native streaming ✅
- **Runloop**: Native streaming ✅
- **Cloudflare**: SSE streaming ✅
- **E2B/Modal**: Simulated (chunked)

## Provider Comparison Tools

See `PROVIDERS.md` for:
- Detailed capability matrices
- Performance benchmarks
- Cost comparisons
- Use case recommendations
- Selection guide

## Using Providers

### Explicit Provider Selection

```python
from openruntime import Runtime

# Force specific provider
sandbox = await Runtime.create(
    runtime="python",
    provider="e2b"  # or "modal", "vercel", etc.
)
```

### Automatic Selection (Recommended)

```python
# OpenRuntime selects best provider based on requirements
sandbox = await Runtime.create(
    runtime="python",
    features_required=["gpu", "filesystem"],
    constraints={
        "max_cost_per_hour": 1.50,
        "min_availability_sla": 99.5
    }
)
# Might select: Modal or Runloop (both have GPU)
```

### Cost-Optimized

```python
# Select cheapest provider meeting requirements
sandbox = await Runtime.create(
    runtime="node",
    constraints={
        "max_cost_per_hour": 0.10
    }
)
# Might select: Daytona, CodeSandbox, or Blaxel
```

## Adapter Implementation Status

| Provider | Manifest | Adapter | Tests | Status |
|----------|----------|---------|-------|--------|
| E2B | ✅ | ⏳ | ⏳ | In Progress |
| Modal | ✅ | ⏳ | ⏳ | Planned |
| Daytona | ✅ | ⏳ | ⏳ | Planned |
| Vercel | ✅ | ⏳ | ⏳ | Planned |
| Cloudflare | ✅ | ⏳ | ⏳ | Planned |
| CodeSandbox | ✅ | ⏳ | ⏳ | Planned |
| Runloop | ✅ | ⏳ | ⏳ | Planned |
| Morph | ✅ | ⏳ | ⏳ | Planned |
| Blaxel | ✅ | ⏳ | ⏳ | Planned |

## Adding a New Provider

1. **Create Manifest**: `providers/{provider}/manifest.yaml`
2. **Implement Adapter**: `providers/{provider}/adapter/main.go`
3. **Add Tests**: `providers/{provider}/adapter/main_test.go`
4. **Update Docs**: Add to `PROVIDERS.md`
5. **Submit PR**

See `spec/capabilities/provider-manifest.yaml` for the complete schema.

## Resources

- **Specification**: `../spec/openruntime.json`
- **Provider Comparison**: `../PROVIDERS.md`
- **Architecture**: `../ARCHITECTURE.md`
- **Examples**: `../examples/`

## Data Sources

Manifests compiled from:
- `cased-sandboxes` provider implementations
- `computesdk` provider packages
- `ai-sandbox-benchmark-2` benchmark results
- Official provider documentation
- Community feedback

---

Last updated: 2025-10-03
