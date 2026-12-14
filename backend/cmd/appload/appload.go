package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
)

// AppLoad frontend/backend protocol: SOCK_SEQPACKET, each message is an
// 8-byte header (type u32, length u32, native endian; the rM2 is little
// endian) followed by the UTF-8 payload, usually in a second packet.

const msgSystemTerminate = 0xFFFFFFFF

type Message struct {
	Type    uint32
	Payload []byte
}

type Conn struct {
	rw  io.ReadWriter
	buf []byte
	wmu sync.Mutex
}

func DialAppLoad(path string) (*Conn, error) {
	c, err := net.Dial("unixpacket", path)
	if err != nil {
		return nil, err
	}
	return NewConn(c), nil
}

func NewConn(rw io.ReadWriter) *Conn {
	return &Conn{rw: rw, buf: make([]byte, 1<<20)}
}

func (c *Conn) Read() (Message, error) {
	n, err := c.rw.Read(c.buf)
	if err != nil {
		return Message{}, err
	}
	if n < 8 {
		return Message{}, fmt.Errorf("short header (%d bytes)", n)
	}
	typ := binary.LittleEndian.Uint32(c.buf[0:4])
	length := int(binary.LittleEndian.Uint32(c.buf[4:8]))
	if length == 0 {
		return Message{Type: typ}, nil
	}
	if n >= 8+length {
		// Header and payload arrived in one packet.
		return Message{typ, append([]byte(nil), c.buf[8:8+length]...)}, nil
	}
	if length > len(c.buf) {
		return Message{}, fmt.Errorf("message too large (%d bytes)", length)
	}
	n, err = c.rw.Read(c.buf)
	if err != nil {
		return Message{}, err
	}
	if n != length {
		return Message{}, fmt.Errorf("payload is %d bytes, header said %d", n, length)
	}
	return Message{typ, append([]byte(nil), c.buf[:n]...)}, nil
}

func (c *Conn) Write(typ uint32, payload []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	var hdr [8]byte
	binary.LittleEndian.PutUint32(hdr[0:4], typ)
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(len(payload)))
	if _, err := c.rw.Write(hdr[:]); err != nil {
		return err
	}
	if len(payload) > 0 {
		_, err := c.rw.Write(payload)
		return err
	}
	return nil
}
