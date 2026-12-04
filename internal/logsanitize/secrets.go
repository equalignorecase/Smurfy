package logsanitize

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/equalignorecase/Smurfy/internal/paths"
)

type idsFile struct {
	IDs map[string]string `json:"ids"`
}

func collectAccountIdentifiers() [][]string {
	var accounts [][]string
	accounts = append(accounts, collectLoginCacheAccounts()...)
	if u := osUsername(); u != "" {
		accounts = append(accounts, []string{u})
	}
	return accounts
}

func collectLoginCacheAccounts() [][]string {
	root, err := paths.DataRoot()
	if err != nil {
		return nil
	}
	loginCache := filepath.Join(root, "LoginCache")
	entries, err := os.ReadDir(loginCache)
	if err != nil {
		return nil
	}
	var accounts [][]string
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(loginCache, ent.Name(), "ids.json"))
		if err != nil {
			continue
		}
		var f idsFile
		if err := json.Unmarshal(data, &f); err != nil || len(f.IDs) == 0 {
			continue
		}
		for id, name := range f.IDs {
			id = strings.TrimSpace(id)
			name = strings.TrimSpace(name)
			var ids []string
			if id != "" {
				ids = append(ids, id)
			}
			if name != "" && !strings.EqualFold(name, id) {
				ids = append(ids, name)
			}
			if len(ids) > 0 {
				accounts = append(accounts, ids)
			}
		}
	}
	return accounts
}

func osUsername() string {
	if name := strings.TrimSpace(os.Getenv("USERNAME")); name != "" {
		return name
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(filepath.Base(home))
}
