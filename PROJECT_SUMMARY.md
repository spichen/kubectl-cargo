# kubectl-cargo - Complete Solution

## Overview

This is a complete kubectl plugin implementation for creating and installing cargo bundles for Kubernetes applications. The solution allows you to:

1. **Bundle** Helm charts with all container images into a single archive
2. **Transfer** the bundle to deployment environments
3. **Install** the bundle while pushing images to any registry (Harbor, Docker Registry, etc.)

## What's Included

### Core Components

1. **CLI Commands**
   - `kubectl cargo bundle` - Create cargo bundles
   - `kubectl cargo install` - Install from bundles
   - `kubectl cargo version` - Version information

2. **Package Structure**
   - `pkg/bundle/` - Bundle creation logic (image extraction, packaging)
   - `pkg/install/` - Installation logic (extraction, image pushing)
   - `pkg/registry/` - Registry operations (authentication, push)
   - `pkg/helm/` - Helm integration (value merging, installation)
   - `pkg/util/` - Utility functions (file operations)

3. **Examples**
   - Sample Helm chart for testing
   - Production values override example
   - Quick start guide

4. **Documentation**
   - Comprehensive README with examples
   - Quick start guide
   - Makefile for easy building
   - License and .gitignore files

## Key Features

✅ **Bundle Creation**
- Automatic image extraction from Helm charts
- Support for multiple image reference formats
- Efficient image pulling with go-containerregistry

✅ **Installation**
- Push images to any registry (Harbor, Docker Registry, etc.)
- Automatic image reference rewriting
- Full Helm values override support
- Registry authentication (env vars, Docker config)

✅ **Helm Integration**
- Standard `--values`, `--set`, `--set-string` flags
- Multiple values files with proper merging
- Automatic image reference updates
- Namespace creation support

✅ **Security**
- Insecure registry support (self-signed certs)
- Multiple authentication methods
- No credentials stored in bundles

## Getting Started

### 1. Build the Tool

```bash
cd kubectl-cargo-project
make build
sudo make install
```

### 2. Create a Bundle (Online Environment)

```bash
kubectl cargo bundle ./my-helm-chart -o my-app-bundle.tar.gz
```

### 3. Transfer to Airgap Environment

```bash
# USB, secure transfer, etc.
scp my-app-bundle.tar.gz user@airgap-server:/tmp/
```

### 4. Install (Airgap Environment)

```bash
export REGISTRY_USERNAME=admin
export REGISTRY_PASSWORD=Harbor12345

kubectl cargo install my-app-bundle.tar.gz \
  --registry harbor.internal.company/myproject \
  --release-name myapp \
  --namespace production \
  --values prod-values.yaml
```

## Architecture

### Bundle Creation Flow
```
Helm Chart → Extract Images → Pull Images → Package → Bundle.tar.gz
```

### Installation Flow
```
Bundle.tar.gz → Extract → Push to Registry → Update Values → Helm Install
```

## File Structure

```
kubectl-cargo-project/
├── cmd/kubectl-cargo/          # CLI entry point
│   ├── main.go                  # Main application
│   ├── bundle.go                # Bundle command
│   └── install.go               # Install command
├── pkg/
│   ├── bundle/                  # Bundle creation
│   │   └── bundle.go
│   ├── install/                 # Installation logic
│   │   └── install.go
│   ├── registry/                # Registry operations
│   │   └── registry.go
│   ├── helm/                    # Helm integration
│   │   └── helm.go
│   └── util/                    # Utilities
│       └── files.go
├── examples/
│   ├── sample-chart/            # Test Helm chart
│   │   ├── Chart.yaml
│   │   ├── values.yaml
│   │   └── templates/
│   └── prod-values.yaml         # Example production values
├── README.md                    # Comprehensive documentation
├── QUICKSTART.md                # 5-minute getting started
├── Makefile                     # Build automation
├── go.mod                       # Go dependencies
├── LICENSE                      # MIT License
└── .gitignore

```

## Dependencies

The project uses these key libraries:

- **github.com/google/go-containerregistry** - Container image operations (crane)
- **helm.sh/helm/v3** - Helm chart operations
- **github.com/spf13/cobra** - CLI framework
- **k8s.io/client-go** - Kubernetes client
- **sigs.k8s.io/yaml** - YAML processing

## Next Steps

### 1. Build and Test

```bash
# Build
make build

# Test with sample chart
kubectl cargo bundle ./examples/sample-chart -o test.tar.gz

# Install locally
kubectl cargo install test.tar.gz \
  --registry localhost:5000 \
  --release-name test \
  --namespace default
```

### 2. Customize for Your Environment

- Add your Helm charts to `examples/`
- Customize values files for your deployments
- Test with your actual registry (Harbor, etc.)

### 3. Production Deployment

- Build for multiple platforms: `make build-all`
- Distribute to your team
- Set up CI/CD for bundle creation
- Document your deployment process

### 4. Enhancement Ideas

- Add progress bars for image operations
- Implement parallel image pushing
- Add bundle signing/verification
- Create a web UI for bundle management
- Add support for OCI artifacts
- Implement incremental updates

## Common Use Cases

### 1. Standard Airgap Deployment

```bash
# Online: Create bundle
kubectl cargo bundle ./app-chart -o app.tar.gz

# Transfer to airgap
scp app.tar.gz airgap-server:/tmp/

# Airgap: Install
kubectl cargo install /tmp/app.tar.gz \
  --registry harbor.local/prod \
  --release-name myapp
```

### 2. Multi-Environment with Same Bundle

```bash
# One bundle, multiple environments
# Dev
kubectl cargo install app.tar.gz \
  --registry harbor.company.com/dev \
  --namespace development \
  --values dev-values.yaml

# Staging
kubectl cargo install app.tar.gz \
  --registry harbor.company.com/staging \
  --namespace staging \
  --values staging-values.yaml

# Production
kubectl cargo install app.tar.gz \
  --registry harbor.company.com/prod \
  --namespace production \
  --values prod-values.yaml
```

### 3. Secure Credential Handling

```bash
# Method 1: Environment variables
export REGISTRY_USERNAME=admin
export REGISTRY_PASSWORD=secret
kubectl cargo install app.tar.gz --registry harbor.com/proj

# Method 2: Docker login
docker login harbor.company.com
kubectl cargo install app.tar.gz --registry harbor.company.com/proj

# Method 3: Values file with references
kubectl cargo install app.tar.gz \
  --registry harbor.com/proj \
  --values secure-values.yaml \
  --set database.password=${DB_PASSWORD}
```

## Troubleshooting

See the README.md for detailed troubleshooting steps for:
- Image pull errors
- Registry push errors
- Helm installation errors
- Authentication issues

## Contributing

This is a complete, working implementation that you can:
- Use as-is for your airgap deployments
- Customize for your specific needs
- Extend with additional features
- Contribute improvements back to the project

## License

MIT License - Free to use, modify, and distribute

---

**Ready to use!** Extract the zip, build, and start creating cargo bundles.
