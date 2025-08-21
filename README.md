# cgvg - Code Grep and Vim Grepped (Go Edition)

A Go rewrite of the bash `cg`/`vg` scripts that provides fast code search with indexed results and quick file opening.

## Features

- **Fast search**: Uses ripgrep for blazing-fast text search
- **Indexed results**: Creates a sorted, unique index of matches
- **Pretty display**: Color-coded output with encoded index tokens
- **Quick open**: Open any result in your editor using simple tokens (a, b, c...)
- **Editor integration**: Works with vim, neovim, VS Code, and other editors

## Requirements

- Go 1.21 or later
- ripgrep (`rg`) installed and in PATH
  - macOS: `brew install ripgrep`
  - Ubuntu/Debian: `apt install ripgrep`
  - Other: See [ripgrep installation](https://github.com/BurntSushi/ripgrep#installation)

## Installation

### Quick Install (macOS)

**Option 1: Using Go (requires Go 1.21+)**
```bash
go install github.com/dcai/cgvg/cmd/cg@latest
```

**Option 2: Using install script**
```bash
curl -sSL https://raw.githubusercontent.com/dcai/cgvg/main/install.sh | bash
```

**Option 3: Manual build**
```bash
git clone https://github.com/dcai/cgvg.git
cd cgvg
make build
cp cg /usr/local/bin/
```

### Prerequisites

- **ripgrep**: Install with `brew install ripgrep`
- **Go 1.21+**: Only needed for building from source

### Verify Installation

```bash
cg --help
which cg
```

## Usage

### Search for patterns
```bash
# Basic search
cg myfunction

# Search specific file types
cg -t go handleRequest

# Use pager for large results
cg myfunction | less

# Search without respecting .gitignore
cg --no-ignore secretkey

# Regex search
cg --regex "func.*Handler"

# Multiple types
cg -t py -t js useState
```

### Open files from search results
After running a search, use the encoded tokens to open files:

```bash
# Open first result (token 'a')
cg open a

# Open second result (token 'b')
cg open b

# Open tenth result (token 'ba')
cg open ba

# You can also use numeric indices
cg open 1
cg open 10
```

### All flags

```
Search flags:
  -t, --type <type>          Limit search to file type (repeatable)
  --no-ignore                Don't respect .gitignore files
  --regex                    Treat pattern as regex (default: fixed strings)
  --smart-case               Smart case matching (default: true)
  -v, --verbose              Verbose output
  --debug                    Debug output
  --max-columns <n>          Limit match line width (default: 80)
```

## How it works

1. **Search**: `cg pattern` runs ripgrep and creates an index file at `$XDG_STATE_HOME/cgvg.index`
2. **Display**: Results are formatted with color and numbered using encoded tokens (a, b, c, ...)
3. **Open**: `cg open <token>` reads the index and opens the file at the correct line in `$EDITOR`

## Token encoding

Numeric indices are encoded using a simple digit-to-letter mapping:
- 0→a, 1→b, 2→c, ..., 9→j
- So index 1 = "b", index 10 = "ba", index 123 = "bcd"

This matches the original awk implementation for compatibility.

## Environment variables

- `$XDG_STATE_HOME`: Directory for index file (defaults to `~/.local/state`)
- `$EDITOR`: Your preferred editor (defaults to `vi`)

## Editor support

The tool automatically detects your editor and uses appropriate command-line flags:

- **vim/neovim**: `vim +42 file.go`
- **VS Code**: `code -g file.go:42`
- **Other editors**: `$EDITOR +42 file.go`

## Compatibility

This Go version maintains compatibility with the original bash scripts:
- Same index file format and location
- Same token encoding scheme
- Same command-line interface
- Works as a drop-in replacement

## Development

Run tests:
```bash
go test ./...
```

Build:
```bash
go build ./cmd/cg
```

## Migration from bash scripts

If you're currently using the bash `cg`/`vg` scripts:

1. Install this Go version as `cg`
2. The index file format is compatible
3. All your existing workflows continue to work
4. Optional: create a `vg` symlink: `ln -s cg vg` (though `cg open` is preferred)

## Examples

```bash
# Search for "handleRequest" in Go files, use pager
cg -t go handleRequest | less

# Output might look like:
#   a src/server.go 42 func handleRequest(w http.ResponseWriter, r *http.Request) {
#   b src/api.go 15 func handleRequestWithAuth(w http.ResponseWriter, r *http.Request) {
#   c tests/server_test.go 123 func TestHandleRequest(t *testing.T) {

# Open the first result in your editor
cg open a
# > vim +42 "src/server.go"

# Search with regex for function definitions
cg --regex "func.*Test.*"

# Search across all files (ignore .gitignore)
cg --no-ignore apikey

# Use pager for long output
cg pattern | less
```
