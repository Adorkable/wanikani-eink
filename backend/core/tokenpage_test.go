package core

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// openTokenPage opens the paste page on a free loopback port and returns its
// base URL and code.
func openTokenPage(h *harness) (string, string) {
	h.t.Helper()
	h.app.tokenPageAddr = "127.0.0.1:0" // written before the message that reads it
	h.send(msgTokenPageOpen, "{}")
	v := h.waitUntil("token page", func(v View) bool { return v.TokenPage != nil })
	if len(v.TokenPage.Code) != 4 {
		h.t.Fatalf("code %q, want 4 digits", v.TokenPage.Code)
	}
	return fmt.Sprintf("http://127.0.0.1:%d/", v.TokenPage.Port), v.TokenPage.Code
}

func postToken(t *testing.T, base, code, token string) string {
	t.Helper()
	resp, err := http.PostForm(base, url.Values{"code": {code}, "token": {token}})
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return string(body)
}

func wrongCode(code string) string {
	if code == "0000" {
		return "1111"
	}
	return "0000"
}

func waitClosed(t *testing.T, base string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base)
		if err != nil {
			return
		}
		resp.Body.Close()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("paste page still answering")
}

func TestTokenPagePasteSavesToken(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	base, code := openTokenPage(h)

	resp, err := http.Get(base)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(page), "<form") {
		t.Fatalf("no form on the page: %s", page)
	}

	if body := postToken(t, base, wrongCode(code), "new-token"); !strings.Contains(body, "Wrong code") {
		t.Fatalf("wrong code accepted: %s", body)
	}
	if body := postToken(t, base, code, "  new-token\n"); !strings.Contains(body, "Saved") {
		t.Fatalf("paste not saved: %s", body)
	}
	v := h.waitUntil("saved on tablet", func(v View) bool { return v.TokenStatus == "saved" })
	if v.TokenPage != nil {
		t.Fatal("page still offered after saving")
	}
	data, _ := os.ReadFile(filepath.Join(h.dir, "config", "token"))
	if strings.TrimSpace(string(data)) != "new-token" {
		t.Fatalf("token file = %q", data)
	}
	waitClosed(t, base)
}

func TestTokenPageRejectedTokenKeepsPageOpen(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	base, code := openTokenPage(h)
	if body := postToken(t, base, code, "bad-token"); !strings.Contains(body, "rejected") {
		t.Fatalf("bad token not reported: %s", body)
	}
	v := h.waitUntil("rejected on tablet", func(v View) bool { return v.TokenStatus == "rejected" })
	if v.TokenPage == nil || !v.TokenPage.Used {
		t.Fatal("page should stay open and be marked used after a rejected token")
	}
}

func TestTokenPageLocksAfterWrongCodes(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	base, code := openTokenPage(h)
	var body string
	for i := 0; i < tokenPageMaxTries; i++ {
		body = postToken(t, base, wrongCode(code), "new-token")
	}
	if !strings.Contains(body, "Too many wrong codes") {
		t.Fatalf("last answer: %s", body)
	}
	h.waitUntil("page gone", func(v View) bool { return v.TokenPage == nil })
	waitClosed(t, base)
}

func TestTokenPageClosesWithScreen(t *testing.T) {
	h := newHarness(t, newFakeWK(t), "good-token")
	base, _ := openTokenPage(h)
	h.send(msgTokenPageClose, "{}")
	h.waitUntil("page gone", func(v View) bool { return v.TokenPage == nil })
	waitClosed(t, base)
}
