//go:build windows

package winplat

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

func startExeCmd(file string, args []string, cwd string) error {
	if _, err := os.Stat(file); err != nil {
		return errStr("file not found: " + file)
	}
	cmd := exec.Command(file, args...)
	if cwd != "" {
		cmd.Dir = cwd
	} else {
		cmd.Dir = filepath.Dir(file)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	return cmd.Start()
}

// SetStartup writes or removes the current-user Run key. No PowerShell.
func SetStartup(enabled bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enabled {
		_ = k.DeleteValue("Polka")
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue("Polka", exe)
}
