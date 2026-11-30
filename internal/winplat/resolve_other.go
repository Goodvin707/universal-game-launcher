//go:build !windows

package winplat

import "polka/internal/scan"

// Resolve has no registry and no Win32 calls. Discovery tests build Input themselves.
func Resolve(folders []string, _ bool) scan.Input {
	return scan.Input{Folders: folders}
}

func Desktop() string { return "" }

func SetStartup(bool) error { return errOnlyWindows }

func Launch(scan.Launch) error { return errOnlyWindows }

var errOnlyWindows = errStr("launch and the registry are only available in the Windows build")

type errStr string

func (e errStr) Error() string { return string(e) }
