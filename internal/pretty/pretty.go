package pretty

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/dcai/cgvg/internal/index"
)

// Print formats and displays entries with color
func Print(entries []index.Entry, searchTerm string) error {
	for i, entry := range entries {
		formatEntry(os.Stdout, i+1, entry, searchTerm)
	}

	return nil
}

// formatEntry formats a single entry with colors like the original awk script
func formatEntry(w io.Writer, nr int, entry index.Entry, searchTerm string) {
	// Encode index number (1-based) to token
	token := encodeNumber(nr)

	// Red background token (3-char width)
	fmt.Fprintf(w, "\033[1;41m%3s\033[0m ", token)

	// Gray filename
	fmt.Fprintf(w, "\033[1;30m%s\033[0m ", entry.Path)

	// Green line number
	fmt.Fprintf(w, "\033[1;32m%d\033[0m ", entry.Line)

	// Trimmed match text with highlighted search term
	text := trim(entry.Text)

	// Highlight search term if present (case-insensitive like original grep)
	if searchTerm != "" {
		text = highlightTerm(text, searchTerm)
	}

	fmt.Fprintf(w, "%s\n", text)
}

// encodeNumber converts a number to token using digit->letter mapping
func encodeNumber(n int) string {
	// Convert each decimal digit to corresponding letter (like awk script)
	mapping := []rune{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j'}

	str := fmt.Sprintf("%d", n)
	var result strings.Builder

	for _, char := range str {
		digit := int(char - '0')
		if digit >= 0 && digit <= 9 {
			result.WriteRune(mapping[digit])
		}
	}

	return result.String()
}

// DecodeToken converts token back to number
func DecodeToken(token string) (int, error) {
	if token == "" {
		return 0, fmt.Errorf("empty token")
	}

	// Reverse mapping: a->0, b->1, ..., j->9
	var result strings.Builder

	for _, char := range strings.ToLower(token) {
		if char >= 'a' && char <= 'j' {
			digit := char - 'a'
			result.WriteRune('0' + digit)
		} else {
			return 0, fmt.Errorf("invalid character in token: %c", char)
		}
	}

	var num int
	if _, err := fmt.Sscanf(result.String(), "%d", &num); err != nil {
		return 0, fmt.Errorf("failed to parse decoded number: %w", err)
	}

	return num, nil
}

// trim removes leading/trailing whitespace and dashes like the original awk
func trim(s string) string {
	// Match the awk trim function: gsub(/^[ \t\r\n-]+|[ \t\r\n-]+$/, "", s)
	re := regexp.MustCompile(`^[ \t\r\n-]+|[ \t\r\n-]+$`)
	return re.ReplaceAllString(s, "")
}

// highlightTerm adds color highlighting to search term (case-insensitive)
func highlightTerm(text, term string) string {
	if term == "" {
		return text
	}

	// Case-insensitive replacement with yellow highlighting
	re := regexp.MustCompile("(?i)" + regexp.QuoteMeta(term))
	return re.ReplaceAllStringFunc(text, func(match string) string {
		return fmt.Sprintf("\033[1;33m%s\033[0m", match)
	})
}
