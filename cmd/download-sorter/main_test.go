package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOrganizeDryRunDoesNotCreateCategoryDirectory(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "photo.jpg")
	if err := os.WriteFile(source, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := organize(dir, true); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, "Images")); !os.IsNotExist(err) {
		t.Fatalf("dry-run should not create category directory, stat error = %v", err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("dry-run should leave source file in place: %v", err)
	}
}
