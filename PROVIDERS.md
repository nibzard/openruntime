# OpenRuntime Provider Ecosystem

Complete reference for all supported sandbox providers with detailed capability comparisons.

## Quick Reference

| Provider | Best For | Pricing Model | GPU | Cold Start | Key Strength |
|----------|----------|---------------|-----|------------|--------------|
| **E2B** | AI agents | Per-second | ❌ | ~50ms | Fast, AI-optimized |
| **Modal** | ML workloads | Per-second | ✅ H100 | ~2s | Massive GPU support |
| **Daytona** | Dev environments | Per-hour | ❌ | ~3s | Docker-native |
| **Vercel** | Serverless functions | Per-execution | ❌ | ~100ms | Edge deployment |
| **Cloudflare** | Edge compute | Per-execution | ❌ | ~5ms | Ultra-low latency |
| **CodeSandbox** | Prototyping | Per-hour | ❌ | ~1.5s | VSCode-like |
| **Runloop** | AI workflows | Per-second | ✅ A10 | ~800ms | GPU + streaming |
| **Morph** | Browser-based | Free | ❌ | ~1s | Client-side |
| **Blaxel** | General compute | Per-execution | ❌ | ~500ms | Simple API |

## Detailed Provider Capabilities

### E2B (e2b.dev)

**Overview**: AI-optimized sandbox environments with sub-100ms cold starts.

**Strengths**:
- ⚡ Fastest cold starts (50ms p50)
- 🤖 Built for AI agents
- ✅ Excellent Python support
- ✅ WebSocket terminal
- ✅ Snapshot support

**Limitations**:
- ❌ No GPU support
- ❌ No streaming execution (simulated)
- 💰 Higher per-second cost ($0.05/core-hour)

**Ideal For**: AI coding agents, chatbots with code execution, rapid prototyping

**Manifest**: `providers/e2b/manifest.yaml`

---

### Modal (modal.com)

**Overview**: Serverless container platform optimized for compute-intensive workloads.

**Strengths**:
- 🚀 Massive GPU support (H100, A100-80GB)
- 💪 High memory (up to 768GB)
- 🔄 Auto-scaling (0-1000 instances)
- 📦 Large storage (500GB)
- ✅ Both Python and Node.js

**Limitations**:
- 🐢 Slower cold starts (2-8s)
- ❌ No streaming (simulated)
- 💰 Higher GPU costs (~$1.10/hr for T4)

**Ideal For**: ML training, batch processing, GPU-accelerated compute, data pipelines

**Manifest**: `providers/modal/manifest.yaml`

---

### Daytona (daytona.io)

**Overview**: Standardized development environments for cloud workloads.

**Strengths**:
- 🐳 Docker-native (use any image)
- 🔧 Multi-language support
- 🌐 VPN support
- ✅ Snapshot support
- 💰 Competitive pricing ($0.04/core-hour)

**Limitations**:
- 🐢 Slower cold starts (3-10s)
- ❌ No GPU
- 📊 Limited observability

**Ideal For**: Development environments, multi-language projects, Docker-based workflows

**Manifest**: `providers/daytona/manifest.yaml`

---

### Vercel Sandboxes (vercel.com)

**Overview**: Secure execution environments integrated with Vercel's serverless platform.

**Strengths**:
- ⚡ Fast cold starts (~100ms)
- 🌍 Global edge deployment
- 🔄 Native streaming support
- 💰 Very generous free tier (1M executions/month)
- 📊 OpenTelemetry integration

**Limitations**:
- 💾 Limited storage (10GB max)
- ❌ Ephemeral filesystem
- 🔒 OAuth2 only (no API keys)

**Ideal For**: Serverless functions, edge computing, frontend applications

**Manifest**: `providers/vercel/manifest.yaml`

---

### Cloudflare Workers (cloudflare.com)

**Overview**: Edge compute platform with V8 isolates for ultra-low latency.

**Strengths**:
- ⚡⚡ Ultra-fast cold starts (5ms p50)
- 🌐 300+ edge locations worldwide
- 💰 Free egress bandwidth
- 🔄 SSE streaming support
- ✅ 99.99% SLA

