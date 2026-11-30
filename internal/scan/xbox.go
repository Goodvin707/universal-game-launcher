package scan

import (
	"encoding/xml"
	"os"
	"strings"
)

type xboxConfig struct {
	XMLName  xml.Name `xml:"Game"`
	Identity struct {
		Name string `xml:"Name,attr"`
	} `xml:"Identity"`
	Execs struct {
		List []xboxExec `xml:"Executable"`
	} `xml:"ExecutableList"`
	Visuals struct {
		DefaultDisplayName string `xml:"DefaultDisplayName,attr"`
		Logo480            string `xml:"Square480x480Logo,attr"`
		Logo150            string `xml:"Square150x150Logo,attr"`
	} `xml:"ShellVisuals"`
}

type xboxExec struct {
	Name string `xml:"Name,attr"`
	ID   string `xml:"Id,attr"`
}

func scanXbox(roots []string) []Game {
	var games []Game
	seen := map[string]struct{}{}
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if !ent.IsDir() {
				continue
			}
			base := join(root, ent.Name())
			cfg := join(base, "MicrosoftGame.config")
			if !exists(cfg) {
				cfg = join(base, "Content", "MicrosoftGame.config")
			}
			if !exists(cfg) {
				continue
			}
			g, ok := xboxGame(cfg)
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

func xboxGame(cfgPath string) (Game, bool) {
	text, ok := readText(cfgPath, 2_000_000)
	if !ok {
		return Game{}, false
	}
	var cfg xboxConfig
	if xml.Unmarshal([]byte(text), &cfg) != nil {
		return Game{}, false
	}
	name := strings.TrimSpace(cfg.Visuals.DefaultDisplayName)
	if name == "" || strings.HasPrefix(name, "ms-resource:") {
		name = strings.TrimSpace(cfg.Identity.Name)
	}
	if name == "" {
		return Game{}, false
	}
	var exeRel, appID string
	for _, ex := range cfg.Execs.List {
		if strings.HasSuffix(strings.ToLower(ex.Name), ".exe") {
			exeRel = ex.Name
			appID = ex.ID
			if strings.EqualFold(ex.ID, "Game") {
				break
			}
		}
	}
	if exeRel == "" {
		return Game{}, false
	}
	configDir := filepathDir(cfgPath)
	exe := firstExisting(configDir, exeRel)
	if exe == "" {
		return Game{}, false
	}
	logoRel := cfg.Visuals.Logo480
	if logoRel == "" {
		logoRel = cfg.Visuals.Logo150
	}
	g := Game{
		ID: "xbox:" + canon(exe), Source: SourceXbox, Name: name,
		InstallPath: gameRoot(configDir),
		Launch:      Launch{Kind: "exe", File: exe, Cwd: configDir},
	}
	if logoRel != "" {
		if logo := firstExisting(configDir, logoRel); logo != "" {
			g.CoverPath = logo
		}
	}
	_ = appID
	return g, true
}

func filepathDir(p string) string { return join(p, "..") }

func gameRoot(configDir string) string {
	if strings.EqualFold(baseName(configDir), "Content") {
		return join(configDir, "..")
	}
	return configDir
}

func baseName(p string) string {
	p = strings.TrimRight(strings.ReplaceAll(p, "/", `\`), `\`)
	if i := strings.LastIndex(p, `\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

func firstExisting(configDir, rel string) string {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return ""
	}
	parts := strings.FieldsFunc(rel, func(r rune) bool { return r == '/' || r == '\\' })
	cands := []string{
		joinAll(append([]string{configDir}, parts...)),
		joinAll(append([]string{configDir, ".."}, parts...)),
	}
	for _, c := range cands {
		if exists(c) {
			return c
		}
	}
	return ""
}
