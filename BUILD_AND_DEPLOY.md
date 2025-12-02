# Build and Deployment Guide

## Prerequisites

Before you begin, ensure you have:

- Go 1.21 or later installed
- Docker or Podman for testing
- kubectl configured with cluster access
- make utility installed

## Quick Build

```bash
# Navigate to project directory
cd kubectl-cargo-project

# Download dependencies
go mod download

# Build for your platform
make build

# The binary will be in build/kubectl-cargo
./build/kubectl-cargo version
```

## Installation Methods

### Method 1: Install to System PATH (Recommended)

```bash
# Build and install
make install

# This copies the binary to /usr/local/bin/
# Now you can use it as a kubectl plugin
kubectl cargo version
```

### Method 2: Manual Installation

```bash
# Build
make build

# Copy to PATH manually
sudo cp build/kubectl-cargo /usr/local/bin/

# Make executable
sudo chmod +x /usr/local/bin/kubectl-cargo

# Test
kubectl cargo version
```

### Method 3: User Local Installation (No sudo)

```bash
# Build
make build

# Copy to user's local bin
mkdir -p ~/.local/bin
cp build/kubectl-cargo ~/.local/bin/

# Add to PATH (add this to ~/.bashrc or ~/.zshrc)
export PATH="$HOME/.local/bin:$PATH"

# Reload shell
source ~/.bashrc  # or source ~/.zshrc

# Test
kubectl cargo version
```

## Building for Multiple Platforms

```bash
# Build for all supported platforms
make build-all

# This creates binaries in dist/ for:
# - linux/amd64
# - linux/arm64
# - darwin/amd64 (Intel Mac)
# - darwin/arm64 (Apple Silicon)
# - windows/amd64

# Binaries will be named:
# - kubectl-cargo-linux-amd64
# - kubectl-cargo-linux-arm64
# - kubectl-cargo-darwin-amd64
# - kubectl-cargo-darwin-arm64
# - kubectl-cargo-windows-amd64
```

## Testing Your Build

### 1. Test with Sample Chart

```bash
# Start a local registry for testing
docker run -d -p 5000:5000 --name registry registry:2

# Create a bundle
kubectl cargo pack ./examples/sample-chart -o test-bundle.tar.gz

# Install the bundle
kubectl cargo deploy test-bundle.tar.gz \
  --registry localhost:5000 \
  --release-name test-app \
  --namespace default

# Verify installation
kubectl get pods -n default
helm list -n default

# Clean up
helm uninstall test-app -n default
docker stop registry && docker rm registry
rm test-bundle.tar.gz
```

### 2. Test with Your Own Chart

```bash
# Create pack from your chart
kubectl cargo pack /path/to/your/chart -o my-bundle.tar.gz

# List pack contents to verify
tar -tzf my-bundle.tar.gz | head -20

# Test installation
kubectl cargo deploy my-bundle.tar.gz \
  --registry your-registry.com/project \
  --release-name your-app \
  --namespace your-namespace \
  --values your-values.yaml
```

## Deployment Scenarios

### Scenario 1: Corporate Airgap Environment

**Online Environment (Internet Access):**
```bash
# 1. Build the tool
make build
sudo make install

# 2. Create bundle
kubectl cargo pack ./production-app-chart -o prod-app-v1.0.0.tar.gz

# 3. Verify bundle
ls -lh prod-app-v1.0.0.tar.gz

# 4. Transfer pack to removable media or secure transfer system
cp prod-app-v1.0.0.tar.gz /media/secure-usb/
```

**Airgap Environment (No Internet):**
```bash
# 1. Copy the kubectl-cargo binary to deployment environment
# (via USB, secure transfer, etc.)
sudo cp kubectl-cargo /usr/local/bin/
sudo chmod +x /usr/local/bin/kubectl-cargo

# 2. Copy pack to deployment environment
cp /media/secure-usb/prod-app-v1.0.0.tar.gz /tmp/

# 3. Setup Harbor credentials
export REGISTRY_USERNAME=admin
export REGISTRY_PASSWORD=HarborPassword123

# 4. Install
kubectl cargo deploy /tmp/prod-app-v1.0.0.tar.gz \
  --registry harbor.internal.company/production \
  --release-name prod-app \
  --namespace production \
  --values /secure/configs/prod-values.yaml \
  --create-namespace

# 5. Verify
kubectl get all -n production
```

### Scenario 2: Multi-Region Deployment

**Create once, deploy everywhere:**

```bash
# Create pack in CI/CD
kubectl cargo pack ./app-chart -o app-v1.2.3.tar.gz

# Deploy to US region
kubectl cargo deploy app-v1.2.3.tar.gz \
  --registry harbor-us.company.com/prod \
  --release-name myapp \
  --namespace production \
  --values values-us.yaml

# Deploy to EU region
kubectl cargo deploy app-v1.2.3.tar.gz \
  --registry harbor-eu.company.com/prod \
  --release-name myapp \
  --namespace production \
  --values values-eu.yaml

# Deploy to APAC region
kubectl cargo deploy app-v1.2.3.tar.gz \
  --registry harbor-apac.company.com/prod \
  --release-name myapp \
  --namespace production \
  --values values-apac.yaml
```