**Limitations**:
- 💾 Limited memory (128MB per worker)
- 🔒 Single-threaded V8 isolates
- 📦 Limited filesystem (Workers KV)
- ❌ No GPU

**Ideal For**: Edge functions, API gateways, real-time applications, global distribution

**Manifest**: `providers/cloudflare/manifest.yaml`

---

### CodeSandbox (codesandbox.io)

**Overview**: Online code editor and prototyping tool with sandbox environments.

**Strengths**:
- 🎨 VSCode-like interface
- 👁️ File watching support
- ✅ WebSocket terminal
- 📦 Project persistence
- 🆓 Generous free tier

**Limitations**:
- 🐢 Slower cold starts (1.5-5s)
- 🐢 Very slow cleanup (5+ seconds)
- 💾 Limited to 20GB storage
- ❌ No GPU

**Ideal For**: Prototyping, education, collaborative coding, portfolio projects

**Manifest**: `providers/codesandbox/manifest.yaml`

---

### Runloop (runloop.ai)

**Overview**: Serverless code execution platform with GPU and streaming support.

**Strengths**:
- 🚀 GPU support (T4, A10)
- 🔄 Native streaming
- 💪 High memory (64GB max)
- 📊 Full observability (OpenTelemetry, Prometheus)
- ✅ SOC2 compliant

**Limitations**:
- 💰 Moderate pricing ($0.048/core-hour)
- 📦 Medium storage (50GB max)

**Ideal For**: AI workflows, GPU-accelerated tasks, production workloads with observability

**Manifest**: `providers/runloop/manifest.yaml`

---

### Morph (morph.so)

**Overview**: Browser-based sandbox environment for client-side code execution.

**Strengths**:
- 🆓 Completely free
- 🌐 Client-side execution
- ⚡ Reasonable cold starts (~1s)

**Limitations**:
- 💾 Very limited storage (1GB)
- 🔒 Browser security constraints
- ❌ No background jobs
- ❌ Limited concurrent sandboxes (5)
- 📉 Lower SLA (95%)

**Ideal For**: Client-side tools, education, demos, free-tier projects

**Manifest**: `providers/morph/manifest.yaml`

---

### Blaxel (blaxel.com)

**Overview**: Cloud-based code execution environment with simple API.

**Strengths**:
- ⚡ Fast cold starts (~500ms)
- 💰 Competitive per-execution pricing
- 🔄 Auto-scaling
- 📈 Good rate limits

**Limitations**:
- ❌ No GPU
- 💾 Limited storage (10GB)
- ❌ No snapshots
- 📊 Basic observability

**Ideal For**: Simple compute tasks, batch processing, cost-sensitive workloads

**Manifest**: `providers/blaxel/manifest.yaml`

---

## Capability Matrix

### Execution Features

| Provider | Python | Node | Bash | Rust | Go | Java | Streaming | Timeout |
|----------|--------|------|------|------|----|----|-----------|---------|
| E2B | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | Simulated | 3600s |
| Modal | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | Simulated | 86400s |
| Daytona | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | 7200s |
| Vercel | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ Native | 900s |
| Cloudflare | ❌ | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ SSE | 900s |
| CodeSandbox | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ | 3600s |
| Runloop | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | ✅ Native | 900s |
| Morph | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ | 300s |
| Blaxel | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ | 600s |

### Filesystem & Storage

| Provider | Read | Write | Watch | Snapshot | Max Storage | Persistent |
|----------|------|-------|-------|----------|-------------|------------|
| E2B | ✅ | ✅ | ✅ | ✅ | 100GB | ✅ |
| Modal | ✅ | ✅ | ❌ | ✅ | 500GB | ✅ |
| Daytona | ✅ | ✅ | ❌ | ✅ | 100GB | ✅ |
| Vercel | ✅ | ✅ | ❌ | ❌ | 10GB | ❌ |
| Cloudflare | ✅ | ✅ | ❌ | ❌ | 1GB | ✅ KV |
| CodeSandbox | ✅ | ✅ | ✅ | ✅ | 20GB | ✅ |
| Runloop | ✅ | ✅ | ❌ | ✅ | 50GB | ✅ |
| Morph | ✅ | ✅ | ❌ | ❌ | 1GB | ❌ |
| Blaxel | ✅ | ✅ | ❌ | ❌ | 10GB | ❌ |

