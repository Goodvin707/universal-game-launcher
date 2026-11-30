package scan

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type epicItem struct {
	DisplayName      string `json:"DisplayName"`
	InstallLocation  string `json:"InstallLocation"`
	LaunchExecutable string `json:"LaunchExecutable"`
	AppName          string `json:"AppName"`
	CatalogNamespace string `json:"CatalogNamespace"`
	CatalogItemID    string `json:"CatalogItemId"`
	BIsApplication   *bool  `json:"bIsApplication"`
	BIsIncomplete    bool   `json:"bIsIncompleteInstall"`
	MainGameAppName  string `json:"MainGameAppName"`
}

func scanEpic(dataDirs []string) []Game {
	seen := map[string]struct{}{}
	var games []Game
	for _, dir := range dataDirs {
		manifests := join(dir, "Manifests")
		entries, err := os.ReadDir(manifests)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".item") {
				continue
			}
			g, ok := epicGame(join(manifests, ent.Name()))
			if !ok {
				continue
			}
			if _, dup := seen[g.ID]; dup {
				continue
			}
			seen[g.ID] = struct{}{}
			games = append(games, g)
		}
	}
	return games
}

func epicGame(path string) (Game, bool) {
	text, ok := readText(path, 2_000_000)
	if !ok {
		return Game{}, false
	}
	var item epicItem
	if json.Unmarshal([]byte(text), &item) != nil {
		return Game{}, false
	}
	name := strings.TrimSpace(item.DisplayName)
	exeRel := strings.TrimSpace(item.LaunchExecutable)
	install := strings.TrimSpace(item.InstallLocation)
	app := strings.TrimSpace(item.AppName)
	if name == "" || exeRel == "" || install == "" || !isDir(install) {
		return Game{}, false
	}
	if item.BIsApplication != nil && !*item.BIsApplication {
		return Game{}, false
	}
	if item.BIsIncomplete {
		return Game{}, false
	}
	if item.MainGameAppName != "" && item.MainGameAppName != app {
		return Game{}, false
	}
	if strings.Contains(strings.ToLower(name), "epic games launcher") || strings.HasSuffix(strings.ToLower(exeRel), "epicgameslauncher.exe") {
		return Game{}, false
	}
	exe := exeRel
	if !filepath.IsAbs(exe) {
		exe = join(install, filepath.FromSlash(strings.ReplaceAll(exeRel, `\`, `/`)))
	}
	id := "epic:" + app
	if app == "" {
		id = "epic:" + canon(install)
	}
	launch := Launch{Kind: "exe", File: exe, Cwd: install}
	if uri := epicURI(item.CatalogNamespace, item.CatalogItemID, app); uri != "" {
		launch = Launch{Kind: "uri", URI: uri, Fallback: exe, FallbackCwd: install}
	}
	g := Game{ID: id, Source: SourceEpic, Name: name, InstallPath: install, Launch: launch}
	if exists(exe) {
		g.Launch.Fallback = exe
	}
	return g, true
}

func epicURI(ns, catalog, app string) string {
	ns, catalog, app = strings.TrimSpace(ns), strings.TrimSpace(catalog), strings.TrimSpace(app)
	if ns != "" && catalog != "" && app != "" {
		return "com.epicgames.launcher://apps/" + url.QueryEscape(ns+":"+catalog+":"+app) + "?action=launch&silent=true"
	}
	if app != "" {
		return "com.epicgames.launcher://apps/" + url.QueryEscape(app) + "?action=launch&silent=true"
	}
	return ""
}
