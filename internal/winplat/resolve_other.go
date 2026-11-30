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

var errOnlyWindows = errStr("запуск и реестр доступны в Windows-сборке")

type errStr string

func (e errStr) Error() string { return string(e) }