### Compute Resources

| Provider | Max CPU | Max Memory | Max Disk | GPU Types | Max GPU Memory |
|----------|---------|------------|----------|-----------|----------------|
| E2B | 32 cores | 128GB | 100GB | None | N/A |
| Modal | 96 cores | 768GB | 500GB | T4, A10G, A100, H100 | 80GB |
| Daytona | 32 cores | 128GB | 100GB | None | N/A |
| Vercel | 4 cores | 3GB | 10GB | None | N/A |
| Cloudflare | 1 core* | 128MB | 1GB | None | N/A |
| CodeSandbox | 4 cores | 8GB | 20GB | None | N/A |
| Runloop | 16 cores | 64GB | 50GB | T4, A10 | 24GB |
| Morph | 2 cores | 2GB | 1GB | None | N/A |
| Blaxel | 4 cores | 8GB | 10GB | None | N/A |

*Cloudflare Workers are single-threaded V8 isolates

### Pricing Comparison (Base Compute)

| Provider | Model | CPU/Core/Hour | Memory/GB/Hour | Free Tier |
|----------|-------|---------------|----------------|-----------|
| E2B | Per-second | $0.05 | $0.01 | 100 CPU-hrs |
| Modal | Per-second | $0.06 | $0.0075 | 30 CPU-hrs |
| Daytona | Per-hour | $0.04 | $0.005 | 100 CPU-hrs |
| Vercel | Per-execution | $0.18/GB-hr | Included | 1M executions |
| Cloudflare | Per-execution | $0.02/M CPU-ms | Included | 100K executions |
| CodeSandbox | Per-hour | $0.03 | $0.004 | 20 CPU-hrs |
| Runloop | Per-second | $0.048 | $0.006 | 50 CPU-hrs |
| Morph | Free | $0.00 | $0.00 | Unlimited* |
| Blaxel | Per-execution | $0.04 | $0.005 | 1K executions |

*Morph has concurrency limits (5 sandboxes)

### Performance Benchmarks

Based on ai-sandbox-benchmark-2 results (test_list_directory):

| Provider | Workspace Creation | Code Execution | Cleanup | Total Time | vs Fastest |
|----------|-------------------|----------------|---------|------------|------------|
| **Daytona** | 169ms (±7) | 367ms (±77) | 146ms (±1) | **681ms** | Baseline |
| CodeSandbox | 1533ms (±472) | 191ms (±4) | 5314ms (±62) | 7038ms | +933% |
| Modal | 528ms (±42) | 478ms (±190) | 3448ms (±216) | 4454ms | +554% |
| E2B | 646ms (±259) | 267ms (±5) | 739ms (±194) | 1652ms | +142% |

**Key Insights**:
- Daytona: Fastest overall, consistent performance
- CodeSandbox: Very slow cleanup (5+ seconds)
- Modal: Slow cleanup due to serverless teardown
- E2B: Fast execution, moderate cleanup

### Observability Support

| Provider | Prometheus | OpenTelemetry | Structured Logs | Retention | Tracing |
|----------|------------|---------------|-----------------|-----------|---------|
| E2B | ✅ | ✅ | ✅ | 30 days | ✅ |
| Modal | ❌ | ❌ | ✅ | 7 days | ❌ |
| Daytona | ❌ | ✅ | ✅ | 30 days | ✅ |
| Vercel | ❌ | ✅ | ✅ | 14 days | ✅ |
| Cloudflare | ❌ | ❌ | ✅ | 3 days | ❌ |
| CodeSandbox | ❌ | ❌ | ✅ | 7 days | ❌ |
| Runloop | ✅ | ✅ | ✅ | 14 days | ✅ |
| Morph | ❌ | ❌ | ❌ | 1 day | ❌ |
| Blaxel | ❌ | ❌ | ✅ | 3 days | ❌ |

### Compliance & Security

