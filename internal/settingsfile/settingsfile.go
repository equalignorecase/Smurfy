// Package settingsfile resolves Smurfy.settings.json locations without importing platform.
package settingsfile

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	// FileName is the app-wide settings JSON filename.
	FileName = "Smurfy.settings.json"
	// UserDataDirName is the folder that holds per-user app data.
	UserDataDirName = "Smurfy"

	previousFileName = "V-Shift.settings.json"
	previousDirName  = "V-Shift"

	// LegacyFileName is the pre-rebrand settings filename (TcNo Account Switcher).
	LegacyFileName = "TcNo-Acc-Switcher.settings.json"
	// LegacyUserDataDirName is the pre-rebrand user data folder name.
	LegacyUserDataDirName = "TcNo Account Switcher"
)

// PortableUserDataDir returns the Smurfy directory beside the executable.
func PortableUserDataDir(exeDir string) string {
	return filepath.Join(filepath.Clean(exeDir), UserDataDirName)
}

// DefaultUserDataDir returns the default install location (%AppData%/Smurfy on Windows).
func DefaultUserDataDir() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, UserDataDirName), nil
}

// DefaultSearchDirs returns user data folders checked on launch (current names first, then legacy).
func DefaultSearchDirs(exeDir string) []string {
	dirs := PortableSearchDirs(exeDir)
	if appData, err := DefaultUserDataDir(); err == nil {
		dirs = append(dirs, PortableSearchDirs(filepath.Dir(appData))...)
	}
	return dirs
}

// PortableSearchDirs returns portable data directories in order of preference.
func PortableSearchDirs(parent string) []string {
	return []string{
		filepath.Join(parent, UserDataDirName),
		filepath.Join(parent, previousDirName),
		filepath.Join(parent, LegacyUserDataDirName),
	}
}

// RemapLegacyDataFile follows files moved under the new default data directory.
func RemapLegacyDataFile(path, exeDir string) string {
	if strings.TrimSpace(path) == "" {
		return path
	}
	absolute := path
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(exeDir, path)
	}
	for _, dir := range DefaultSearchDirs(exeDir) {
		next := RemapLegacyUserDataPath(dir)
		if next == dir {
			continue
		}
		rel, err := filepath.Rel(dir, absolute)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		candidate := filepath.Join(next, rel)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if !filepath.IsAbs(path) {
				if relative, err := filepath.Rel(exeDir, candidate); err == nil {
					return relative
				}
			}
			return candidate
		}
	}
	return path
}

// Discover finds an existing settings file. Portable (new then legacy), AppData (new then legacy), then exe dir.
func Discover(exeDir string) (path string, ok bool) {
	exeDir = filepath.Clean(exeDir)
	for _, dir := range DefaultSearchDirs(exeDir) {
		if p, found := fileInDir(dir); found {
			return p, true
		}
	}
	return fileInDir(exeDir)
}

func fileInDir(dir string) (string, bool) {
	dir = filepath.Clean(dir)
	for _, name := range []string{FileName, previousFileName, LegacyFileName} {
		p := filepath.Join(dir, name)
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			continue
		}
		return p, true
	}
	return "", false
}

// IsDefaultUserDataDir reports whether dir is a portable or default AppData user data folder (current or legacy names).
func IsDefaultUserDataDir(dir, exeDir string) bool {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if dir == "" {
		return false
	}
	for _, candidate := range DefaultSearchDirs(exeDir) {
		if strings.EqualFold(dir, candidate) {
			return true
		}
	}
	return false
}

// IsExeRootPath reports whether path is an app settings file beside the exe.
func IsExeRootPath(exeDir, path string) bool {
	exeDir = filepath.Clean(exeDir)
	path = filepath.Clean(path)
	for _, name := range []string{FileName, previousFileName, LegacyFileName} {
		if strings.EqualFold(path, filepath.Join(exeDir, name)) {
			return true
		}
	}
	return false
}

// RemapLegacyUserDataPath rewrites a stored userDataPath that still uses the pre-rebrand folder name.
func RemapLegacyUserDataPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	base := filepath.Base(path)
	if strings.EqualFold(base, previousDirName) || strings.EqualFold(base, LegacyUserDataDirName) {
		// A custom directory or a directory skipped because both names exist
		// still holds its own data. Only remap a path that has disappeared.
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			return path
		}
		return filepath.Join(filepath.Dir(path), UserDataDirName)
	}
	return path
}

// MigrateLegacyBrandPaths upgrades default data directories and settings filenames to Smurfy.
// Safe to call repeatedly: only renames when the destination does not already exist.
func MigrateLegacyBrandPaths(exeDir string) error {
	exeDir = filepath.Clean(exeDir)

	parents := []string{exeDir}
	if appData, err := DefaultUserDataDir(); err == nil {
		parents = append(parents, filepath.Dir(appData))
	}
	for _, parent := range parents {
		dirs := PortableSearchDirs(parent)
		if parent == exeDir {
			for _, old := range dirs[1:] {
				if info, err := os.Stat(old); err == nil && info.IsDir() {
					if err := removePortablePlaceholder(dirs[0]); err != nil {
						return err
					}
					break
				}
			}
		}
		for _, old := range dirs[1:] {
			if err := renameDirIfMissing(old, dirs[0]); err != nil {
				return err
			}
		}
		if err := migrateLegacySettingsFileName(dirs[0]); err != nil {
			return err
		}
	}
	return migrateLegacySettingsFileName(exeDir)
}

// Clear an empty portable directory or the .keep marker shipped in portable
// ZIPs so an upgrade can move existing data in.
func removePortablePlaceholder(dir string) error {
	info, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil || !info.IsDir() {
		return err
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil || len(entries) > 1 {
		return err
	}
	if len(entries) == 1 {
		entry := entries[0]
		if entry.Name() != ".keep" || !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		marker := filepath.Join(dir, entry.Name())
		switch info.Size() {
		case 0:
		case 2:
			// Older Windows packaging wrote a CRLF for an empty value.
			data, err := os.ReadFile(marker)
			if err != nil && !os.IsNotExist(err) {
				return err
			}
			if err == nil && string(data) != "\r\n" {
				return nil
			}
		default:
			return nil
		}
		if err := os.Remove(marker); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.Remove(dir); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func renameDirIfMissing(from, to string) error {
	from = filepath.Clean(from)
	to = filepath.Clean(to)
	if strings.EqualFold(from, to) {
		return nil
	}
	st, err := os.Stat(from)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !st.IsDir() {
		return nil
	}
	if _, err := os.Stat(to); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return renameIfStillPresent(from, to)
}

func migrateLegacySettingsFileName(dir string) error {
	dir = filepath.Clean(dir)
	st, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !st.IsDir() {
		return nil
	}

	newPath := filepath.Join(dir, FileName)
	if _, err := os.Stat(newPath); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	for _, name := range []string{previousFileName, LegacyFileName} {
		oldPath := filepath.Join(dir, name)
		info, err := os.Stat(oldPath)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return renameIfStillPresent(oldPath, newPath)
		}
	}
	return nil
}

func renameIfStillPresent(from, to string) error {
	err := os.Rename(from, to)
	if err != nil {
		// Another startup may have completed the same migration.
		if _, sourceErr := os.Stat(from); os.IsNotExist(sourceErr) {
			if _, targetErr := os.Stat(to); targetErr == nil {
				return nil
			}
		}
	}
	return err
}
