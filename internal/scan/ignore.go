package scan

import (
	"path/filepath"
	"regexp"
	"strings"
)

var denyExe = map[string]struct{}{
	"steam.exe": {}, "steamservice.exe": {}, "steamwebhelper.exe": {},
	"epicgameslauncher.exe": {}, "galaxyclient.exe": {}, "galaxyclient helper.exe": {},
	"galaxyclientservice.exe": {}, "battle.net.exe": {},
	"chrome.exe": {}, "msedge.exe": {}, "firefox.exe": {}, "brave.exe": {}, "opera.exe": {},
	"spotify.exe": {}, "discord.exe": {}, "telegram.exe": {}, "slack.exe": {}, "zoom.exe": {},
	"obs64.exe": {}, "obs32.exe": {}, "code.exe": {}, "cursor.exe": {},
	"explorer.exe": {}, "cmd.exe": {}, "powershell.exe": {}, "pwsh.exe": {}, "wt.exe": {},
	"notepad.exe": {}, "notepad++.exe": {}, "7zfm.exe": {}, "winrar.exe": {},
	"excel.exe": {}, "winword.exe": {}, "powerpnt.exe": {}, "outlook.exe": {}, "onenote.exe": {},
	"teams.exe": {}, "ms-teams.exe": {}, "python.exe": {}, "pythonw.exe": {}, "node.exe": {},
	"unitycrashhandler64.exe": {}, "unitycrashhandler32.exe": {}, "crashreportclient.exe": {},
	"crashpad_handler.exe": {},
}

var denyExeRE = regexp.MustCompile(`(?i)^(unins\d*|uninstall|setup|installer|updater|update|vc_redist.*|dxsetup)\.exe$`)
var denyLinkName = regexp.MustCompile(`(?i)(uninstall|unins\d*|удален|деинстал|readme|^help$|eula|^url$|website)`)

func ignoredExe(name string) bool {
	n := strings.ToLower(name)
	if _, ok := denyExe[n]; ok {
		return true
	}
	return denyExeRE.MatchString(name)
}

func ignoredTarget(path string) bool {
	if ignoredExe(filepath.Base(path)) {
		return true
	}
	folded := "/" + strings.ToLower(strings.ReplaceAll(path, `\`, `/`)) + "/"
	parts := []string{"/windows/", "/windowsapps/", "/system32/", "/syswow64/", "/microsoft/edge/", "/google/chrome/", "/mozilla firefox/", "/windows defender/", "/common files/"}
	for _, p := range parts {
		if strings.Contains(folded, p) {
			return true
		}
	}
	return false
}
