package main

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractPayload(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	want := []byte("SMURFY_TEST_BINARY_CONTENT")
	if _, err := zw.Write(want); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "nested", "Smurfy.exe")
	n, err := extractPayload(buf.Bytes(), dest)
	if err != nil {
		t.Fatalf("extractPayload failed: %v", err)
	}
	if n != int64(len(want)) {
		t.Fatalf("wrote %d bytes, want %d", n, len(want))
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("content mismatch: got %q, want %q", got, want)
	}
}

func TestValidateInstallDir(t *testing.T) {
	if _, err := validateInstallDir(""); err == nil {
		t.Fatal("expected error for empty dir")
	}
	if _, err := validateInstallDir("relative/path"); err == nil {
		t.Fatal("expected error for relative dir")
	}
	abs := t.TempDir()
	got, err := validateInstallDir(abs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != filepath.Clean(abs) {
		t.Fatalf("got %q, want %q", got, filepath.Clean(abs))
	}
}
