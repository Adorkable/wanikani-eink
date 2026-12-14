// Command entry is the AppLoad backend for the WaniKani reMarkable app.
// AppLoad starts it with the path of the frontend socket as its argument.
package main

import (
	"encoding/json"
	"io"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	_ "golang.org/x/crypto/x509roots/fallback" // CA roots if the tablet has none

	"github.com/Adorkable/rmwani-kani/backend/core"
)

func main() {
	home := os.Getenv("HOME")
	if home == "" {
		home = "/home/root"
	}
	paths := core.Paths{
		ConfigDir: filepath.Join(home, ".config", "wanikani-rm"),
		CacheDir:  filepath.Join(home, ".cache", "wanikani-rm"),
	}
	os.MkdirAll(paths.CacheDir, 0o755)
	if f, err := os.OpenFile(filepath.Join(paths.CacheDir, "backend.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644); err == nil {
		log.SetOutput(io.MultiWriter(os.Stderr, f))
	}
	log.Printf("wanikani %s", core.Version)

	if len(os.Args) < 2 {
		log.Fatal("usage: entry <appload socket>")
	}
	conn, err := DialAppLoad(os.Args[1])
	if err != nil {
		log.Fatalf("connect to AppLoad: %v", err)
	}

	app := core.NewApp(paths, func(v core.View) {
		data, _ := json.Marshal(v)
		if err := conn.Write(core.MsgView, data); err != nil {
			log.Printf("send view: %v", err)
		}
	}, rand.New(rand.NewSource(time.Now().UnixNano())))

	stop := make(chan struct{})
	go func() {
		defer close(stop)
		for {
			m, err := conn.Read()
			if err != nil {
				log.Printf("socket closed: %v", err)
				return
			}
			if m.Type == msgSystemTerminate {
				return
			}
			app.Post(func() { app.Handle(m.Type, m.Payload) })
		}
	}()
	app.Loop(stop)
}
