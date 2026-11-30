package scan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type gogInfo struct {
	Name      string    `json:"name"`
	GameID    string    `json:"gameId"`
	PlayTasks []gogTask `json:"playTasks"`
}

type gogTask struct {
	Category   string `json:"category"`
	IsPrimary  bool   `json:"isPrimary"`
	Path       string `json:"path"`
	Type       string `json:"type"`
	WorkingDir string `json:"workingDir"`
}

func scanGog(entries []GogInstall) []Game {
	var games []Game
	seen := map[string]struct{}{}
	for _, ent := range entries {
		g, ok := gogGame(ent)
		if !ok {
			continue
		}
		if _, dup := seen[g.ID]; dup {
			continue
		}
		seen[g.ID] = struct{}{}
		games = append(games, g)
	}
	return games
}

func gogGame(ent GogInstall) (Game, bool) {
	if ent.Path == "" || !isDir(ent.Path) {
		return Game{}, false
	}
	info := readGogInfo(ent)
	name := strings.TrimSpace(ent.Name)
	if name == "" && info != nil {
		name = strings.TrimSpace(info.Name)
	}
	if name == "" {
		return Game{}, false
	}
	file, cwd := resolveGogExe(ent, info)
	if file == "" || !exists(file) {
		return Game{}, false
	}
	id := ent.ID
	if id == "" && info != nil {
		id = info.GameID
	}
	if id == "" {
		id = canon(file)
	}
	g := Game{
		ID: "gog:" + id, Source: SourceGOG, Name: name, InstallPath: ent.Path,
		Launch: Launch{Kind: "exe", File: file, Cwd: cwd},
	}
	if cover := gogCover(ent.Path, id); cover != "" {
		g.CoverPath = cover
	}
	return g, true
}

func readGogInfo(ent GogInstall) *gogInfo {
	names := []string{}
	if ent.ID != "" {
		names = append(names, "goggame-"+ent.ID+".info")
	}
	entries, err := os.ReadDir(ent.Path)
	if err == nil {
		for _, e := range entries {
			if strings.HasPrefix(strings.ToLower(e.Name()), "goggame-") && strings.HasSuffix(strings.ToLower(e.Name()), ".info") {
				names = append(names, e.Name())
			}
		}
	}
	for _, name := range names {
		text, ok := readText(join(ent.Path, name), 2_000_000)
		if !ok {
			continue
		}
		var info gogInfo
		if json.Unmarshal([]byte(text), &info) == nil {
			return &info
		}
	}
	return nil
}

func resolveGogExe(ent GogInstall, info *gogInfo) (string, string) {
	cmd := strings.TrimSpace(ent.LaunchCommand)
	if cmd != "" && (strings.Contains(strings.ToLower(cmd), "galaxyclient.exe") || strings.Contains(strings.ToLower(cmd), "/command=rungame")) {
		file, args := splitCmd(cmd)
		if strings.HasSuffix(strings.ToLower(file), ".exe") && exists(file) {
			cwd := ent.WorkingDir
			if cwd == "" {
				cwd = ent.Path
			}
			_ = args
			return file, cwd
		}
	}
	if info != nil {
		var task *gogTask
		for i := range info.PlayTasks {
			t := &info.PlayTasks[i]
			if t.IsPrimary && t.Type != "URLTask" && t.Path != "" {
				task = t
				break
			}
		}
		if task == nil {
			for i := range info.PlayTasks {
				t := &info.PlayTasks[i]
				if t.Category == "game" && t.Path != "" {
					task = t
					break
				}
			}
		}
		if task != nil {
			file := task.Path
			if !filepath.IsAbs(file) {
				file = join(ent.Path, filepath.FromSlash(strings.ReplaceAll(task.Path, `\`, `/`)))
			}
			if strings.HasSuffix(strings.ToLower(file), ".exe") && exists(file) {
				cwd := ent.Path
				if task.WorkingDir != "" && task.WorkingDir != "." {
					if filepath.IsAbs(task.WorkingDir) {
						cwd = task.WorkingDir
					} else {
						cwd = join(ent.Path, task.WorkingDir)
					}
				}
				return file, cwd
			}
		}
	}
	if strings.TrimSpace(ent.Exe) != "" {
		file := ent.Exe
		if !filepath.IsAbs(file) {
			file = join(ent.Path, filepath.FromSlash(strings.ReplaceAll(ent.Exe, `\`, `/`)))
		}
		if exists(file) {
			cwd := ent.WorkingDir
			if cwd == "" {
				cwd = ent.Path
			}
			return file, cwd
		}
	}
	return "", ""
}

func gogCover(dir, id string) string {
	if id == "" {
		return ""
	}
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".webp", ".svg", ".ico"} {
		p := join(dir, "goggame-"+id+ext)
		if exists(p) {
			return p
		}
	}
	return ""
}

func splitCmd(line string) (string, []string) {
	var tokens []string
	var cur strings.Builder
	quote := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '"' {
			quote = !quote
			continue
		}
		if !quote && (c == ' ' || c == '\t') {
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	if len(tokens) == 0 {
		return "", nil
	}
	return tokens[0], tokens[1:]
}
