package scan

import (
	"os"
	"path/filepath"
	"strings"
)

// scanShortcuts reads .lnk files that are on disk right now. A deleted shortcut
// is simply not here. The id is the .lnk path, not the target exe, so removing
// the desktop icon removes the game even if the exe is still installed.
func scanShortcuts(dirs []string) []Game {
	var games []Game
	seen := map[string]struct{}{}
	for _, dir := range dirs {
		if dir == "" || !isDir(dir) {
			continue
		}
		walkLinks(dir, 0, 2, &games, seen)
	}
	return games
}

func walkLinks(dir string, depth, max int, games *[]Game, seen map[string]struct{}) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	skip := map[string]struct{}{
		"windows administrative tools": {}, "administrative tools": {},
		"windows accessories": {}, "accessories": {}, "system tools": {},
		"accessibility": {}, "maintenance": {}, "windows powershell": {},
		"powershell": {}, "startup": {}, "windows system": {},
	}
	for _, ent := range entries {
		name := ent.Name()
		full := join(dir, name)
		if ent.IsDir() {
			if depth >= max {
				continue
			}
			if _, ok := skip[strings.ToLower(name)]; ok {
				continue
			}
			walkLinks(full, depth+1, max, games, seen)
			continue
		}
		if !strings.HasSuffix(strings.ToLower(name), ".lnk") {
			continue
		}
		g, ok := shortcutGame(full)
		if !ok {
			continue
		}
		if _, dup := seen[g.ID]; dup {
			continue
		}
		seen[g.ID] = struct{}{}
		*games = append(*games, g)
	}
}

func shortcutGame(lnkPath string) (Game, bool) {
	display := strings.TrimSuffix(filepath.Base(lnkPath), filepath.Ext(lnkPath))
	display = strings.TrimSpace(display)
	if display == "" || denyLinkName.MatchString(display) {
		return Game{}, false
	}
	buf, err := os.ReadFile(lnkPath)
	if err != nil || len(buf) > 256_000 {
		return Game{}, false
	}
	target, ok := parseLnk(buf)
	if !ok {
		return Game{}, false
	}
	exe := target.Path
	if exe != "" && !filepath.IsAbs(exe) {
		exe = join(filepath.Dir(lnkPath), exe)
	}
	if !strings.HasSuffix(strings.ToLower(exe), ".exe") || ignoredTarget(exe) || !exists(exe) {
		return Game{}, false
	}
	cwd := target.WorkDir
	if cwd == "" || !exists(cwd) {
		cwd = filepath.Dir(exe)
	}
	return Game{
		ID:          "shortcut:" + canon(lnkPath),
		Source:      SourceShortcut,
		Name:        display,
		Note:        "Ярлык на рабочем столе",
		InstallPath: cwd,
		LnkPath:     lnkPath,
		Launch:      Launch{Kind: "exe", File: exe, Cwd: cwd},
	}, true
}
