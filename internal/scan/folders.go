package scan

import (
	"os"
	"path/filepath"
	"strings"
)

func scanFolders(roots []string) []Game {
	var games []Game
	seen := map[string]struct{}{}
	for _, root := range roots {
		if root == "" || !isDir(root) {
			continue
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		if exe := pickExe(fileNames(entries), filepath.Base(root)); exe != "" {
			pushFolder(&games, seen, filepath.Base(root), join(root, exe), root)
		}
		added := 0
		for _, ent := range entries {
			if !ent.IsDir() || added >= 200 {
				continue
			}
			low := strings.ToLower(ent.Name())
			if low == "redist" || low == "_redist" || low == "directx" || low == "installer" {
				continue
			}
			dir := join(root, ent.Name())
			exe := findExe(dir, ent.Name(), 2)
			if exe == "" {
				continue
			}
			if pushFolder(&games, seen, ent.Name(), exe, dir) {
				added++
			}
		}
	}
	return games
}

func pushFolder(games *[]Game, seen map[string]struct{}, name, exe, install string) bool {
	id := "folder:" + canon(exe)
	if _, ok := seen[id]; ok {
		return false
	}
	seen[id] = struct{}{}
	title := strings.TrimSpace(strings.ReplaceAll(name, "_", " "))
	if title == "" {
		title = filepath.Base(exe)
	}
	*games = append(*games, Game{
		ID: id, Source: SourceFolder, Name: title,
		Note: "Added from a folder", InstallPath: install,
		Launch: Launch{Kind: "exe", File: exe, Cwd: install},
	})
	return true
}

func fileNames(entries []os.DirEntry) []string {
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}

func findExe(dir, folder string, depth int) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	if exe := pickExe(fileNames(entries), folder); exe != "" {
		return join(dir, exe)
	}
	if depth <= 0 {
		return ""
	}
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		if found := findExe(join(dir, ent.Name()), folder, depth-1); found != "" {
			return found
		}
	}
	return ""
}

func pickExe(names []string, folder string) string {
	var cands []string
	for _, name := range names {
		if strings.HasSuffix(strings.ToLower(name), ".exe") && !ignoredExe(name) {
			cands = append(cands, name)
		}
	}
	if len(cands) == 0 {
		return ""
	}
	best := cands[0]
	bestScore := exeScore(best, folder)
	for _, name := range cands[1:] {
		if s := exeScore(name, folder); s > bestScore {
			best, bestScore = name, s
		}
	}
	return best
}

func exeScore(file, folder string) int {
	base := strings.ToLower(strings.TrimSuffix(file, filepath.Ext(file)))
	fold := strings.ToLower(folder)
	if fold != "" && base == fold {
		return 100
	}
	if fold != "" && (strings.Contains(base, fold) || strings.Contains(fold, base)) {
		return 50
	}
	return 1
}
