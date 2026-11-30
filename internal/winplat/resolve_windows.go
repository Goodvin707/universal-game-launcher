//go:build windows

package winplat

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"polka/internal/scan"
)

// Resolve reads Steam, Epic and GOG from the registry and the real desktop
// folder from the shell. It does not start PowerShell.
func Resolve(folders []string, includeStartMenu bool) scan.Input {
	in := scan.Input{
		SteamRoots:   steamRoots(),
		EpicDataDirs: epicData(),
		Gog:          gogGames(),
		XboxRoots:    xboxRoots(),
		Desktop:      Desktop(),
		Folders:      folders,
		Running:      runningImages(),
		CheckSteam:   true,
	}
	if includeStartMenu {
		in.StartMenu = startMenu()
	}
	return in
}

// Desktop is the folder the user actually sees, including an OneDrive redirect.
// Only this folder is scanned, so a shortcut deleted from the desktop is gone.
func Desktop() string {
	p, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
	if err == nil && p != "" {
		return p
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
}

func startMenu() string {
	p, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if err == nil && p != "" {
		return p
	}
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
}

func steamRoots() []string {
	var candidates []string
	if p, ok := regString(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"); ok {
		candidates = append(candidates, p)
	}
	for _, path := range []string{`SOFTWARE\WOW6432Node\Valve\Steam`, `SOFTWARE\Valve\Steam`} {
		if p, ok := regString(registry.LOCAL_MACHINE, path, "InstallPath"); ok {
			candidates = append(candidates, p)
		}
	}
	if p := os.Getenv("ProgramFiles(x86)"); p != "" {
		candidates = append(candidates, filepath.Join(p, "Steam"))
	}
	if p := os.Getenv("ProgramFiles"); p != "" {
		candidates = append(candidates, filepath.Join(p, "Steam"))
	}
	seen := map[string]struct{}{}
	var roots []string
	for _, c := range candidates {
		c = filepath.Clean(expand(c))
		key := strings.ToLower(c)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if st, err := os.Stat(filepath.Join(c, "steam.exe")); err == nil && !st.IsDir() {
			roots = append(roots, c)
			continue
		}
		if st, err := os.Stat(filepath.Join(c, "steamapps")); err == nil && st.IsDir() {
			roots = append(roots, c)
		}
	}
	return roots
}

func epicData() []string {
	var dirs []string
	for _, path := range []string{
		`SOFTWARE\Epic Games\EpicGamesLauncher`,
		`SOFTWARE\WOW6432Node\Epic Games\EpicGamesLauncher`,
	} {
		if p, ok := regString(registry.LOCAL_MACHINE, path, "AppDataPath"); ok {
			dirs = append(dirs, filepath.Clean(p))
		}
	}
	if pd := os.Getenv("ProgramData"); pd != "" {
		dirs = append(dirs, filepath.Join(pd, "Epic", "EpicGamesLauncher", "Data"))
	}
	return unique(dirs)
}

func gogGames() []scan.GogInstall {
	var out []scan.GogInstall
	for _, path := range []string{`SOFTWARE\WOW6432Node\GOG.com\Games`, `SOFTWARE\GOG.com\Games`} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		names, err := k.ReadSubKeyNames(0)
		k.Close()
		if err != nil {
			continue
		}
		for _, name := range names {
			sub, err := registry.OpenKey(registry.LOCAL_MACHINE, path+`\`+name, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			out = append(out, scan.GogInstall{
				ID:            name,
				Name:          regGet(sub, "gameName"),
				Path:          regGet(sub, "path"),
				Exe:           regGet(sub, "exe"),
				LaunchCommand: regGet(sub, "launchCommand"),
				WorkingDir:    regGet(sub, "workingDir"),
			})
			sub.Close()
		}
	}
	return out
}

func xboxRoots() []string {
	var roots []string
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		roots = append(roots, filepath.Join(pf, "ModifiableWindowsApps"))
	}
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return unique(roots)
	}
	for i := uint(0); i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		letter := string(rune('A' + i))
		root := letter + `:\`
		ptr, err := windows.UTF16PtrFromString(root)
		if err != nil {
			continue
		}
		if windows.GetDriveType(ptr) != windows.DRIVE_FIXED {
			continue
		}
		roots = append(roots, filepath.Join(letter+`:`, "XboxGames"))
	}
	return unique(roots)
}

func runningImages() []string {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return nil
	}
	var paths []string
	for {
		if pe.ProcessID != 0 {
			if p, ok := processPath(pe.ProcessID); ok {
				paths = append(paths, p)
			}
		}
		if err := windows.Process32Next(snap, &pe); err != nil {
			break
		}
	}
	return paths
}

func processPath(pid uint32) (string, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return "", false
	}
	if size > uint32(len(buf)) {
		return "", false
	}
	return windows.UTF16ToString(buf[:size]), true
}

func regString(root registry.Key, path, name string) (string, bool) {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	v = strings.TrimSpace(v)
	if err != nil || v == "" {
		return "", false
	}
	return expand(v), true
}

func regGet(k registry.Key, name string) string {
	v, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return v
}

func expand(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			b.WriteByte(s[i])
			continue
		}
		j := strings.IndexByte(s[i+1:], '%')
		if j < 0 {
			b.WriteByte(s[i])
			continue
		}
		j += i + 1
		if v := os.Getenv(s[i+1 : j]); v != "" {
			b.WriteString(v)
		} else {
			b.WriteString(s[i : j+1])
		}
		i = j
	}
	return b.String()
}

func unique(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		k := strings.ToLower(s)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, s)
	}
	return out
}

// Launch starts a game with ShellExecute or CreateProcess. No shell, no PowerShell.
func Launch(l scan.Launch) error {
	switch l.Kind {
	case "uri":
		if err := shellOpen(l.URI); err != nil && l.Fallback != "" {
			return startExe(l.Fallback, nil, l.FallbackCwd)
		} else {
			return err
		}
	case "exe":
		return startExe(l.File, l.Args, l.Cwd)
	case "appsfolder":
		return shellOpen(`shell:AppsFolder\` + l.AppUserModelID)
	default:
		return errBadLaunch
	}
}

func shellOpen(target string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	if err := windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return errShell
	}
	return nil
}

func startExe(file string, args []string, cwd string) error {
	if file == "" {
		return errBadLaunch
	}
	return startExeCmd(file, args, cwd)
}

var errBadLaunch = errStr("invalid launch")
var errShell = errStr("Windows did not open the link. Check that the launcher is installed.")

type errStr string

func (e errStr) Error() string { return string(e) }
