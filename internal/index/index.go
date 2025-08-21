package index

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Entry represents a search result entry
type Entry struct {
	Path string
	Line int
	Col  int
	Text string
}

// String formats entry as vimgrep line
func (e Entry) String() string {
	return fmt.Sprintf("%s:%d:%d:%s", e.Path, e.Line, e.Col, e.Text)
}

// WriteAtomic writes entries to index file atomically
func WriteAtomic(path string, entries []Entry) error {
	// Sort and deduplicate entries
	sorted := SortAndUnique(entries)
	
	// Write to temporary file first
	tmpFile := path + ".tmp"
	f, err := os.Create(tmpFile)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer f.Close()
	
	for _, entry := range sorted {
		if _, err := fmt.Fprintln(f, entry.String()); err != nil {
			return fmt.Errorf("failed to write entry: %w", err)
		}
	}
	
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}
	
	// Atomic rename
	if err := os.Rename(tmpFile, path); err != nil {
		os.Remove(tmpFile) // cleanup on failure
		return fmt.Errorf("failed to rename temp file: %w", err)
	}
	
	return nil
}

// ReadAll reads all entries from index file
func ReadAll(path string) ([]Entry, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read index file: %w", err)
	}
	
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []Entry{}, nil
	}
	
	var entries []Entry
	for i, line := range lines {
		if line == "" {
			continue
		}
		
		parts := strings.SplitN(line, ":", 4)
		if len(parts) < 4 {
			return nil, fmt.Errorf("invalid entry at line %d: %s", i+1, line)
		}
		
		lineNum, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("invalid line number at line %d: %s", i+1, line)
		}
		
		col, err := strconv.Atoi(parts[2])
		if err != nil {
			return nil, fmt.Errorf("invalid column at line %d: %s", i+1, line)
		}
		
		entries = append(entries, Entry{
			Path: parts[0],
			Line: lineNum,
			Col:  col,
			Text: parts[3],
		})
	}
	
	return entries, nil
}

// GetEntry returns the entry at the given 1-based index
func GetEntry(path string, index int) (*Entry, error) {
	entries, err := ReadAll(path)
	if err != nil {
		return nil, err
	}
	
	if index < 1 || index > len(entries) {
		return nil, fmt.Errorf("index %d out of range (1-%d)", index, len(entries))
	}
	
	return &entries[index-1], nil
}

// SortAndUnique sorts entries and removes duplicates by path+line
func SortAndUnique(entries []Entry) []Entry {
	if len(entries) == 0 {
		return entries
	}
	
	// Sort by path, then line, then column
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
	
	// Remove duplicates by path+line (keep first occurrence)
	var unique []Entry
	seen := make(map[string]bool)
	
	for _, entry := range entries {
		key := fmt.Sprintf("%s:%d", entry.Path, entry.Line)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, entry)
		}
	}
	
	return unique
}
