// Package settingsfile resolves V-Shift.settings.json locations without importing platform.
package settingsfile

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	// FileName is the app-wide settings JSON filename.
	FileName = "V-Shift.settings.json"
	// UserDataDirName is the folder that holds per-user app data.
	UserDataDirName = "V-Shift"

	// LegacyFileName is the pre-rebrand settings filename (TcNo Account Switcher).
	LegacyFileName = "TcNo-Acc-Switcher.settings.json"
	// LegacyUserDataDirName is the pre-rebrand user data folder name.
	LegacyUserDataDirName = "TcNo Account Switcher"
)

// PortableUserDataDir returns {exeDir}/V-Shift/.
func PortableUserDataDir(exeDir string) string {
	return filepath.Join(filepath.Clean(exeDir), UserDataDirName)
}

// LegacyPortableUserDataDir returns {exeDir}/TcNo Account Switcher/.
func LegacyPortableUserDataDir(exeDir string) string {
	return filepath.Join(filepath.Clean(exeDir), LegacyUserDataDirName)
}

// DefaultUserDataDir returns the default install location (%AppData%/V-Shift).
func DefaultUserDataDir() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, UserDataDirName), nil
}

// LegacyDefaultUserDataDir returns the pre-rebrand AppData folder (%AppData%/TcNo Account Switcher).
func LegacyDefaultUserDataDir() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, LegacyUserDataDirName), nil
}

// DefaultSearchDirs returns user data folders checked on launch (current names first, then legacy).
func DefaultSearchDirs(exeDir string) []string {
	dirs := []string{PortableUserDataDir(exeDir), LegacyPortableUserDataDir(exeDir)}
	if appData, err := DefaultUserDataDir(); err == nil {
		dirs = append(dirs, appData)
	}
	if legacyAppData, err := LegacyDefaultUserDataDir(); err == nil {
		dirs = append(dirs, legacyAppData)
	}
	return dirs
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
	for _, name := range []string{FileName, LegacyFileName} {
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
	if strings.EqualFold(dir, PortableUserDataDir(exeDir)) || strings.EqualFold(dir, LegacyPortableUserDataDir(exeDir)) {
		return true
	}
	if appData, err := DefaultUserDataDir(); err == nil {
		if strings.EqualFold(dir, filepath.Clean(appData)) {
			return true
		}
	}
	if legacyAppData, err := LegacyDefaultUserDataDir(); err == nil {
		if strings.EqualFold(dir, filepath.Clean(legacyAppData)) {
			return true
		}
	}
	return false
}

// IsExeRootPath reports whether path is {exeDir}/V-Shift.settings.json or the legacy settings filename beside the exe.
func IsExeRootPath(exeDir, path string) bool {
	exeDir = filepath.Clean(exeDir)
	path = filepath.Clean(path)
	if strings.EqualFold(path, filepath.Join(exeDir, FileName)) {
		return true
	}
	return strings.EqualFold(path, filepath.Join(exeDir, LegacyFileName))
}

// RemapLegacyUserDataPath rewrites a stored userDataPath that still uses the pre-rebrand folder name.
func RemapLegacyUserDataPath(path, exeDir string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	exeDir = filepath.Clean(exeDir)

	if strings.EqualFold(path, LegacyPortableUserDataDir(exeDir)) {
		return PortableUserDataDir(exeDir)
	}
	if legacyApp, err := LegacyDefaultUserDataDir(); err == nil {
		if strings.EqualFold(path, filepath.Clean(legacyApp)) {
			if appData, err := DefaultUserDataDir(); err == nil {
				return filepath.Clean(appData)
			}
		}
	}
	if strings.EqualFold(filepath.Base(path), LegacyUserDataDirName) {
		return filepath.Join(filepath.Dir(path), UserDataDirName)
	}
	return path
}

// MigrateLegacyBrandPaths renames pre-rebrand user-data folders and settings filenames to V-Shift names.
// Safe to call repeatedly: only renames when the destination does not already exist.
func MigrateLegacyBrandPaths(exeDir string) error {
	exeDir = filepath.Clean(exeDir)

	if err := renameDirIfMissing(LegacyPortableUserDataDir(exeDir), PortableUserDataDir(exeDir)); err != nil {
		return err
	}

	legacyApp, legacyErr := LegacyDefaultUserDataDir()
	newApp, newErr := DefaultUserDataDir()
	if legacyErr == nil && newErr == nil {
		if err := renameDirIfMissing(legacyApp, newApp); err != nil {
			return err
		}
	}

	for _, dir := range DefaultSearchDirs(exeDir) {
		if err := migrateLegacySettingsFileName(dir); err != nil {
			return err
		}
	}
	return migrateLegacySettingsFileName(exeDir)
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
	return os.Rename(from, to)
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
	oldPath := filepath.Join(dir, LegacyFileName)
	if _, err := os.Stat(newPath); err == nil {
		_ = os.Remove(oldPath)
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	oldSt, err := os.Stat(oldPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if oldSt.IsDir() {
		return nil
	}
	return os.Rename(oldPath, newPath)
}
