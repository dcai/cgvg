# Distribution Scripts for cgvg

## Quick Install (requires Go)

```bash
go install github.com/dcai/cgvg/cmd/cg@latest
```

Make sure `~/go/bin` is in your PATH.

## Homebrew Install

```bash
brew install dcai/tap/cgvg
```

## Manual Install

```bash
# Download and build
git clone https://github.com/dcai/cgvg.git
cd cgvg
make build
cp cg /usr/local/bin/

# Or use the install script
curl -sSL https://raw.githubusercontent.com/dcai/cgvg/main/install.sh | bash
```

## Requirements

- macOS 10.15+ 
- ripgrep (`brew install ripgrep`)
- Go 1.21+ (for building from source)

## Verification

```bash
cg --help
cg func
cg open a
```
