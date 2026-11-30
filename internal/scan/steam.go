package scan

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var steamTools = map[string]struct{}{
	"228980": {}, "228981": {}, "228982": {}, "228983": {}, "228984": {},
	"228985": {}, "228986": {}, "228987": {}, "228988": {}, "228989": {}, "228990": {},
}

func scanSteam(roots []string) ([]Game, []string) {
	var games []Game
	var notes []string
	seenLib := map[string]string{}
	addLib := func(p string) {
		if p == "" {
			return
		}
		if _, ok := seenLib[canon(p)]; !ok {
			seenLib[canon(p)] = p
		}
	}
	var okRoots []string
	for _, root := range roots {
		if !isDir(join(root, "steamapps")) && !exists(join(root, "steam.exe")) {
			continue
		}
		okRoots = append(okRoots, root)
		addLib(root)
		if text, ok := readText(join(root, "steamapps", "libraryfolders.vdf"), 2_000_000); ok {
			parsed, err := parseVDF(text)
			if err != nil {
				notes = append(notes, "Не удалось разобрать libraryfolders.vdf")
				continue
			}
			for _, extra := range libraryPaths(parsed) {
				addLib(extra)
			}
		}
	}
	seen := map[string]struct{}{}
	for _, lib := range seenLib {
		apps := join(lib, "steamapps")
		entries, err := os.ReadDir(apps)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			name := ent.Name()
			if ent.IsDir() || !strings.HasPrefix(strings.ToLower(name), "appmanifest_") || !strings.HasSuffix(strings.ToLower(name), ".acf") {
				continue
			}
			g, ok := gameFromManifest(join(apps, name), lib)
			if !ok {
				continue
			}
			if _, dup := seen[g.ID]; dup {
				continue
			}
			seen[g.ID] = struct{}{}
			if cover := steamCover(okRoots, strings.TrimPrefix(g.ID, "steam:")); cover != "" {
				g.CoverPath = cover
			}
			games = append(games, g)
		}
	}
	for _, root := range okRoots {
		games = append(games, steamUserShortcuts(root, seen)...)
	}
	_ = notes
	return games, notes
}

func libraryPaths(root vdfMap) []string {
	folders := asMap(pick(root, "libraryfolders", "LibraryFolders"))
	if folders == nil {
		return nil
	}
	var out []string
	for key, value := range folders {
		if s, ok := value.(string); ok {
			if isDigits(key) && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
			continue
		}
		if m := asMap(value); m != nil {
			if p := strings.TrimSpace(asString(pick(m, "path", "Path"))); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func gameFromManifest(path, library string) (Game, bool) {
	text, ok := readText(path, 2_000_000)
	if !ok {
		return Game{}, false
	}
	root, err := parseVDF(text)
	if err != nil {
		return Game{}, false
	}
	state := asMap(pick(root, "AppState", "appstate"))
	if state == nil {
		return Game{}, false
	}
	appid := strings.TrimSpace(asString(pick(state, "appid")))
	name := strings.TrimSpace(asString(pick(state, "name")))
	installdir := strings.TrimSpace(asString(pick(state, "installdir")))
	if appid == "" || name == "" {
		return Game{}, false
	}
	if _, tool := steamTools[appid]; tool || toolName(name) {
		return Game{}, false
	}
	flags, _ := strconv.Atoi(strings.TrimSpace(asString(pick(state, "StateFlags"))))
	if flags&4 == 0 {
		return Game{}, false
	}
	var install string
	if installdir != "" {
		install = join(library, "steamapps", "common", installdir)
		if !isDir(install) {
			return Game{}, false
		}
	}
	g := Game{
		ID:          "steam:" + appid,
		Source:      SourceSteam,
		Name:        name,
		InstallPath: install,
		NeedsUpdate: flags&2 != 0,
		Launch:      Launch{Kind: "uri", URI: "steam://run/" + appid},
	}
	return g, true
}

func toolName(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "redistributable") || strings.Contains(n, "dedicated server") || strings.Contains(n, "linux runtime") || strings.HasPrefix(n, "proton ") || strings.Contains(n, "steamworks common")
}

func steamCover(roots []string, appid string) string {
	rels := [][]string{
		{"appcache", "librarycache", appid, "library_600x900.jpg"},
		{"appcache", "librarycache", appid, "library_600x900.png"},
		{"appcache", "librarycache", appid, "library_600x900_2x.jpg"},
		{"appcache", "librarycache", appid, "header.jpg"},
		{"appcache", "librarycache", appid + "_library_600x900.jpg"},
		{"appcache", "librarycache", appid + "_header.jpg"},
	}
	for _, root := range roots {
		for _, rel := range rels {
			p := joinAll(append([]string{root}, rel...))
			if exists(p) {
				return p
			}
		}
	}
	return ""
}

func steamUserShortcuts(root string, seen map[string]struct{}) []Game {
	user := join(root, "userdata")
	entries, err := os.ReadDir(user)
	if err != nil {
		return nil
	}
	var games []Game
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		buf, err := os.ReadFile(join(user, ent.Name(), "config", "shortcuts.vdf"))
		if err != nil || len(buf) > 2_000_000 {
			continue
		}
		parsed, err := parseBinaryVDF(buf)
		if err != nil {
			continue
		}
		shortcuts := asMap(pick(parsed, "shortcuts"))
		for _, raw := range shortcuts {
			item := asMap(raw)
			if item == nil {
				continue
			}
			name := strings.TrimSpace(asString(pick(item, "AppName", "appname")))
			exe := stripQuotes(asString(pick(item, "Exe", "exe")))
			if name == "" || !strings.HasSuffix(strings.ToLower(exe), ".exe") || !exists(exe) {
				continue
			}
			id := "steam-shortcut:" + canon(exe)
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			cwd := stripQuotes(asString(pick(item, "StartDir")))
			if cwd == "" {
				cwd = filepath.Dir(exe)
			}
			games = append(games, Game{
				ID: id, Source: SourceSteam, Name: name,
				Note: "Добавлена в Steam вручную", InstallPath: cwd,
				Launch: Launch{Kind: "exe", File: exe, Cwd: cwd},
			})
		}
	}
	return games
}

func stripQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
