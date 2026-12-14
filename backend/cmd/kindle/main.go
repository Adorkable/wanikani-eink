//go:build linux

// Command wanikani is the WaniKani review app for the Kindle Paperwhite 2.
// launch.sh (from KUAL) pauses the Kindle UI, runs it, and restores the UI.
// It links core in-process: core sends Views, the ui package draws them to
// the framebuffer, and taps from the touch panel become core messages.
package main

import (
	"flag"
	"image"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	_ "golang.org/x/crypto/x509roots/fallback" // the Kindle's CA bundle is old

	"github.com/Adorkable/rmwani-kani/backend/core"
	"github.com/Adorkable/rmwani-kani/backend/kindle/fb"
	"github.com/Adorkable/rmwani-kani/backend/kindle/input"
	"github.com/Adorkable/rmwani-kani/backend/kindle/ui"
)

func main() {
	fontPath := flag.String("font", "NotoSansJP-Regular.otf", "font file")
	configDir := flag.String("config", "/var/local/wanikani", "token and settings (not on the USB-visible /mnt/us)")
	cacheDir := flag.String("cache", "/var/local/wanikani/cache", "radical images")
	fbPath := flag.String("fb", "/dev/fb0", "framebuffer device")
	touchPath := flag.String("touch", "", "touch event device (default: auto-detect)")
	swap := flag.Bool("swapxy", false, "swap touch axes")
	mirrorX := flag.Bool("mirrorx", false, "mirror touch x")
	mirrorY := flag.Bool("mirrory", false, "mirror touch y")
	waveform := flag.Uint("waveform", fb.WaveformGC16, "waveform for partial updates (2 GC16, 5 GL16, 8 REAGL)")
	flashEvery := flag.Int("flash-every", 6, "full flash every N page changes")
	flag.Parse()
	log.SetFlags(log.Ldate | log.Ltime)
	log.Printf("wanikani %s: %s %s/%s", core.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)

	fonts, err := ui.LoadFont(*fontPath)
	if err != nil {
		log.Fatalf("font: %v", err)
	}
	d, err := fb.Open(*fbPath)
	if err != nil {
		log.Fatalf("framebuffer: %v", err)
	}
	defer d.Close()
	log.Printf("screen: %+v", d.Layout)

	all, touch := input.Scan()
	if *touchPath != "" {
		touch = nil
		for i := range all {
			if all[i].Path == *touchPath {
				touch = &all[i]
			}
		}
	}
	if touch == nil {
		for _, in := range all {
			log.Printf("input: %v", in)
		}
		log.Fatalf("no touch device found")
	}
	log.Printf("touch: %v", *touch)
	W, H := d.Width, d.Height
	toScreen := func(x, y int32) image.Point {
		sx, sy := touch.X.Scale(x, W), touch.Y.Scale(y, H)
		if *swap {
			sx, sy = touch.Y.Scale(y, W), touch.X.Scale(x, H)
		}
		if *mirrorX {
			sx = W - 1 - sx
		}
		if *mirrorY {
			sy = H - 1 - sy
		}
		return image.Pt(sx, sy)
	}
	dev, err := input.Open(touch.Path, true)
	if err != nil {
		log.Fatalf("open touch: %v", err)
	}
	defer dev.Close()
	events := make(chan input.Event, 256)
	go func() { log.Printf("touch reader stopped: %v", dev.Events(events)) }()

	// Config holds the token: keep it private to root.
	os.MkdirAll(*configDir, 0o700)
	os.Chmod(*configDir, 0o700)
	os.MkdirAll(*cacheDir, 0o755)

	views := make(chan core.View, 64)
	quit := make(chan struct{})
	app := core.NewApp(core.Paths{ConfigDir: *configDir, CacheDir: *cacheDir}, func(v core.View) {
		select {
		case views <- v:
		case <-quit: // shutting down: nobody draws any more
		}
	}, rand.New(rand.NewSource(time.Now().UnixNano())))
	stop := make(chan struct{})
	loopDone := make(chan struct{})
	go func() {
		app.Loop(stop)
		app.Close()
		close(loopDone)
	}()
	post := func(msgs []ui.Msg) {
		for _, m := range msgs {
			app.Post(func() { app.Handle(m.Type, []byte(m.Payload)) })
		}
	}
	post([]ui.Msg{ui.Hello})

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM) // launch.sh sends TERM when the Kindle goes to sleep

	model := ui.NewModel(fonts, W, H)
	tracker := input.NewTracker(toScreen, 20)
	refresher := ui.Refresher{FlashEvery: *flashEvery}
	var prev *image.Gray
	page := ""
	handle := func(v *core.View, e *input.Event) {
		if v != nil {
			post(model.SetView(*v))
		}
		if e != nil {
			if tap, ok := tracker.Feed(*e); ok {
				post(model.Tap(tap.Pos))
			}
		}
	}
	for !model.Exit() {
		select {
		case v := <-views:
			handle(&v, nil)
		case e := <-events:
			handle(nil, &e)
		case s := <-sigs:
			log.Printf("signal %v: exit", s)
			goto out
		}
		// Take everything already waiting before drawing once.
	drain:
		for {
			select {
			case v := <-views:
				handle(&v, nil)
			case e := <-events:
				handle(nil, &e)
			default:
				break drain
			}
		}
		t0 := time.Now()
		img := model.Render()
		r := ui.Diff(prev, img)
		if r.Empty() {
			continue
		}
		t1 := time.Now()
		next := model.Page()
		flash := prev == nil || refresher.Flash(page, next)
		page = next
		if flash {
			r = img.Bounds()
		}
		d.Blit(img, r)
		marker, err := d.Update(r, uint32(*waveform), flash)
		if err == nil {
			err = d.Wait(marker)
		}
		if err != nil {
			log.Printf("refresh %v: %v", r, err)
		}
		log.Printf("frame %s %v flash=%v render=%v refresh=%v", next, r, flash,
			t1.Sub(t0).Round(time.Millisecond), time.Since(t1).Round(time.Millisecond))
		prev = img
	}
out:
	log.Printf("exiting")
	close(quit)
	close(stop)
	select {
	case <-loopDone:
	case <-time.After(5 * time.Second):
		log.Printf("core did not stop in time")
	}
}
