//go:build windows

package main

import (
	"context"
	"log"
	"nethernet-multi-server/internal/fleet"
	"os"
	"path/filepath"
	"time"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	dir := filepath.Dir(exe)
	f, err := os.OpenFile(filepath.Join(dir, "recovery-watch.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	log.SetOutput(f)
	host := fleet.NativeHost{Directory: dir, Client: fleet.PipeClient{}}
	log.Print("Watching managed worlds")
	watch := fleet.Watch{Host: &host}
	for {
		watch.Step(context.Background(), log.Printf)
		time.Sleep(5 * time.Second)
	}
}