### Scenario 3: Development Workflow

**Developer workflow:**

```bash
# 1. Developer creates local bundle
kubectl cargo pack ./my-feature-chart -o feature-x.tar.gz

# 2. Test in local dev cluster
kubectl cargo deploy feature-x.tar.gz \
  --registry localhost:5000 \
  --release-name feature-x-test \
  --namespace dev

# 3. Iterate on chart
# Make changes to chart...

# 4. Recreate bundle
kubectl cargo pack ./my-feature-chart -o feature-x.tar.gz

# 5. Update installation
helm uninstall feature-x-test -n dev
kubectl cargo deploy feature-x.tar.gz \
  --registry localhost:5000 \
  --release-name feature-x-test \
  --namespace dev
```

## CI/CD Integration

### GitHub Actions Example

```yaml
# .github/workflows/build-bundle.yml
name: Build Airgap Bundle

on:
  push:
    tags:
      - 'v*'

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Build kubectl-cargo
        run: |
          cd kubectl-cargo-project
          make build
      
      - name: Create bundle
        run: |
          ./kubectl-cargo-project/build/kubectl-cargo pack \
            ./helm-charts/myapp \
            -o myapp-${{ github.ref_name }}.tar.gz
      
      - name: Upload pack as artifact
        uses: actions/upload-artifact@v3
        with:
          name: cargo-bundle
          path: myapp-${{ github.ref_name }}.tar.gz
```

### GitLab CI Example

```yaml
# .gitlab-ci.yml
stages:
  - build
  - bundle

build-tool:
  stage: build
  image: golang:1.21
  script:
    - cd kubectl-cargo-project
    - make build
  artifacts:
    paths:
      - kubectl-cargo-project/build/kubectl-cargo

create-bundle:
  stage: bundle
  dependencies:
    - build-tool
  script:
    - ./kubectl-cargo-project/build/kubectl-cargo pack 
        ./helm-charts/myapp 
        -o myapp-$CI_COMMIT_TAG.tar.gz
  artifacts:
    paths:
      - myapp-$CI_COMMIT_TAG.tar.gz
  only:
    - tags
```

## Distribution

### Internal Distribution

```bash
# Option 1: Shared network drive
cp kubectl-cargo /shared/tools/kubectl-plugins/
cp bundles/*.tar.gz /shared/cargo-bundles/

# Option 2: Artifact repository (Artifactory, Nexus)
curl -u user:pass -T kubectl-cargo \
  https://artifactory.company.com/kubectl-plugins/

# Option 3: Internal package registry
# Create RPM/DEB packages and distribute via internal repos
```

### Team Onboarding

```bash
# Create onboarding script
cat > install-kubectl-cargo.sh << 'SCRIPT'
#!/bin/bash
set -e

echo "Installing kubectl-cargo..."

# Download from internal server
curl -L https://internal-server/tools/kubectl-cargo \
  -o kubectl-cargo

# Make executable
chmod +x kubectl-cargo

# Move to PATH
sudo mv kubectl-cargo /usr/local/bin/

# Verify
kubectl cargo version

echo "Installation complete!"
SCRIPT

chmod +x install-kubectl-cargo.sh
```

## Troubleshooting Build Issues

### Issue: "go: module not found"

```bash
# Solution: Download dependencies
go mod download
go mod tidy
```

### Issue: "command not found: make"

```bash
# Ubuntu/Debian
sudo apt-get deploy build-essential

# CentOS/RHEL
sudo yum groupinstall "Development Tools"

# macOS
xcode-select --install
```

### Issue: Build fails with version errors

```bash
# Check Go version
go version

# Should be 1.21+. If not, upgrade:
# Download from https://go.dev/dl/
```

### Issue: "permission denied" when installing

```bash
# Use sudo for system directories
sudo make install

# Or deploy to user directory (no sudo)
mkdir -p ~/.local/bin
cp build/kubectl-cargo ~/.local/bin/
export PATH="$HOME/.local/bin:$PATH"
```

## Performance Tips

### Large Bundle Optimization

```bash
# Use concurrent image pulls (modify pkg/bundle/bundle.go)
# Implement worker pool for parallel pulls

# Compress bundles more efficiently
tar -czf bundle.tar.gz bundle/  # gzip (default)
tar -cJf bundle.tar.xz bundle/  # xz (smaller, slower)
```

### Speed Up Installation

```bash
# Push images in parallel (modify pkg/registry/registry.go)
# Implement goroutine pool for concurrent pushes

# Use local registry cache to avoid re-downloads
```

## Security Considerations

### Verify Bundles

```bash
# Generate checksum
sha256sum myapp-bundle.tar.gz > myapp-bundle.tar.gz.sha256

# Verify checksum
sha256sum -c myapp-bundle.tar.gz.sha256
```

### Sign Bundles (Future Enhancement)

```bash
# Using GPG
gpg --sign myapp-bundle.tar.gz
gpg --verify myapp-bundle.tar.gz.sig
```

## Support

For issues or questions:
1. Check the README.md and QUICKSTART.md
2. Review examples in examples/ directory
3. Open an issue on GitHub
4. Contact your platform team

---

Happy building! 🚀
