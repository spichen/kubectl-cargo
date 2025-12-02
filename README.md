# kubectl-cargo

A kubectl plugin for packaging and deploying Kubernetes applications anywhere. Create portable cargo bundles from Helm charts with container images, enabling deployment to on-premises, air-gapped, or multi-region environments with custom registry configurations.

## 🚢 What is kubectl-cargo?

kubectl-cargo simplifies Kubernetes application distribution by:
- **Packing** Helm charts with all container images into a single portable bundle
- **Deploying** bundles to any environment with automatic image registry rewriting
- **Supporting** on-premises, air-gapped, edge, and multi-region deployments

## ✨ Key Insight

The `pack` command **does NOT require Kubernetes**! You can create cargo bundles on any machine with Docker/Podman. Only the `deploy` command needs kubectl and cluster access.

## Features

- 📦 **Pack** Helm charts with container images (no Kubernetes required!)
- 🚀 **Deploy** to any registry (Harbor, Docker Registry, etc.)  
- 🔒 Authenticated registry support
- 🎯 Automatic image reference rewriting
- 📝 Full Helm values override support
- 🔧 Standard kubectl plugin interface
- 🌍 Perfect for on-premises and air-gapped environments

## Quick Start

```bash
# 1. Build and install
make build && sudo make install

# 2. Pack a cargo bundle (no K8s needed!)
kubectl cargo pack ./myapp-chart -o myapp-cargo.tar.gz

# 3. Deploy to your cluster
kubectl cargo deploy myapp-cargo.tar.gz \
  --registry harbor.company.com/myproject \
  --release-name myapp \
  --namespace production
```

For detailed instructions, see [QUICKSTART.md](QUICKSTART.md)

## Commands

### `kubectl cargo pack`

**Purpose:** Package a Helm chart with all container images  
**Requirements:** Docker/Podman (NO Kubernetes required!)  
**Output:** A portable .tar.gz bundle

```bash
kubectl cargo pack ./helm-chart -o output.tar.gz
```

### `kubectl cargo deploy`

**Purpose:** Deploy a cargo bundle to Kubernetes  
**Requirements:** kubectl and Kubernetes cluster access  
**Actions:** Push images to registry, install Helm chart

```bash
kubectl cargo deploy bundle.tar.gz \
  --registry harbor.company.com/project \
  --release-name myapp \
  --namespace production \
  --values prod-values.yaml
```

## Installation

### Option 1: From Source (Recommended)

```bash
git clone https://github.com/yourusername/kubectl-cargo.git
cd kubectl-cargo
make install
kubectl cargo version
```

### Option 2: Go Install

```bash
go install github.com/yourusername/kubectl-cargo/cmd/kubectl-cargo@latest
```

### Option 3: Download Binary

Download pre-built binaries from the [releases page](https://github.com/yourusername/kubectl-cargo/releases).

## Use Cases

### 🏢 On-Premises Deployment
Pack in cloud, deploy to on-premises data centers with local registries

### 🔒 Air-Gapped Environments  
Securely transfer applications to completely isolated networks

### 🌍 Multi-Region Distribution
Pack once, deploy to multiple geographic regions with regional registries

### 📡 Edge Computing
Deploy to edge locations with limited or intermittent connectivity

### 🧪 Development & Testing
Share exact application snapshots across dev/staging/prod

## Registry Authentication

### Method 1: Environment Variables
```bash
export REGISTRY_USERNAME=admin
export REGISTRY_PASSWORD=secret
kubectl cargo deploy bundle.tar.gz --registry harbor.company.com/proj
```

### Method 2: Docker Config
```bash
docker login harbor.company.com
kubectl cargo deploy bundle.tar.gz --registry harbor.company.com/proj
```

### Method 3: Insecure Registry
```bash
kubectl cargo deploy bundle.tar.gz --registry registry.local --insecure
```

## Helm Values Override

All standard Helm override methods are supported:

```bash
# Values files
kubectl cargo deploy bundle.tar.gz \
  --values base.yaml \
  --values prod.yaml

# Set flags
kubectl cargo deploy bundle.tar.gz \
  --set replicas=3 \
  --set database.password=secret

# Combined
kubectl cargo deploy bundle.tar.gz \
  --values prod.yaml \
  --set replicas=5
```

## Example Workflows

### Workflow 1: Corporate On-Premises

```bash
# Step 1: Developer packs application (internet access)
kubectl cargo pack ./myapp -o myapp-v1.0.0.tar.gz

# Step 2: Transfer bundle to on-premises
scp myapp-v1.0.0.tar.gz ops@onprem-server:/secure/

# Step 3: Deploy to on-premises cluster
kubectl cargo deploy /secure/myapp-v1.0.0.tar.gz \
  --registry harbor.internal/production \
  --release-name myapp \
  --values onprem-config.yaml
```

### Workflow 2: Air-Gapped Deployment

```bash
# Online environment
kubectl cargo pack ./secure-app -o secure-app.tar.gz

# Transfer via approved secure method (USB, etc.)

# Air-gapped environment  
kubectl cargo deploy secure-app.tar.gz \
  --registry airgap-registry.local/apps \
  --release-name secure-app
```

### Workflow 3: Multi-Region Rollout

```bash
# Create bundle once
kubectl cargo pack ./global-app -o app-v2.0.tar.gz

# Deploy to all regions
for region in us eu apac; do
  kubectl cargo deploy app-v2.0.tar.gz \
    --registry harbor-${region}.company.com/prod \
    --release-name global-app \
    --values values-${region}.yaml
done
```

## Documentation

- [README.md](README.md) - This file
- [QUICKSTART.md](QUICKSTART.md) - 5-minute getting started guide
- [BUILD_AND_DEPLOY.md](BUILD_AND_DEPLOY.md) - Detailed build and deployment scenarios
- [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) - Architecture and technical details

## How It Works

**Packing:**
1. Parse Helm chart to find image references
2. Pull images using `crane`
3. Save images as tar files
4. Package everything into compressed bundle

**Deploying:**
1. Extract bundle
2. Push images to target registry
3. Rewrite image references in chart values
4. Install Helm chart with updated values

## Troubleshooting

### Cannot pull images during pack
- Check Docker/Podman is running
- Verify source registry credentials
- Ensure network connectivity

### Cannot push images during deploy
- Verify target registry credentials
- Check registry is accessible
- Try `--insecure` for self-signed certs

### Helm deployment fails
- Verify kubectl is configured
- Check namespace exists or use `--create-namespace`
- Review values file syntax

For more help, see the [Troubleshooting section](README.md#troubleshooting) in the full README.

## Contributing

Contributions welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) file

## Support

- 📖 Documentation: Check the docs/ directory
- 🐛 Issues: [GitHub Issues](https://github.com/yourusername/kubectl-cargo/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/yourusername/kubectl-cargo/discussions)

---

**Ship your Kubernetes applications anywhere!** 🚢
