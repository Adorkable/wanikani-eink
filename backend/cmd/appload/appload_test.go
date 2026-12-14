package main

import (
	"io"
	"testing"
)

// packetRW feeds pre-split packets to Conn.Read and records writes.
type packetRW struct {
	in  [][]byte
	out [][]byte
}

func (p *packetRW) Read(b []byte) (int, error) {
	if len(p.in) == 0 {
		return 0, io.EOF
	}
	n := copy(b, p.in[0])
	p.in = p.in[1:]
	return n, nil
}

func (p *packetRW) Write(b []byte) (int, error) {
	p.out = append(p.out, append([]byte(nil), b...))
	return len(b), nil
}

func TestAppLoadFraming(t *testing.T) {
	hdr := func(typ, n uint32) []byte {
		return []byte{byte(typ), byte(typ >> 8), byte(typ >> 16), byte(typ >> 24), byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)}
	}
	rw := &packetRW{in: [][]byte{
		hdr(4, 5), []byte("hello"), // separate packets
		append(hdr(3, 2), "{}"...), // one packet
		hdr(1, 0),                  // empty payload
	}}
	c := NewConn(rw)
	for _, want := range []Message{{4, []byte("hello")}, {3, []byte("{}")}, {1, nil}} {
		m, err := c.Read()
		if err != nil || m.Type != want.Type || string(m.Payload) != string(want.Payload) {
			t.Fatalf("Read = %v %q, %v; want %v %q", m.Type, m.Payload, err, want.Type, want.Payload)
		}
	}
	c.Write(100, []byte("{}"))
	if len(rw.out) != 2 || string(rw.out[0]) != string(hdr(100, 2)) || string(rw.out[1]) != "{}" {
		t.Fatalf("write packets = %q", rw.out)
	}
}
