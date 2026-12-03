package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDescriptor_RiotLoginFilesAreFiles(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", "Platforms.json"))
	if err != nil {
		t.Skip(err)
	}
	d, err := ParseDescriptor(raw, "Riot Games")
	if err != nil {
		t.Fatal(err)
	}
	privLive := ""
	for live, cache := range d.LoginFiles {
		if cache == "RiotGamesPrivateSettings.yaml" {
			privLive = live
		}
	}
	if privLive == "" {
		t.Fatal("missing PrivateSettings login entry")
	}
	if !strings.HasSuffix(strings.ReplaceAll(privLive, "/", "\\"), `Data\RiotGamesPrivateSettings.yaml`) {
		t.Fatalf("PrivateSettings live path should be the yaml file, got %q", privLive)
	}
	cfgLive := ""
	for live, cache := range d.LoginFiles {
		if cache == "RiotClientSettings.yaml" {
			cfgLive = live
		}
	}
	if !strings.HasSuffix(strings.ReplaceAll(cfgLive, "/", "\\"), `Config\RiotClientSettings.yaml`) {
		t.Fatalf("Settings live path should be the yaml file, got %q", cfgLive)
	}
	if !d.ExitBeforeSave {
		t.Fatal("ExitBeforeSave should be true for Riot")
	}
	for _, p := range d.PathListToClear {
		if strings.EqualFold(p, `%LocalAppData%\Riot Games\Riot Client\Data`) ||
			strings.EqualFold(p, `%LocalAppData%\Riot Games\Riot Client\Config`) {
			t.Fatalf("PathListToClear should not wipe entire Data/Config dirs, got %q", p)
		}
	}
}
