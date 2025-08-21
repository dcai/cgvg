package main

import (
	"context"
	"fmt"
	"os"

	"github.com/dcai/cgvg/internal/index"
	"github.com/dcai/cgvg/internal/open"
	"github.com/dcai/cgvg/internal/pretty"
	"github.com/dcai/cgvg/internal/rg"
	"github.com/dcai/cgvg/internal/util"
)

type searchFlags struct {
	types      []string
	noIgnore   bool
	regex      bool
	smartCase  bool
	pager      bool
	verbose    bool
	debug      bool
	maxColumns int
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Check if first arg is "open" subcommand
	if os.Args[1] == "open" {
		if len(os.Args) != 3 {
			fmt.Fprintf(os.Stderr, "Usage: cg open <index>\n")
			os.Exit(1)
		}
		if err := openCommand(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Parse search flags
	flags, patterns, err := parseSearchFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(patterns) == 0 {
		printUsage()
		os.Exit(1)
	}

	if err := searchCommand(flags, patterns); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parseSearchFlags(args []string) (*searchFlags, []string, error) {
	flags := &searchFlags{
		maxColumns: 80,
		smartCase:  true, // default to smart-case like original
	}
	
	var patterns []string
	
	for i := 0; i < len(args); i++ {
		arg := args[i]
		
		switch arg {
		case "-t", "--type":
			if i+1 >= len(args) {
				return nil, nil, fmt.Errorf("flag %s requires an argument", arg)
			}
			flags.types = append(flags.types, args[i+1])
			i++
		case "--no-ignore":
			flags.noIgnore = true
		case "--regex":
			flags.regex = true
		case "--smart-case":
			flags.smartCase = true
		case "-p", "--pager":
			flags.pager = true
		case "-v", "--verbose":
			flags.verbose = true
		case "--debug":
			flags.debug = true
		case "--max-columns":
			if i+1 >= len(args) {
				return nil, nil, fmt.Errorf("flag %s requires an argument", arg)
			}
			var cols int
			if _, err := fmt.Sscanf(args[i+1], "%d", &cols); err != nil {
				return nil, nil, fmt.Errorf("invalid --max-columns value: %s", args[i+1])
			}
			flags.maxColumns = cols
			i++
		default:
			// Everything else is part of the pattern
			patterns = append(patterns, args[i:]...)
			break
		}
	}
	
	return flags, patterns, nil
}

func searchCommand(flags *searchFlags, patterns []string) error {
	ctx := context.Background()
	
	// Build rg arguments
	rgArgs := rg.BuildArgs(patterns, &rg.Options{
		Types:      flags.types,
		NoIgnore:   flags.noIgnore,
		Regex:      flags.regex,
		SmartCase:  flags.smartCase,
		MaxColumns: flags.maxColumns,
		Debug:      flags.debug,
	})
	
	if flags.verbose {
		fmt.Fprintf(os.Stderr, "> rg %s\n", rg.ArgsString(rgArgs))
	}
	
	// Run ripgrep
	entries, err := rg.Run(ctx, rgArgs)
	if err != nil {
		return fmt.Errorf("ripgrep failed: %w", err)
	}
	
	// Sort and deduplicate entries (same logic as index.WriteAtomic)
	entries = index.SortAndUnique(entries)
	
	// Write index file
	indexPath, err := util.GetIndexPath()
	if err != nil {
		return fmt.Errorf("failed to get index path: %w", err)
	}
	
	if err := index.WriteAtomic(indexPath, entries); err != nil {
		return fmt.Errorf("failed to write index: %w", err)
	}
	
	// Pretty print results
	if err := pretty.Print(entries, flags.pager, patterns[0]); err != nil {
		return fmt.Errorf("failed to print results: %w", err)
	}
	
	if flags.verbose {
		count := len(entries)
		if count > 0 {
			fmt.Fprintf(os.Stderr, "# found %d matches\n", count)
		} else {
			fmt.Fprintf(os.Stderr, "# nothing found\n")
		}
	}
	
	return nil
}

func openCommand(token string) error {
	indexPath, err := util.GetIndexPath()
	if err != nil {
		return fmt.Errorf("failed to get index path: %w", err)
	}
	
	return open.OpenByToken(indexPath, token)
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage:
  cg [flags] <pattern...>     Search for pattern in codebase
  cg open <index>             Open file at line using encoded index

Search flags:
  -t, --type <type>          Limit search to file type (repeatable)
  --no-ignore                Don't respect .gitignore files
  --regex                    Treat pattern as regex (default: fixed strings)
  --smart-case               Smart case matching (default: true)
  -p, --pager                Use pager for output
  -v, --verbose              Verbose output
  --debug                    Debug output
  --max-columns <n>          Limit match line width (default: 80)

Examples:
  cg myfunction              Search for "myfunction"
  cg -t go -p handleRequest  Search in Go files with pager
  cg open a                  Open first result in editor
`)
}
