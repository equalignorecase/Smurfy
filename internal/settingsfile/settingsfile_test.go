package settingsfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscover_prefersPortableOverAppData(t *testing.T) {
	dir := t.TempDir()
	exeDir := filepath.Join(dir, "bin")
	portable := PortableUserDataDir(exeDir)
	appData := filepath.Join(dir, "appdata", UserDataDirName)
	for _, d := range []string{portable, appData} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(portable, FileName), []byte(`{"language":"portable"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appData, FileName), []byte(`{"language":"appdata"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	orig := os.Getenv("APPDATA")
	if err := os.Setenv("APPDATA", filepath.Join(dir, "appdata")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Setenv("APPDATA", orig) })

	got, ok := Discover(exeDir)
	if !ok {
		t.Fatal("expected settings file")
	}
	if got != filepath.Join(portable, FileName) {
		t.Fatalf("got %q, want portable settings", got)
	}
}

func TestDiscover_fallsBackToExeRoot(t *testing.T) {
	orig := os.Getenv("APPDATA")
	tmpAppData := filepath.Join(t.TempDir(), "appdata")
	if err := os.MkdirAll(tmpAppData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("APPDATA", tmpAppData); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Setenv("APPDATA", orig) })

	exeDir := t.TempDir()
	legacy := filepath.Join(exeDir, FileName)
	if err := os.WriteFile(legacy, []byte(`{"language":"legacy"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok := Discover(exeDir)
	if !ok || got != legacy {
		t.Fatalf("got %q ok=%v, want %q", got, ok, legacy)
	}
}

func TestDiscover_findsLegacySettingsFileName(t *testing.T) {
	orig := os.Getenv("APPDATA")
	tmpAppData := filepath.Join(t.TempDir(), "appdata")
	if err := os.MkdirAll(tmpAppData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("APPDATA", tmpAppData); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Setenv("APPDATA", orig) })

	exeDir := t.TempDir()
	legacyDir := filepath.Join(exeDir, LegacyUserDataDirName)
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(legacyDir, LegacyFileName)
	if err := os.WriteFile(want, []byte(`{"language":"en-US"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok := Discover(exeDir)
	if !ok || got != want {
		t.Fatalf("got %q ok=%v, want %q", got, ok, want)
	}
}

func TestDiscover_prefersNewSettingsFileOverLegacy(t *testing.T) {
	orig := os.Getenv("APPDATA")
	tmpAppData := filepath.Join(t.TempDir(), "appdata")
	if err := os.MkdirAll(tmpAppData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("APPDATA", tmpAppData); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Setenv("APPDATA", orig) })

	exeDir := t.TempDir()
	dir := PortableUserDataDir(exeDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	newPath := filepath.Join(dir, FileName)
	oldPath := filepath.Join(dir, LegacyFileName)
	if err := os.WriteFile(newPath, []byte(`{"language":"new"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldPath, []byte(`{"language":"old"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok := Discover(exeDir)
	if !ok || got != newPath {
		t.Fatalf("got %q ok=%v, want %q", got, ok, newPath)
	}
}

func TestIsDefaultUserDataDir(t *testing.T) {
	exeDir := filepath.Join(t.TempDir(), "bin")
	portable := PortableUserDataDir(exeDir)
	legacyPortable := filepath.Join(exeDir, LegacyUserDataDirName)
	custom := filepath.Join(t.TempDir(), "custom", UserDataDirName)
	if !IsDefaultUserDataDir(portable, exeDir) {
		t.Fatal("portable should be default")
	}
	if !IsDefaultUserDataDir(legacyPortable, exeDir) {
		t.Fatal("legacy portable should be default")
	}
	if IsDefaultUserDataDir(custom, exeDir) {
		t.Fatal("custom should not be default")
	}
}

func TestRemapLegacyUserDataPath(t *testing.T) {
	exeDir := filepath.Join(`D:\`, "Apps")
	got := RemapLegacyUserDataPath(filepath.Join(exeDir, LegacyUserDataDirName))
	if got != PortableUserDataDir(exeDir) {
		t.Fatalf("portable remap: got %q want %q", got, PortableUserDataDir(exeDir))
	}
	got = RemapLegacyUserDataPath(filepath.Join(`E:\`, "data", LegacyUserDataDirName))
	want := filepath.Join(`E:\`, "data", UserDataDirName)
	if got != want {
		t.Fatalf("base remap: got %q want %q", got, want)
	}
	custom := filepath.Join(`E:\`, "data", "MyData")
	if RemapLegacyUserDataPath(custom) != custom {
		t.Fatal("custom path should be unchanged")
	}
}

func TestMigrateLegacyBrandPaths(t *testing.T) {
	orig := os.Getenv("APPDATA")
	tmpAppData := filepath.Join(t.TempDir(), "appdata")
	if err := os.MkdirAll(tmpAppData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("APPDATA", tmpAppData); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Setenv("APPDATA", orig) })

	exeDir := t.TempDir()
	legacyPortable := filepath.Join(exeDir, LegacyUserDataDirName)
	if err := os.MkdirAll(filepath.Join(legacyPortable, "Accounts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyPortable, LegacyFileName), []byte(`{"version":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	legacyApp := filepath.Join(tmpAppData, LegacyUserDataDirName)
	if err := os.MkdirAll(legacyApp, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyApp, LegacyFileName), []byte(`{"version":1}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacyBrandPaths(exeDir); err != nil {
		t.Fatal(err)
	}

	newPortable := PortableUserDataDir(exeDir)
	if _, err := os.Stat(filepath.Join(newPortable, "Accounts")); err != nil {
		t.Fatalf("portable folder not migrated: %v", err)
	}
	if _, err := os.Stat(filepath.Join(newPortable, FileName)); err != nil {
		t.Fatalf("portable settings not renamed: %v", err)
	}
	if _, err := os.Stat(legacyPortable); !os.IsNotExist(err) {
		t.Fatalf("legacy portable should be gone, err=%v", err)
	}

	newApp := filepath.Join(tmpAppData, UserDataDirName)
	if _, err := os.Stat(filepath.Join(newApp, FileName)); err != nil {
		t.Fatalf("appdata settings not migrated: %v", err)
	}
	if _, err := os.Stat(legacyApp); !os.IsNotExist(err) {
		t.Fatalf("legacy appdata should be gone, err=%v", err)
	}

	// Idempotent.
	if err := MigrateLegacyBrandPaths(exeDir); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateVShiftBrandPaths(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("APPDATA", configDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	exeDir := t.TempDir()

	for _, parent := range []string{exeDir, configDir} {
		oldDir := filepath.Join(parent, "V-Shift")
		if err := os.Mkdir(oldDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(oldDir, "V-Shift.settings.json"), []byte("old settings"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(oldDir, "accounts.dat"), []byte("old accounts"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for range 2 {
		if err := MigrateLegacyBrandPaths(exeDir); err != nil {
			t.Fatal(err)
		}
	}
	for _, parent := range []string{exeDir, configDir} {
		newDir := filepath.Join(parent, "Smurfy")
		for name, want := range map[string]string{"Smurfy.settings.json": "old settings", "accounts.dat": "old accounts"} {
			got, err := os.ReadFile(filepath.Join(newDir, name))
			if err != nil || string(got) != want {
				t.Fatalf("%s: got %q, err=%v, want %q", name, got, err, want)
			}
		}
		if got := RemapLegacyUserDataPath(filepath.Join(parent, "V-Shift")); got != newDir {
			t.Fatalf("remapped path = %q, want %q", got, newDir)
		}
	}
}

func TestMigrateVShiftKeepsExistingFolders(t *testing.T) {
	exeDir := t.TempDir()
	configDir := t.TempDir()
	t.Setenv("APPDATA", configDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	oldDir := filepath.Join(exeDir, "V-Shift")
	newDir := filepath.Join(exeDir, "Smurfy")
	for _, dir := range []string{oldDir, newDir} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(newDir, "accounts.dat"), []byte("new accounts"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldSettings := filepath.Join(oldDir, "V-Shift.settings.json")
	if err := os.WriteFile(oldSettings, []byte("old settings"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := MigrateLegacyBrandPaths(exeDir); err != nil {
		t.Fatal(err)
	}
	if got := RemapLegacyUserDataPath(oldDir); got != oldDir {
		t.Fatalf("remapped path = %q, want existing directory %q", got, oldDir)
	}
	if got, ok := Discover(exeDir); !ok || got != oldSettings {
		t.Fatalf("Discover = %q, %v, want %q", got, ok, oldSettings)
	}
}

func TestMigrateVShiftOverPortablePlaceholder(t *testing.T) {
	for name, marker := range map[string][]byte{"empty": nil, "windows": []byte("\r\n")} {
		t.Run(name, func(t *testing.T) {
			testMigrateVShiftOverPortablePlaceholder(t, marker)
		})
	}
}

func testMigrateVShiftOverPortablePlaceholder(t *testing.T, marker []byte) {
	t.Helper()
	exeDir := t.TempDir()
	configDir := t.TempDir()
	t.Setenv("APPDATA", configDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	oldDir := filepath.Join(exeDir, "V-Shift")
	newDir := filepath.Join(exeDir, "Smurfy")
	for _, dir := range []string{oldDir, newDir} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(newDir, ".keep"), marker, 0o644); err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(oldDir, "Platforms.custom.json")
	if err := os.WriteFile(oldFile, []byte("old platforms"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := MigrateLegacyBrandPaths(exeDir); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(newDir, "Platforms.custom.json")
	if got := RemapLegacyDataFile(oldFile, exeDir); got != want {
		t.Fatalf("platforms path = %q, want %q", got, want)
	}
}
