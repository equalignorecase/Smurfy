package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

//go:embed payload/Smurfy.exe.gz
var embeddedPayloadGZ []byte

// extractPayload decompresses the embedded Smurfy.exe.gz into destPath atomically.
func extractPayload(gzData []byte, destPath string) (int64, error) {
	if len(gzData) == 0 {
		return 0, fmt.Errorf("embedded payload is empty")
	}
	zr, err := gzip.NewReader(bytes.NewReader(gzData))
	if err != nil {
		return 0, fmt.Errorf("invalid payload archive: %w", err)
	}
	defer zr.Close()

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return 0, fmt.Errorf("create target directory: %w", err)
	}

	tmpPath := destPath + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return 0, fmt.Errorf("create output file: %w", err)
	}

	written, copyErr := io.Copy(out, zr)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return 0, fmt.Errorf("extract payload: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return 0, fmt.Errorf("close output file: %w", closeErr)
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(destPath)
		if err2 := os.Rename(tmpPath, destPath); err2 != nil {
			_ = os.Remove(tmpPath)
			return 0, fmt.Errorf("replace executable: %w", err2)
		}
	}
	return written, nil
}
