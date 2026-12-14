package core

import (
	"context"
	"crypto/rand"
	"fmt"
	"html"
	"log"
	"math/big"
	"net"
	"net/http"
	"strings"
	"time"
)

// The paste page: while the token screen is open, a small web page on the
// tablet lets you paste the API token from a computer instead of typing it.
// It only accepts a token together with the 4-digit code shown on the
// tablet, closes after a few wrong codes, after a save, when the token
// screen closes, or after tokenPageLifetime.

const (
	tokenPagePort     = 8735
	tokenPageMaxTries = 5
	tokenPageLifetime = 10 * time.Minute
)

// TokenPageView tells the token screen where the paste page is.
type TokenPageView struct {
	URLs []string `json:"urls"`
	Port int      `json:"port"`
	Code string   `json:"code"`
	Used bool     `json:"used"` // a token has arrived from the page
}

type tokenPage struct {
	srv    *http.Server
	port   int
	urls   []string
	code   string
	tries  int
	used   bool
	waiter chan string // the page request waiting for the token check
	timer  *time.Timer
}

func (tp *tokenPage) view() *TokenPageView {
	return &TokenPageView{URLs: tp.urls, Port: tp.port, Code: tp.code, Used: tp.used}
}

// openTokenPage starts the paste page (on the app goroutine).
func (a *App) openTokenPage() {
	if a.tp != nil {
		a.render()
		return
	}
	addr := a.tokenPageAddr
	if addr == "" {
		addr = fmt.Sprintf(":%d", tokenPagePort)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("token page: %v", err)
		a.render() // no page; typing still works
		return
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(10000))
	tp := &tokenPage{port: ln.Addr().(*net.TCPAddr).Port, code: fmt.Sprintf("%04d", n.Int64())}
	tp.urls = localURLs(tp.port)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { a.serveTokenPage(tp, w, r) })
	tp.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	tp.timer = time.AfterFunc(tokenPageLifetime, func() {
		a.Post(func() {
			if a.tp == tp {
				a.closeTokenPage()
				a.render()
			}
		})
	})
	a.tp = tp
	go tp.srv.Serve(ln)
	a.render()
}

// closeTokenPage stops the page. A request still waiting is told why, and
// gets its answer before the server shuts down.
func (a *App) closeTokenPage() {
	tp := a.tp
	if tp == nil {
		return
	}
	a.tp = nil
	tp.timer.Stop()
	if tp.waiter != nil {
		tp.waiter <- "closed"
		tp.waiter = nil
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		tp.srv.Shutdown(ctx)
	}()
}

// tokenPageSubmit handles a pasted token (on the app goroutine).
func (a *App) tokenPageSubmit(tp *tokenPage, code, token string, result chan string) {
	if a.tp != tp {
		result <- "closed"
		return
	}
	if code != tp.code {
		tp.tries++
		if tp.tries >= tokenPageMaxTries {
			result <- "locked"
			a.closeTokenPage()
			a.toast = "Too many wrong codes: the paste page was closed. Open the token screen again for a new code."
			a.render()
			return
		}
		result <- "code"
		return
	}
	if tp.waiter != nil || a.tokenStatus == "checking" {
		result <- "busy"
		return
	}
	tp.used = true
	tp.waiter = result
	a.setToken(token)
}

// tokenResult reports the outcome of a token check to a waiting page.
func (a *App) tokenResult(status string) {
	if a.tp == nil {
		return
	}
	if a.tp.waiter != nil {
		a.tp.waiter <- status
		a.tp.waiter = nil
	}
	if status == "saved" {
		a.closeTokenPage()
	}
}

var tokenPageMessages = map[string]string{
	"saved":    "Saved. The tablet is using the new token; you can close this page.",
	"rejected": "WaniKani rejected this token. Check that you copied all of it and try again.",
	"network":  "The tablet couldn't reach WaniKani. Is its wifi on? Then try again.",
	"code":     "Wrong code. Use the 4-digit code shown on the tablet's token screen.",
	"locked":   "Too many wrong codes, so this page is now closed. Open the token screen on the tablet again for a new code.",
	"closed":   "The token screen on the tablet was closed. Open it again for a new address and code.",
	"busy":     "The tablet is still checking a token. Wait a moment and look at its screen.",
	"timeout":  "No answer from the tablet yet. Look at its screen.",
}

func (a *App) serveTokenPage(tp *tokenPage, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeTokenPage(w, "", true)
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		code := strings.TrimSpace(r.PostForm.Get("code"))
		token := strings.TrimSpace(r.PostForm.Get("token"))
		result := make(chan string, 1)
		a.Post(func() { a.tokenPageSubmit(tp, code, token, result) })
		var status string
		select {
		case status = <-result:
		case <-time.After(40 * time.Second):
			status = "timeout"
		case <-r.Context().Done():
			return
		}
		writeTokenPage(w, tokenPageMessages[status], status != "saved" && status != "locked" && status != "closed")
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeTokenPage(w http.ResponseWriter, message string, form bool) {
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>WaniKani token for reMarkable</title>
<style>
body{font-family:system-ui,sans-serif;max-width:34rem;margin:3rem auto;padding:0 1rem;color:#111}
label{display:block;margin:1.2rem 0 .3rem}
input{font:inherit;width:100%;box-sizing:border-box;padding:.5rem;border:2px solid #111;border-radius:6px}
button{font:inherit;margin-top:1.2rem;padding:.5rem 1.4rem;background:#111;color:#fff;border:0;border-radius:6px}
p.msg{padding:.7rem;border:2px solid #111;border-radius:6px}
</style></head><body>
<h1>WaniKani token</h1>`)
	if message != "" {
		b.WriteString(`<p class="msg">` + html.EscapeString(message) + `</p>`)
	}
	if form {
		b.WriteString(`<p>Paste your API token from wanikani.com → Settings → API Tokens. It needs the
permissions reviews:create, study_materials:create and study_materials:update.</p>
<form method="post" action="/" autocomplete="off">
<label for="token">API token</label>
<input id="token" name="token" required spellcheck="false" autocapitalize="off" autofocus>
<label for="code">Code shown on the tablet</label>
<input id="code" name="code" required inputmode="numeric" pattern="[0-9]{4}" maxlength="4">
<button type="submit">Save</button>
</form>`)
	}
	b.WriteString(`</body></html>`)
	w.Write([]byte(b.String()))
}

// localURLs lists the page's address on each network the tablet is on:
// 10.11.99.1 over the USB cable first, then wifi.
func localURLs(port int) []string {
	var usb, other []string
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, ad := range addrs {
			ipn, ok := ad.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil {
				continue
			}
			u := fmt.Sprintf("http://%s:%d", ipn.IP, port)
			if strings.HasPrefix(ipn.IP.String(), "10.11.99.") {
				usb = append(usb, u)
			} else {
				other = append(other, u)
			}
		}
	}
	return append(usb, other...)
}
