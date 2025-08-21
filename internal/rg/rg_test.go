package rg

import (
	"reflect"
	"testing"

	"github.com/dcai/cgvg/internal/index"
)

func TestBuildArgs(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		opts     *Options
		expected []string
	}{
		{
			name:     "basic search",
			patterns: []string{"myfunction"},
			opts:     &Options{SmartCase: true, MaxColumns: 80},
			expected: []string{
				"--follow", "--color", "never", "--hidden", "--no-config", "--vimgrep",
				"--smart-case", "--fixed-strings", "--max-columns", "80", "myfunction",
			},
		},
		{
			name:     "with types and no-ignore",
			patterns: []string{"test"},
			opts:     &Options{Types: []string{"go", "py"}, NoIgnore: true, SmartCase: true},
			expected: []string{
				"--follow", "--color", "never", "--hidden", "--no-config", "--vimgrep",
				"--smart-case", "--fixed-strings", "--no-ignore", "-t", "go", "-t", "py", "test",
			},
		},
		{
			name:     "regex mode",
			patterns: []string{"func.*test"},
			opts:     &Options{Regex: true, SmartCase: true},
			expected: []string{
				"--follow", "--color", "never", "--hidden", "--no-config", "--vimgrep",
				"--smart-case", "--regexp", "func.*test",
			},
		},
		{
			name:     "multiple patterns",
			patterns: []string{"pattern1", "pattern2"},
			opts:     &Options{SmartCase: true},
			expected: []string{
				"--follow", "--color", "never", "--hidden", "--no-config", "--vimgrep",
				"--smart-case", "--fixed-strings", "pattern1", "pattern2",
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildArgs(tt.patterns, tt.opts)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("BuildArgs() =\n%v\nwant:\n%v", result, tt.expected)
			}
		})
	}
}

func TestParseVimgrepLine(t *testing.T) {
	tests := []struct {
		input    string
		expected index.Entry
		hasError bool
	}{
		{
			input:    "src/main.go:42:10:func main() {",
			expected: index.Entry{Path: "src/main.go", Line: 42, Col: 10, Text: "func main() {"},
			hasError: false,
		},
		{
			input:    "test.py:1:1:#!/usr/bin/env python",
			expected: index.Entry{Path: "test.py", Line: 1, Col: 1, Text: "#!/usr/bin/env python"},
			hasError: false,
		},
		{
			input:    "path/with:colon.txt:5:3:some:text:with:colons",
			expected: index.Entry{Path: "path/with:colon.txt", Line: 5, Col: 3, Text: "some:text:with:colons"},
			hasError: false,
		},
		{
			input:    "invalid:line",
			expected: index.Entry{},
			hasError: true,
		},
		{
			input:    "invalid:abc:def:text",
			expected: index.Entry{},
			hasError: true,
		},
	}
	
	for _, tt := range tests {
		result, err := parseVimgrepLine(tt.input)
		if tt.hasError {
			if err == nil {
				t.Errorf("parseVimgrepLine(%s) expected error but got none", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("parseVimgrepLine(%s) unexpected error: %v", tt.input, err)
			} else if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("parseVimgrepLine(%s) = %v, want %v", tt.input, result, tt.expected)
			}
		}
	}
}

func TestArgsString(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{
			input:    []string{"rg", "--follow", "pattern"},
			expected: "rg --follow pattern",
		},
		{
			input:    []string{"rg", "--type", "go", "my function"},
			expected: "rg --type go 'my function'",
		},
		{
			input:    []string{"simple"},
			expected: "simple",
		},
	}
	
	for _, tt := range tests {
		result := ArgsString(tt.input)
		if result != tt.expected {
			t.Errorf("ArgsString(%v) = %s, want %s", tt.input, result, tt.expected)
		}
	}
}
