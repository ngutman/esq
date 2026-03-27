# Releasing

This project uses a simple release flow:

1. push a semver tag to `ngutman/esq`
2. let GitHub Actions publish the release artifacts
3. update the Homebrew tap manually

Manual Homebrew updates are intentional.
No dedicated tap-publishing secret is required.

## Releasing `esq`

### 1. Make sure `main` is ready

```bash
git checkout main
git pull --rebase
make ci
```

### 2. Create and push a tag

```bash
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

### 3. Wait for the GitHub release workflow

The release workflow publishes the cross-platform artifacts to the GitHub release page.

Verify the release exists:

```bash
gh release view vX.Y.Z --repo ngutman/esq
```

## Manual Homebrew tap update

Tap repo:

- `ngutman/homebrew-tap`

Install command for users:

```bash
brew install ngutman/tap/esq
```

### 1. Compute the source tarball SHA256

```bash
curl -L -o /tmp/esq.tar.gz https://github.com/ngutman/esq/archive/refs/tags/vX.Y.Z.tar.gz
shasum -a 256 /tmp/esq.tar.gz
```

### 2. Update the formula

Edit:

- `Formula/esq.rb`

Update:

- `url`
- `sha256`

The formula builds from source, so it should point at the GitHub tag tarball.

### 3. Commit and push the tap repo

```bash
cd ../homebrew-tap
git add Formula/esq.rb
git commit -m "esq vX.Y.Z"
git push origin main
```

### 4. Verify the formula locally

```bash
brew update
brew untap ngutman/tap || true
brew tap ngutman/tap
brew install --formula ngutman/tap/esq
brew test ngutman/tap/esq
esq version --json
```

## Current release assets

The main repo publishes release archives for:

- macOS amd64 / arm64
- Linux amd64 / arm64
- Windows amd64 / arm64

Even though the Homebrew formula currently builds from source, the GitHub release artifacts should still be validated as part of each release.
