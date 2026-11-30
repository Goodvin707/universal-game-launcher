package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Settings is the only thing persisted between launches. The game list is not.
type Settings struct {
	Folders          []string `json:"folders"`
	Favorites        []string `json:"favorites"`
	Hidden           []string `json:"hidden"`
	SteamGridDBKey   string   `json:"steamGridDbKey"`
	LaunchAtStartup  bool     `json:"launchAtStartup"`
	IncludeStartMenu bool     `json:"includeStartMenu"`
}

func Default() Settings { return Settings{} }

func Dir() string {
	if d := strings.TrimSpace(os.Getenv("POLKA_DATA_DIR")); d != "" {
		return d
	}
	if runtime.GOOS == "windows" {
		if app := os.Getenv("APPDATA"); app != "" {
			return filepath.Join(app, "Polka")
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".polka")
}

func Path() string { return filepath.Join(Dir(), "library.json") }

func Load() Settings {
	buf, err := os.ReadFile(Path())
	if err != nil {
		return Default()
	}
	var s Settings
	if json.Unmarshal(buf, &s) != nil {
		return Default()
	}
	s.Folders = unique(s.Folders)
	s.Favorites = unique(s.Favorites)
	s.Hidden = unique(s.Hidden)
	s.SteamGridDBKey = strings.TrimSpace(s.SteamGridDBKey)
	return s
}

func Save(s Settings) error {
	s.Folders = unique(s.Folders)
	s.Favorites = unique(s.Favorites)
	s.Hidden = unique(s.Hidden)
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return err
	}
	buf, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path(), buf, 0o600)
}

func Key(s Settings) string {
	if v := strings.TrimSpace(os.Getenv("STEAMGRIDDB_API_KEY")); v != "" {
		return v
	}
	return strings.TrimSpace(s.SteamGridDBKey)
}

func unique(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, item := range in {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		k := strings.ToLower(item)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, item)
	}
	return out
}
