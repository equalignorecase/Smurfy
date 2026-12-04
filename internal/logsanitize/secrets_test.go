package logsanitize

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/equalignorecase/Smurfy/internal/paths"
)

func TestCollectLoginCacheAccounts(t *testing.T) {
	root := t.TempDir()
	paths.InitDataRoot(root)
	files := map[string]string{
		"Riot Games": `{"ids":{" riot-account-id ":" riot-account-name "}}`,
		"Corrupt":    `{"ids":{`,
		"Empty":      `{"ids":{}}`,
	}
	for platformName, contents := range files {
		dir := filepath.Join(root, "LoginCache", platformName)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "ids.json"), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := collectLoginCacheAccounts(); len(got) != 1 || len(got[0]) != 2 ||
		got[0][0] != "riot-account-id" || got[0][1] != "riot-account-name" {
		t.Fatalf("collectLoginCacheAccounts() = %v, want only the Riot account ID and name", got)
	}
}
