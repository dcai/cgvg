package rg

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/dcai/cgvg/internal/index"
)

// Options holds configuration for ripgrep execution
type Options struct {
	Types      []string
	NoIgnore   bool
	Regex      bool
	SmartCase  bool
	MaxColumns int
	Debug      bool
}

// BuildArgs constructs ripgrep command line arguments
func BuildArgs(patterns []string, opts *Options) []string {
	args := []string{
		"--follow",
		"--color", "never",
		"--hidden",
		"--no-config",
		"--vimgrep",
	}
	
	if opts.SmartCase {
		args = append(args, "--smart-case")
	}
	
	if opts.Regex {
		args = append(args, "--regexp")
	} else {
		args = append(args, "--fixed-strings")
	}
	
	if opts.NoIgnore {
		args = append(args, "--no-ignore")
	}
	
	if opts.MaxColumns > 0 {
		args = append(args, "--max-columns", strconv.Itoa(opts.MaxColumns))
	}
	
	if opts.Debug {
		args = append(args, "--debug")
	}
	
	for _, typ := range opts.Types {
		args = append(args, "-t", typ)
	}
	
	// Add patterns at the end
	args = append(args, patterns...)
	
	return args
}

// ArgsString formats args for display
func ArgsString(args []string) string {
	var quoted []string
	for _, arg := range args {
		if strings.Contains(arg, " ") {
			quoted = append(quoted, fmt.Sprintf("'%s'", arg))
		} else {
			quoted = append(quoted, arg)
		}
	}
	return strings.Join(quoted, " ")
}

// Run executes ripgrep and returns parsed entries
func Run(ctx context.Context, args []string) ([]index.Entry, error) {
	// Check if rg is available
	if _, err := exec.LookPath("rg"); err != nil {
		return nil, fmt.Errorf("ripgrep (rg) not found in PATH - install with 'brew install ripgrep' or similar")
	}
	
	cmd := exec.CommandContext(ctx, "rg", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start ripgrep: %w", err)
	}
	
	var entries []index.Entry
	scanner := bufio.NewScanner(stdout)
	
	for scanner.Scan() {
		line := scanner.Text()
		if entry, err := parseVimgrepLine(line); err == nil {
			entries = append(entries, entry)
		}
	}
	
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading ripgrep output: %w", err)
	}
	
	if err := cmd.Wait(); err != nil {
		// ripgrep returns exit code 1 when no matches found, which is normal
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			// No matches found, return empty entries (not an error)
			return entries, nil
		}
		return nil, fmt.Errorf("ripgrep failed: %w", err)
	}
	
	return entries, nil
}

// parseVimgrepLine parses a vimgrep format line: path:line:col:text
func parseVimgrepLine(line string) (index.Entry, error) {
	// Find the last occurrence of the pattern that looks like :number:number:
	// This handles paths that contain colons
	re := regexp.MustCompile(`^(.+):(\d+):(\d+):(.*)$`)
	matches := re.FindStringSubmatch(line)
	
	if len(matches) != 5 {
		return index.Entry{}, fmt.Errorf("invalid vimgrep line: %s", line)
	}
	
	lineNum, err := strconv.Atoi(matches[2])
	if err != nil {
		return index.Entry{}, fmt.Errorf("invalid line number in: %s", line)
	}
	
	col, err := strconv.Atoi(matches[3])
	if err != nil {
		return index.Entry{}, fmt.Errorf("invalid column number in: %s", line)
	}
	
	return index.Entry{
		Path: matches[1],
		Line: lineNum,
		Col:  col,
		Text: matches[4],
	}, nil
}
