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
	legacyDir := LegacyPortableUserDataDir(exeDir)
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
	legacyPortable := LegacyPortableUserDataDir(exeDir)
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
	got := RemapLegacyUserDataPath(LegacyPortableUserDataDir(exeDir), exeDir)
	if got != PortableUserDataDir(exeDir) {
		t.Fatalf("portable remap: got %q want %q", got, PortableUserDataDir(exeDir))
	}
	got = RemapLegacyUserDataPath(filepath.Join(`E:\`, "data", LegacyUserDataDirName), exeDir)
	want := filepath.Join(`E:\`, "data", UserDataDirName)
	if got != want {
		t.Fatalf("base remap: got %q want %q", got, want)
	}
	custom := filepath.Join(`E:\`, "data", "MyData")
	if RemapLegacyUserDataPath(custom, exeDir) != custom {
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
	legacyPortable := LegacyPortableUserDataDir(exeDir)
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
