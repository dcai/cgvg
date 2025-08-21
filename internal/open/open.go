package open

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dcai/cgvg/internal/index"
	"github.com/dcai/cgvg/internal/pretty"
)

// OpenByToken opens the file at line using encoded token or numeric index
func OpenByToken(indexPath, token string) error {
	// Check if index file exists
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		return fmt.Errorf("index file not found at %s - run 'cg <pattern>' first", indexPath)
	}
	
	// Try to parse as numeric first, then as encoded token
	var lineNumber int
	var err error
	
	if num, parseErr := strconv.Atoi(token); parseErr == nil {
		lineNumber = num
	} else {
		lineNumber, err = pretty.DecodeToken(token)
		if err != nil {
			return fmt.Errorf("invalid token '%s': %w", token, err)
		}
	}
	
	// Get entry from index
	entry, err := index.GetEntry(indexPath, lineNumber)
	if err != nil {
		return fmt.Errorf("failed to get entry: %w", err)
	}
	
	// Open in editor
	return openInEditor(*entry)
}

// openInEditor opens the file at the specified line in the user's editor
func openInEditor(entry index.Entry) error {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi" // fallback
	}
	
	// Build command based on editor type
	var cmd *exec.Cmd
	
	editorBase := filepath.Base(strings.Fields(editor)[0])
	
	switch editorBase {
	case "code", "code-insiders":
		// VS Code format: code -g file:line
		target := fmt.Sprintf("%s:%d", entry.Path, entry.Line)
		if strings.Contains(editor, " ") {
			// Editor has arguments
			parts := strings.Fields(editor)
			args := append(parts[1:], "-g", target)
			cmd = exec.Command(parts[0], args...)
		} else {
			cmd = exec.Command(editor, "-g", target)
		}
	default:
		// Standard format: editor +line file
		lineArg := fmt.Sprintf("+%d", entry.Line)
		if strings.Contains(editor, " ") {
			// Editor has arguments
			parts := strings.Fields(editor)
			args := append(parts[1:], lineArg, entry.Path)
			cmd = exec.Command(parts[0], args...)
		} else {
			cmd = exec.Command(editor, lineArg, entry.Path)
		}
	}
	
	// Print command like original vg script
	fmt.Printf("> %s\n", formatCommand(cmd))
	
	// Connect to terminal for interactive editing
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	return cmd.Run()
}

// formatCommand formats command for display
func formatCommand(cmd *exec.Cmd) string {
	var parts []string
	parts = append(parts, cmd.Path)
	for _, arg := range cmd.Args[1:] {
		if strings.Contains(arg, " ") {
			parts = append(parts, fmt.Sprintf(`"%s"`, arg))
		} else {
			parts = append(parts, arg)
		}
	}
	return strings.Join(parts, " ")
}
