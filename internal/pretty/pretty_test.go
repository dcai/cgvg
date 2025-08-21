package pretty

import (
	"testing"
)

func TestEncodeNumber(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "a"},
		{1, "b"},
		{9, "j"},
		{10, "ba"},
		{11, "bb"},
		{123, "bcd"},
		{9876543210, "jihgfedcba"},
	}
	
	for _, tt := range tests {
		result := encodeNumber(tt.input)
		if result != tt.expected {
			t.Errorf("encodeNumber(%d) = %s, want %s", tt.input, result, tt.expected)
		}
	}
}

func TestDecodeToken(t *testing.T) {
	tests := []struct {
		input    string
		expected int
		hasError bool
	}{
		{"a", 0, false},
		{"b", 1, false},
		{"j", 9, false},
		{"ba", 10, false},
		{"bb", 11, false},
		{"bcd", 123, false},
		{"jihgfedcba", 9876543210, false},
		{"A", 0, false}, // test case insensitive
		{"k", 0, true},  // invalid character
		{"", 0, true},   // empty token
	}
	
	for _, tt := range tests {
		result, err := DecodeToken(tt.input)
		if tt.hasError {
			if err == nil {
				t.Errorf("DecodeToken(%s) expected error but got none", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("DecodeToken(%s) unexpected error: %v", tt.input, err)
			} else if result != tt.expected {
				t.Errorf("DecodeToken(%s) = %d, want %d", tt.input, result, tt.expected)
			}
		}
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	numbers := []int{0, 1, 9, 10, 11, 123, 456, 9876543210}
	
	for _, num := range numbers {
		encoded := encodeNumber(num)
		decoded, err := DecodeToken(encoded)
		if err != nil {
			t.Errorf("Failed to decode encoded number %d (token: %s): %v", num, encoded, err)
		} else if decoded != num {
			t.Errorf("Round trip failed for %d: encoded to %s, decoded to %d", num, encoded, decoded)
		}
	}
}

func TestTrim(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  hello  ", "hello"},
		{"\t\ntest\r\n", "test"},
		{"--start", "start"},
		{"end--", "end"},
		{" -\t hello world \n- ", "hello world"},
		{"normal", "normal"},
		{"", ""},
	}
	
	for _, tt := range tests {
		result := trim(tt.input)
		if result != tt.expected {
			t.Errorf("trim(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
