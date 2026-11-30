package scan

import (
	"path/filepath"
	"sort"
	"strings"
)

// Collect reads the disk described by in. It does not remember previous scans:
// a shortcut that is no longer on disk is not returned.
func Collect(in Input) Result {
	var games []Game
	var notices []string
	if in.CheckSteam && len(in.SteamRoots) == 0 {
		notices = append(notices, "Клиент Steam не найден. Пока его нет, игры Steam в библиотеке не появятся.")
	}
	steamGames, _ := scanSteam(in.SteamRoots)
	var sawSteamExe bool
	for _, root := range in.SteamRoots {
		if exists(join(root, "steam.exe")) {
			sawSteamExe = true
			break
		}
	}
	if len(in.SteamRoots) > 0 && !sawSteamExe {
		notices = append(notices, "Папка Steam есть, но steam.exe не найден. Запуск через steam:// может не сработать.")
	}
	games = append(games, steamGames...)
	games = append(games, scanEpic(in.EpicDataDirs)...)
	games = append(games, scanGog(in.Gog)...)
	games = append(games, scanXbox(in.XboxRoots)...)
	var shortcutDirs []string
	if in.Desktop != "" {
		shortcutDirs = append(shortcutDirs, in.Desktop)
	}
	if in.StartMenu != "" {
		shortcutDirs = append(shortcutDirs, in.StartMenu)
	}
	games = append(games, scanShortcuts(shortcutDirs)...)
	games = append(games, scanFolders(in.Folders)...)
	games = dedupe(games)
	markRunning(games, in.Running)
	sort.Slice(games, func(i, j int) bool {
		return strings.ToLower(games[i].Name) < strings.ToLower(games[j].Name)
	})
	return Result{Games: games, Notices: notices}
}

func dedupe(games []Game) []Game {
	ordered := append([]Game(nil), games...)
	sort.SliceStable(ordered, func(i, j int) bool { return priority(ordered[i]) < priority(ordered[j]) })
	var kept []Game
	for _, g := range ordered {
		exe := exeOf(g)
		shadowed := false
		for _, other := range kept {
			if other.ID == g.ID {
				shadowed = true
				break
			}
			otherExe := exeOf(other)
			if exe != "" && otherExe != "" && canon(exe) == canon(otherExe) {
				shadowed = true
				break
			}
			loose := g.Source == SourceShortcut || g.Source == SourceFolder || g.Note == "Добавлена в Steam вручную"
			if loose && exe != "" && other.InstallPath != "" && inside(other.InstallPath, exe) {
				shadowed = true
				break
			}
		}
		if !shadowed {
			kept = append(kept, g)
		}
	}
	return kept
}

func priority(g Game) int {
	if g.Note == "Добавлена в Steam вручную" {
		return 40
	}
	switch g.Source {
	case SourceSteam:
		return 0
	case SourceEpic:
		return 10
	case SourceGOG:
		return 20
	case SourceXbox:
		return 30
	case SourceFolder:
		return 45
	case SourceShortcut:
		return 50
	default:
		return 90
	}
}

func exeOf(g Game) string {
	if g.Launch.Kind == "exe" {
		return g.Launch.File
	}
	if g.Launch.Fallback != "" {
		return g.Launch.Fallback
	}
	return ""
}

func markRunning(games []Game, running []string) {
	if len(running) == 0 {
		return
	}
	for i := range games {
		if games[i].InstallPath == "" {
			continue
		}
		for _, exe := range running {
			if exe == "" || helperProcess(exe) {
				continue
			}
			if inside(games[i].InstallPath, exe) {
				games[i].Running = true
				break
			}
		}
	}
}

func helperProcess(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return strings.Contains(base, "steam") || strings.Contains(base, "crash") || strings.Contains(base, "easyanticheat")
}
