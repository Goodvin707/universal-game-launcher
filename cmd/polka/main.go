package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"

	"polka/internal/app"
)

func main() {
	srv := app.New()
	url, err := srv.Listen()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not open a local port:", err)
		os.Exit(1)
	}
	fmt.Println("Polka:", url)
	if runtime.GOOS == "windows" {
		if err := openWindow(url); err != nil {
			fmt.Fprintln(os.Stderr, "Window did not open, starting the browser:", err)
			openBrowser(url)
			wait()
		}
		return
	}
	openBrowser(url)
	wait()
}

func wait() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	<-ch
}
