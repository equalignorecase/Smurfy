package platform

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMergePlatformsJSON_addAndReplace(t *testing.T) {
	t.Parallel()
	base := []byte(`{"Platforms":{"A":{"x":1},"B":{"y":2}}}`)
	over := []byte(`{"Platforms":{"B":{"z":3},"C":{"w":4}}}`)
	out, err := mergePlatformsJSON(base, over)
	if err != nil {
		t.Fatal(err)
	}
	var got platformsFile
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Platforms) != 3 {
		t.Fatalf("expected 3 platforms, got %d", len(got.Platforms))
	}
	if string(got.Platforms["A"]) != `{"x":1}` {
		t.Fatalf("A: %s", string(got.Platforms["A"]))
	}
	if string(got.Platforms["B"]) != `{"z":3}` {
		t.Fatalf("B should be replaced: %s", string(got.Platforms["B"]))
	}
	if string(got.Platforms["C"]) != `{"w":4}` {
		t.Fatalf("C: %s", string(got.Platforms["C"]))
	}
}

func TestLoadPlatformsJSON_mergesCustom(t *testing.T) {
	dir := t.TempDir()
	prev := append([]byte(nil), embeddedPlatformsJSON...)
	defer SetEmbeddedPlatformsJSON(prev)
	SetEmbeddedPlatformsJSON([]byte(`{"Platforms":{"Steam":{"Identifiers":["s"]}}}`))

	if err := os.MkdirAll(PortableUserDataDir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := atomicWriteBytes(filepath.Join(PortableUserDataDir(dir), settingsFileName), []byte(`{"version":1,"language":"en-US"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	ud := UserDataDir(dir)
	if err := atomicWriteBytes(filepath.Join(ud, "Platforms.custom.json"), []byte(`{"Platforms":{"Epic Games":{"Identifiers":["e"]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	raw, err := LoadPlatformsJSON(dir)
	if err != nil {
		t.Fatal(err)
	}
	names, err := parsePlatformNames(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 {
		t.Fatalf("names: %v", names)
	}
}

func TestLoadPlatformsJSON_doesNotInjectSteamIntoLegacyCatalog(t *testing.T) {
	setTestAppData(t)
	dir := t.TempDir()
	userDataDir := PortableUserDataDir(dir)
	if err := os.MkdirAll(userDataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := atomicWriteBytes(filepath.Join(userDataDir, settingsFileName), []byte(`{"version":1,"language":"en-US"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := atomicWriteBytes(filepath.Join(userDataDir, "Platforms.json"), []byte(`{"Version":"2025-11-09_00","Platforms":{"Epic Games":{"Identifiers":["e"]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	previous := append([]byte(nil), embeddedPlatformsJSON...)
	t.Cleanup(func() { SetEmbeddedPlatformsJSON(previous) })
	SetEmbeddedPlatformsJSON([]byte(`{"Version":"5.0.0-riot","Platforms":{"Riot Games":{"Identifiers":["r","riot"]}}}`))

	ResetPathSingletonsForTest(dir)
	raw, err := LoadPlatformsJSON(dir)
	if err != nil {
		t.Fatal(err)
	}
	names, err := parsePlatformNames(raw)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(names, "Steam") {
		t.Fatalf("Steam must not be injected in Riot-only fork: %v", names)
	}
	if !slices.Contains(names, "Epic Games") {
		t.Fatalf("legacy Epic entry was lost: %v", names)
	}
}

func TestRiotPlatformsJSONNeedsUpgrade_LegacyDataMapping(t *testing.T) {
	t.Parallel()
	legacy := []byte(`{
	  "Version":"5.0.0-riot",
	  "Platforms":{
	    "Riot Games":{
	      "LoginFiles":{
	        "%LocalAppData%\\Riot Games\\Riot Client\\Data\\Cookies\\":"Cookies",
	        "%LocalAppData%\\Riot Games\\Riot Client\\Data":"RiotClientPrivateSettings.yaml",
	        "%LocalAppData%\\Riot Games\\Riot Client\\Config":"RiotClientSettings.yaml"
	      }
	    }
	  }
	}`)
	embedded := []byte(`{
	  "Version":"5.0.2-riot",
	  "Platforms":{
	    "Riot Games":{
	      "AllFilesRequired":false,
	      "ExitBeforeSave":true,
	      "LoginFiles":{
	        "%LocalAppData%\\Riot Games\\Riot Client\\Data\\RiotGamesPrivateSettings.yaml":"RiotGamesPrivateSettings.yaml"
	      }
	    }
	  }
	}`)
	if !riotPlatformsJSONNeedsUpgrade(legacy, embedded) {
		t.Fatal("expected legacy Data/Config mapping to need upgrade")
	}
	out, err := upgradeRiotPlatformsEntry(legacy, embedded)
	if err != nil {
		t.Fatal(err)
	}
	if riotPlatformsJSONNeedsUpgrade(out, embedded) {
		t.Fatalf("upgraded catalog still needs upgrade: %s", string(out))
	}
	var got platformsFile
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != "5.0.2-riot" {
		t.Fatalf("version: %q", got.Version)
	}
}

func TestRiotPlatformsJSONNeedsUpgrade_ObsoletePrivateSettingsName(t *testing.T) {
	t.Parallel()
	stale := []byte(`{
	  "Version":"5.0.1-riot",
	  "Platforms":{
	    "Riot Games":{
	      "AllFilesRequired":true,
	      "ExitBeforeSave":true,
	      "LoginFiles":{
	        "%LocalAppData%\\Riot Games\\Riot Client\\Data\\Cookies\\":"Cookies",
	        "%LocalAppData%\\Riot Games\\Riot Client\\Data\\RiotClientPrivateSettings.yaml":"RiotClientPrivateSettings.yaml"
	      }
	    }
	  }
	}`)
	embedded := []byte(`{
	  "Version":"5.0.2-riot",
	  "Platforms":{
	    "Riot Games":{
	      "AllFilesRequired":false,
	      "ExitBeforeSave":true,
	      "LoginFiles":{
	        "%LocalAppData%\\Riot Games\\Riot Client\\Data\\RiotGamesPrivateSettings.yaml":"RiotGamesPrivateSettings.yaml"
	      }
	    }
	  }
	}`)
	if !riotPlatformsJSONNeedsUpgrade(stale, embedded) {
		t.Fatal("expected 5.0.1 Cookies+RiotClientPrivateSettings catalog to need upgrade")
	}
}

func TestRiotPlatformsJSONNeedsUpgrade_PreservesOtherPlatforms(t *testing.T) {
	t.Parallel()
	existing := []byte(`{"Version":"old","Platforms":{"Epic Games":{"Identifiers":["e"]},"Riot Games":{"LoginFiles":{"%LocalAppData%\\Riot Games\\Riot Client\\Data":"RiotClientPrivateSettings.yaml"}}}}`)
	embedded := []byte(`{"Version":"5.0.2-riot","Platforms":{"Riot Games":{"AllFilesRequired":false,"ExitBeforeSave":true,"LoginFiles":{"%LocalAppData%\\Riot Games\\Riot Client\\Data\\RiotGamesPrivateSettings.yaml":"RiotGamesPrivateSettings.yaml"}}}}`)
	out, err := upgradeRiotPlatformsEntry(existing, embedded)
	if err != nil {
		t.Fatal(err)
	}
	var got platformsFile
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Platforms["Epic Games"]; !ok {
		t.Fatal("Epic Games entry was dropped")
	}
	if _, ok := got.Platforms["Riot Games"]; !ok {
		t.Fatal("Riot Games entry missing")
	}
}
