package platform

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	platformsJSONCache struct {
		mu     sync.RWMutex
		exeDir string
		data   []byte
		loaded bool
	}
)

func invalidatePlatformsJSONCache() {
	platformsJSONCache.mu.Lock()
	platformsJSONCache.loaded = false
	platformsJSONCache.data = nil
	platformsJSONCache.mu.Unlock()
}

// LoadPlatformsJSON returns the effective platforms configuration: the base
// Platforms.json (see [ResolvePlatformsJSONPath]) after optional merge with
// {UserDataDir}/Platforms.custom.json. Matching platform keys in the custom file
// replace the base entry; new keys are added. Custom file must be valid JSON with
// a top-level "Platforms" object.
//
// When the default base Platforms.json is missing under the user data folder,
// it is created from the embedded catalog (first run). An existing file is left
// unchanged so a copy applied via the UI persists until you use Restore default.
//
// The returned slice is cached internally and shared across callers; it must be
// treated as read-only. Callers that need to mutate the bytes should make a copy.
func LoadPlatformsJSON(exeDir string) ([]byte, error) {
	exeDir = filepath.Clean(exeDir)

	platformsJSONCache.mu.RLock()
	if platformsJSONCache.loaded && platformsJSONCache.exeDir == exeDir {
		data := platformsJSONCache.data
		platformsJSONCache.mu.RUnlock()
		return data, nil
	}
	platformsJSONCache.mu.RUnlock()

	if err := seedEmbeddedPlatforms(exeDir); err != nil {
		return nil, err
	}
	s, err := loadSettings(exeDir)
	if err != nil {
		return nil, err
	}
	basePath := resolvePlatformsPath(exeDir, s)
	base, err := os.ReadFile(basePath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", basePath, err)
	}
	if s.PlatformsJSONPath == "" {
		if merged, changed, err := addEmbeddedSteamPlatform(base, embeddedPlatformsJSON); err != nil {
			return nil, fmt.Errorf("restore embedded Steam platform: %w", err)
		} else if changed {
			if err := atomicWriteBytes(basePath, merged, 0o644); err != nil {
				return nil, fmt.Errorf("write %s: %w", basePath, err)
			}
			base = merged
		}
	}
	customPath := filepath.Join(UserDataDir(exeDir), "Platforms.custom.json")
	custom, err := os.ReadFile(customPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			platformsJSONCache.mu.Lock()
			platformsJSONCache.exeDir = exeDir
			platformsJSONCache.data = bytes.Clone(base)
			platformsJSONCache.loaded = true
			platformsJSONCache.mu.Unlock()
			return platformsJSONCache.data, nil
		}
		return nil, fmt.Errorf("read %s: %w", customPath, err)
	}
	out, err := mergePlatformsJSON(base, custom)
	if err != nil {
		return nil, fmt.Errorf("merge Platforms.custom.json: %w", err)
	}
	platformsJSONCache.mu.Lock()
	platformsJSONCache.exeDir = exeDir
	platformsJSONCache.data = bytes.Clone(out)
	platformsJSONCache.loaded = true
	platformsJSONCache.mu.Unlock()
	return platformsJSONCache.data, nil
}

func seedEmbeddedPlatforms(exeDir string) error {
	if len(embeddedPlatformsJSON) == 0 {
		return nil
	}
	ud := UserDataDir(exeDir)
	if err := os.MkdirAll(ud, 0o755); err != nil {
		return err
	}
	dest := filepath.Join(ud, "Platforms.json")
	st, err := os.Stat(dest)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return atomicWriteBytes(dest, bytes.Clone(embeddedPlatformsJSON), 0o644)
	}
	if st.IsDir() {
		return nil
	}
	existing, err := os.ReadFile(dest)
	if err != nil {
		return err
	}
	if !riotPlatformsJSONNeedsUpgrade(existing, embeddedPlatformsJSON) {
		return nil
	}
	upgraded, err := upgradeRiotPlatformsEntry(existing, embeddedPlatformsJSON)
	if err != nil {
		return err
	}
	return atomicWriteBytes(dest, upgraded, 0o644)
}

// riotPlatformsJSONNeedsUpgrade detects stale Riot catalogs that map whole
// Data/Config trees into yaml-named cache folders (causes Login success with
// no usable session restore), use the obsolete RiotClientPrivateSettings name,
// require optional Cookies/Sessions dirs, or miss ExitBeforeSave.
func riotPlatformsJSONNeedsUpgrade(existing, embedded []byte) bool {
	var cur, emb platformsFile
	if err := json.Unmarshal(existing, &cur); err != nil || cur.Platforms == nil {
		return true
	}
	if err := json.Unmarshal(embedded, &emb); err != nil {
		return false
	}
	embRiot, hasEmb := emb.Platforms["Riot Games"]
	if !hasEmb {
		return false
	}
	raw, ok := cur.Platforms["Riot Games"]
	if !ok {
		return true
	}
	_ = embRiot
	var riot struct {
		AllFilesRequired bool              `json:"AllFilesRequired"`
		LoginFiles       map[string]string `json:"LoginFiles"`
		ExitBeforeSave   bool              `json:"ExitBeforeSave"`
	}
	if err := json.Unmarshal(raw, &riot); err != nil {
		return true
	}
	if !riot.ExitBeforeSave {
		return true
	}
	// 5.0.1 required Cookies/Sessions that modern Riot Client often omits.
	if riot.AllFilesRequired {
		return true
	}
	hasGamesPrivate := false
	for live, cache := range riot.LoginFiles {
		liveNorm := strings.ToLower(strings.TrimRight(strings.ReplaceAll(live, "/", "\\"), `\`))
		cacheBase := strings.ToLower(filepath.Base(filepath.FromSlash(cache)))
		if (strings.HasSuffix(liveNorm, `\data`) || strings.HasSuffix(liveNorm, `\config`)) &&
			strings.Contains(cacheBase, ".") {
			return true
		}
		if strings.Contains(liveNorm, `riotclientprivatesettings.yaml`) ||
			cacheBase == "riotclientprivatesettings.yaml" {
			return true
		}
		if strings.HasSuffix(liveNorm, `riotgamesprivatesettings.yaml`) ||
			cacheBase == "riotgamesprivatesettings.yaml" {
			hasGamesPrivate = true
		}
	}
	if !hasGamesPrivate {
		return true
	}
	return false
}

func upgradeRiotPlatformsEntry(existing, embedded []byte) ([]byte, error) {
	var cur, emb platformsFile
	if err := json.Unmarshal(existing, &cur); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(embedded, &emb); err != nil {
		return nil, err
	}
	if cur.Platforms == nil {
		cur.Platforms = map[string]json.RawMessage{}
	}
	if riot, ok := emb.Platforms["Riot Games"]; ok {
		cur.Platforms["Riot Games"] = riot
	}
	if v := strings.TrimSpace(emb.Version); v != "" {
		cur.Version = v
	}
	return json.MarshalIndent(cur, "", "  ")
}

func mergePlatformsJSON(base, overlay []byte) ([]byte, error) {
	var main, over platformsFile
	if err := json.Unmarshal(base, &main); err != nil {
		return nil, err
	}
	if main.Platforms == nil {
		main.Platforms = map[string]json.RawMessage{}
	}
	if err := json.Unmarshal(overlay, &over); err != nil {
		return nil, err
	}
	if over.Platforms == nil {
		return base, nil
	}
	for k, v := range over.Platforms {
		main.Platforms[k] = v
	}
	return json.Marshal(main)
}
