package basic

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/equalignorecase/Smurfy/internal/actionlog"
)

const (
	copyRetryAttempts = 8
	copyRetryDelay    = 150 * time.Millisecond
)

func isSharingViolationErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "being used by another process") ||
		strings.Contains(s, "the process cannot access the file") ||
		strings.Contains(s, "resource busy") ||
		strings.Contains(s, "sharing violation") ||
		strings.Contains(s, "lock violation") ||
		strings.Contains(s, "access is denied")
}

func withCopyRetry(op, src, dst string, fn func() error) error {
	var last error
	for attempt := 1; attempt <= copyRetryAttempts; attempt++ {
		last = fn()
		if last == nil {
			return nil
		}
		if !isSharingViolationErr(last) || attempt == copyRetryAttempts {
			break
		}
		logFlow().Warn(op+": retry after sharing/lock error", "src", src, "dst", dst, "attempt", attempt, "err", last)
		time.Sleep(copyRetryDelay * time.Duration(attempt))
	}
	return last
}

func copyFile(src, dst string) error {
	return withCopyRetry("copyFile", src, dst, func() error {
		return copyFileOnce(src, dst)
	})
}

func copyFileOnce(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		if isSharingViolationErr(err) {
			logFlow().Warn("copyFile: source locked (sharing violation)", "src", src, "dst", dst, "err", err)
		} else {
			logFlow().Debug("copyFile: open source failed", "src", src, "dst", dst, "err", err)
		}
		actionlog.Record("file:copy", src, dst, err)
		return fmt.Errorf("open %s: %w", src, err)
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(dst), err)
	}
	out, err := os.Create(dst)
	if err != nil {
		if isSharingViolationErr(err) {
			logFlow().Warn("copyFile: destination locked (sharing violation)", "src", src, "dst", dst, "err", err)
		} else {
			logFlow().Debug("copyFile: create destination failed", "src", src, "dst", dst, "err", err)
		}
		actionlog.Record("file:copy", src, dst, err)
		return fmt.Errorf("create %s: %w", dst, err)
	}
	defer out.Close()
	if _, err = io.Copy(out, in); err != nil {
		if isSharingViolationErr(err) {
			logFlow().Warn("copyFile: io.Copy hit sharing violation", "src", src, "dst", dst, "err", err)
		} else {
			logFlow().Debug("copyFile: io.Copy failed", "src", src, "dst", dst, "err", err)
		}
		actionlog.Record("file:copy", src, dst, err)
		return fmt.Errorf("copy %s -> %s: %w", src, dst, err)
	}
	if err := out.Sync(); err != nil {
		actionlog.Record("file:copy", src, dst, err)
		return fmt.Errorf("sync %s: %w", dst, err)
	}
	logFlow().Debug("copied file", "src", src, "dst", dst)
	actionlog.Record("file:copy", src, dst, nil)
	return nil
}

func copyFileToDir(src, dir string) error {
	return copyFile(src, filepath.Join(dir, filepath.Base(src)))
}

// copyOpErr wraps an error from copyFile/copyDir with a platform-key prefix
// and the live source path so user-facing toasts identify the failing operation.
func copyOpErr(platformKey, op, src string, err error) error {
	if err == nil {
		return nil
	}
	key := strings.TrimSpace(platformKey)
	if key == "" {
		key = "platform"
	}
	return fmt.Errorf("%s: %s %s: %w", key, op, src, err)
}

func copyDir(src, dst string) error {
	logFlow().Debug("copy directory tree", "src", src, "dst", dst)
	return withCopyRetry("copyDir", src, dst, func() error {
		return filepath.WalkDir(src, func(path string, de os.DirEntry, err error) error {
			if err != nil {
				if isSharingViolationErr(err) {
					logFlow().Warn("copyDir: walk hit sharing violation", "src", src, "dst", dst, "path", path, "err", err)
				} else {
					logFlow().Debug("copyDir: walk failed", "src", src, "dst", dst, "path", path, "err", err)
				}
				return fmt.Errorf("walk %s: %w", path, err)
			}
			rel, err := filepath.Rel(src, path)
			if err != nil {
				return fmt.Errorf("rel %s: %w", path, err)
			}
			t := filepath.Join(dst, rel)
			if de.IsDir() {
				if err := os.MkdirAll(t, 0o755); err != nil {
					return fmt.Errorf("mkdir %s: %w", t, err)
				}
				return nil
			}
			return copyFileOnce(path, t)
		})
	})
}

// resolveCachedLoginPath returns the concrete file/dir to copy from an account
// cache entry. Older Riot descriptors saved whole Data/Config trees into a
// cache folder named like RiotClientPrivateSettings.yaml; prefer the nested
// file with the same base name when present.
func resolveCachedLoginPath(src string) (string, error) {
	st, err := os.Stat(src)
	if err != nil {
		return src, err
	}
	if !st.IsDir() {
		return src, nil
	}
	base := filepath.Base(src)
	nested := filepath.Join(src, base)
	if nst, err := os.Stat(nested); err == nil && !nst.IsDir() {
		logFlow().Info("legacy login cache: using nested file inside directory-named cache entry",
			"dir", src, "file", nested)
		return nested, nil
	}
	// Whole-tree legacy cache: search one level deep for the expected file name.
	if strings.Contains(base, ".") {
		var found string
		_ = filepath.WalkDir(src, func(path string, de os.DirEntry, err error) error {
			if err != nil || de.IsDir() {
				return err
			}
			if strings.EqualFold(de.Name(), base) {
				found = path
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			logFlow().Info("legacy login cache: found nested file by name", "dir", src, "file", found)
			return found, nil
		}
	}
	return src, nil
}

func looksLikeFileCacheRel(cacheRel string) bool {
	s := filepath.ToSlash(strings.TrimSpace(cacheRel))
	if s == "" || strings.HasSuffix(s, "/") {
		return false
	}
	base := filepath.Base(filepath.FromSlash(s))
	return strings.Contains(base, ".")
}

