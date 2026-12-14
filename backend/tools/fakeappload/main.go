// Command fakeappload plays the AppLoad side of the socket: it starts the
// backend, sends "hello", prints the views it gets back, then terminates it.
// Linux only (SOCK_SEQPACKET). Usage: fakeappload <path to entry>
package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func send(c net.Conn, typ uint32, payload string) {
	var h [8]byte
	binary.LittleEndian.PutUint32(h[0:], typ)
	binary.LittleEndian.PutUint32(h[4:], uint32(len(payload)))
	c.Write(h[:])
	if payload != "" {
		c.Write([]byte(payload))
	}
}

func main() {
	sock := filepath.Join(os.TempDir(), "appload-test.sock")
	os.Remove(sock)
	l, err := net.Listen("unixpacket", sock)
	if err != nil {
		panic(err)
	}
	cmd := exec.Command(os.Args[1], sock)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		panic(err)
	}
	c, err := l.Accept()
	if err != nil {
		panic(err)
	}
	send(c, 1, "{}")
	buf := make([]byte, 1<<20)
	c.SetReadDeadline(time.Now().Add(40 * time.Second))
	for i := 0; i < 2; i++ { // loading, then the result
		n, err := c.Read(buf)
		if err != nil {
			fmt.Println("read:", err)
			break
		}
		typ := binary.LittleEndian.Uint32(buf[0:])
		length := binary.LittleEndian.Uint32(buf[4:])
		n, _ = c.Read(buf)
		fmt.Printf("view type=%d len=%d: %s\n", typ, length, buf[:n])
		if !strings.Contains(string(buf[:n]), `"loading"`) {
			break
		}
	}
	send(c, 0xFFFFFFFF, "")
	done := make(chan error)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		fmt.Println("backend exited:", err)
	case <-time.After(5 * time.Second):
		fmt.Println("backend did not exit")
		cmd.Process.Kill()
		os.Exit(1)
	}
}
