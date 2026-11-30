//go:build windows

package main

import (
	"os/exec"

	"github.com/jchv/go-webview2"
)

func openWindow(url string) error {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Polka",
			Width:  1180,
			Height: 780,
			Center: true,
		},
	})
	if w == nil {
		return errNoWindow
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
	return nil
}

func openBrowser(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

var errNoWindow = errString("WebView2 window was not created")

type errString string

func (e errString) Error() string { return string(e) }
