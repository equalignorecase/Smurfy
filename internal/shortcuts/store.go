package shortcuts

import (
	"strings"

	"github.com/equalignorecase/Smurfy/internal/platform"
)

func loadEntries(platformKey string) ([]platform.GameShortcutEntry, error) {
	platformKey = strings.TrimSpace(platformKey)
	ps, err := platform.LoadPlatformSettings(platformKey)
	if err != nil {
		return nil, err
	}
	return ps.Shortcuts, nil
}

func saveEntries(platformKey string, entries []platform.GameShortcutEntry) error {
	platformKey = strings.TrimSpace(platformKey)
	ps, err := platform.LoadPlatformSettings(platformKey)
	if err != nil {
		return err
	}
	ps.Shortcuts = entries
	return platform.SavePlatformSettings(platformKey, ps)
}
