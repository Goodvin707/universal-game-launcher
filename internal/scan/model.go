// Package scan finds installed games by reading files and, on Windows, the
// registry. It never starts PowerShell.
package scan

// Source is where a game was found.
type Source string

const (
	SourceSteam    Source = "steam"
	SourceEpic     Source = "epic"
	SourceGOG      Source = "gog"
	SourceXbox     Source = "xbox"
	SourceShortcut Source = "shortcut"
	SourceFolder   Source = "folder"
)

// NoteSteamManual is a non-library shortcut stored inside Steam.
// Dedupe treats it as loose, the same way as a desktop shortcut.
const NoteSteamManual = "Added to Steam manually"

// Launch describes how to start a game without a shell.
type Launch struct {
	Kind           string   `json:"kind"` // uri, exe, appsfolder
	URI            string   `json:"uri,omitempty"`
	File           string   `json:"file,omitempty"`
	Args           []string `json:"args,omitempty"`
	Cwd            string   `json:"cwd,omitempty"`
	Fallback       string   `json:"fallback,omitempty"`
	FallbackCwd    string   `json:"fallbackCwd,omitempty"`
	AppUserModelID string   `json:"appUserModelId,omitempty"`
}

// Game is one installed title.
type Game struct {
	ID          string `json:"id"`
	Source      Source `json:"source"`
	Name        string `json:"name"`
	Note        string `json:"note,omitempty"`
	InstallPath string `json:"installPath,omitempty"`
	CoverPath   string `json:"coverPath,omitempty"`
	NeedsUpdate bool   `json:"needsUpdate,omitempty"`
	Running     bool   `json:"running,omitempty"`
	// LnkPath is the shortcut file itself. When that file is deleted, the
	// game disappears on the next scan.
	LnkPath string `json:"lnkPath,omitempty"`
	Launch  Launch `json:"launch"`
}

// GogInstall is one GOG registry entry, already read by the OS layer.
type GogInstall struct {
	ID            string
	Name          string
	Path          string
	Exe           string
	LaunchCommand string
	WorkingDir    string
}

// Input is everything Collect needs. The Windows layer fills it from the
// registry and Win32 APIs. Tests fill it from temp directories.
type Input struct {
	SteamRoots   []string
	EpicDataDirs []string
	Gog          []GogInstall
	XboxRoots    []string
	// Desktop is the real shell desktop (one folder). Shortcuts live only here
	// unless StartMenu is also set.
	Desktop   string
	StartMenu string
	Folders   []string
	// Running is full paths of currently running executables.
	Running []string
	// CheckSteam adds a notice when SteamRoots is empty.
	CheckSteam bool
}

// Result is a fresh library. Nothing here is cached from a previous launch.
type Result struct {
	Games   []Game   `json:"games"`
	Notices []string `json:"notices"`
}