| Provider | SOC2 | ISO27001 | HIPAA | PCI-DSS | Data Residency | Encryption |
|----------|------|----------|-------|---------|----------------|------------|
| E2B | ✅ | ❌ | ❌ | ❌ | ✅ | At rest + transit |
| Modal | ✅ | ❌ | ❌ | ❌ | ❌ | At rest + transit |
| Daytona | ✅ | ❌ | ❌ | ❌ | ✅ | At rest + transit |
| Vercel | ✅ | ✅ | ❌ | ❌ | ✅ | At rest + transit |
| Cloudflare | ✅ | ✅ | ❌ | ✅ | ✅ | At rest + transit |
| CodeSandbox | ❌ | ❌ | ❌ | ❌ | ❌ | At rest + transit |
| Runloop | ✅ | ❌ | ❌ | ❌ | ✅ | At rest + transit |
| Morph | ❌ | ❌ | ❌ | ❌ | ❌ | Transit only |
| Blaxel | ❌ | ❌ | ❌ | ❌ | ❌ | At rest + transit |

## Provider Selection Guide

### By Use Case

**AI Coding Agents**: E2B, Runloop
- Fast cold starts
- Good Python support
- Streaming capabilities

**ML Training**: Modal, Runloop
- GPU support (H100, A100)
- High memory
- Auto-scaling

**Serverless Functions**: Vercel, Cloudflare
- Edge deployment
- Ultra-low latency
- Pay-per-execution

**Development Environments**: Daytona, CodeSandbox
- Docker/container support
- File watching
- Multi-language

**Batch Processing**: Modal, Blaxel
- Auto-scaling
- Cost-effective
- High concurrency

**Education/Demos**: Morph, CodeSandbox
- Free tier
- Browser-based
- Easy setup

### By Budget

**Free Tier Priority**:
1. Morph (unlimited, browser-based)
2. Vercel (1M executions/month)
3. Cloudflare (100K executions/month)
4. Daytona (100 CPU-hours/month)

**Cost-Effective (Low Volume)**:
1. Blaxel ($0.04/core-hour)
2. CodeSandbox ($0.03/core-hour)
3. Daytona ($0.04/core-hour)

**Cost-Effective (High Volume)**:
1. Cloudflare (edge, $0.02/M CPU-ms)
2. Vercel (serverless functions)
3. Daytona (predictable hourly)

### By Latency Requirements

**Sub-100ms**: Cloudflare (5ms p50)
**Sub-500ms**: Blaxel (500ms), E2B (50ms warm)
**Sub-2s**: Vercel, CodeSandbox, Daytona
**2s+**: Modal (heavy containers)

### By Compliance Needs

**SOC2 Required**: E2B, Modal, Daytona, Vercel, Cloudflare, Runloop
**ISO27001 Required**: Vercel, Cloudflare
**Data Residency**: E2B, Daytona, Vercel, Cloudflare, Runloop

## Integration Examples

### E2B Quick Start
```python
from openruntime import Runtime

sandbox = await Runtime.create(
    runtime="python",
    provider="e2b",  # Explicit provider
    features=["filesystem", "terminal"]
)
```

### Capability-Based (Recommended)
```python
# OpenRuntime automatically selects best provider
sandbox = await Runtime.create(
    runtime="python",
    features_required=["gpu", "filesystem"],
    constraints={
        "max_cost_per_hour": 1.50,  # Will select Modal or Runloop
        "min_availability_sla": 99.5
    }
)
```

### Cost-Optimized
```python
sandbox = await Runtime.create(
    runtime="node",
    features=["filesystem"],
    constraints={
        "max_cost_per_hour": 0.10,  # Will select cheapest option
        "preferred_regions": ["us-east-1"]
    }
)
```

## Contributing

To add a new provider:

1. Create `providers/{provider}/manifest.yaml`
2. Follow the schema in `spec/capabilities/provider-manifest.yaml`
3. Implement adapter in `providers/{provider}/adapter/`
4. Add tests
5. Submit PR

---

**Last Updated**: 2025-10-03
**Providers**: 9
**Total Manifests**: 9
