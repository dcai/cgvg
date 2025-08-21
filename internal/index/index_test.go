package index

import (
	"os"
	"reflect"
	"testing"
)

func TestSortAndUnique(t *testing.T) {
	entries := []Entry{
		{Path: "file2.go", Line: 10, Col: 5, Text: "match2"},
		{Path: "file1.go", Line: 20, Col: 1, Text: "match1"},
		{Path: "file1.go", Line: 10, Col: 5, Text: "match3"},
		{Path: "file1.go", Line: 10, Col: 3, Text: "duplicate"}, // same file:line, should be removed
		{Path: "file1.go", Line: 10, Col: 1, Text: "match4"},    // same file:line, keep first
	}
	
	result := SortAndUnique(entries)
	
	expected := []Entry{
		{Path: "file1.go", Line: 10, Col: 1, Text: "match4"}, // first occurrence kept
		{Path: "file1.go", Line: 20, Col: 1, Text: "match1"},
		{Path: "file2.go", Line: 10, Col: 5, Text: "match2"},
	}
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("sortAndUnique failed.\nGot:  %v\nWant: %v", result, expected)
	}
}

func TestWriteAndReadAtomic(t *testing.T) {
	// Create temporary file
	tmpFile, err := os.CreateTemp("", "cgvg_test_*.index")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()
	
	entries := []Entry{
		{Path: "file1.go", Line: 10, Col: 5, Text: "test match"},
		{Path: "file2.py", Line: 20, Col: 1, Text: "another match"},
	}
	
	// Write entries
	if err := WriteAtomic(tmpFile.Name(), entries); err != nil {
		t.Fatalf("WriteAtomic failed: %v", err)
	}
	
	// Read entries back
	readEntries, err := ReadAll(tmpFile.Name())
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	
	if !reflect.DeepEqual(readEntries, entries) {
		t.Errorf("Write/Read round trip failed.\nWrote: %v\nRead:  %v", entries, readEntries)
	}
}

func TestGetEntry(t *testing.T) {
	// Create temporary file with test data
	tmpFile, err := os.CreateTemp("", "cgvg_test_*.index")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()
	
	entries := []Entry{
		{Path: "file1.go", Line: 10, Col: 5, Text: "first"},
		{Path: "file2.go", Line: 20, Col: 1, Text: "second"},
		{Path: "file3.go", Line: 30, Col: 2, Text: "third"},
	}
	
	if err := WriteAtomic(tmpFile.Name(), entries); err != nil {
		t.Fatalf("WriteAtomic failed: %v", err)
	}
	
	// Test valid indices
	entry1, err := GetEntry(tmpFile.Name(), 1)
	if err != nil {
		t.Fatalf("GetEntry(1) failed: %v", err)
	}
	if !reflect.DeepEqual(*entry1, entries[0]) {
		t.Errorf("GetEntry(1) = %v, want %v", *entry1, entries[0])
	}
	
	entry3, err := GetEntry(tmpFile.Name(), 3)
	if err != nil {
		t.Fatalf("GetEntry(3) failed: %v", err)
	}
	if !reflect.DeepEqual(*entry3, entries[2]) {
		t.Errorf("GetEntry(3) = %v, want %v", *entry3, entries[2])
	}
	
	// Test invalid indices
	_, err = GetEntry(tmpFile.Name(), 0)
	if err == nil {
		t.Error("GetEntry(0) should have failed")
	}
	
	_, err = GetEntry(tmpFile.Name(), 4)
	if err == nil {
		t.Error("GetEntry(4) should have failed")
	}
}
