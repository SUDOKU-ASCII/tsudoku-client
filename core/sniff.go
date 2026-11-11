package core

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

// sniffed are the ports of TLS and HTTP, whose clients speak first.
var sniffed = map[uint16]bool{80: true, 443: true, 8080: true, 8443: true}

// sniffWait is how long a flow by address waits for the application's
// first bytes, which name the host in TLS and HTTP: a protocol in which
// the server speaks first waits this long once.
const sniffWait = 300 * time.Millisecond

// sniff reads the first bytes of conn for the host they name: a TLS
// ClientHello's server name, or an HTTP request's Host. It returns conn
// with those bytes put back, and the host or "".
func sniff(conn net.Conn) (net.Conn, string) {
	conn.SetReadDeadline(time.Now().Add(sniffWait))
	defer conn.SetReadDeadline(time.Time{})
	var head [5]byte
	n, _ := io.ReadAtLeast(conn, head[:], len(head))
	b := head[:n]
	host := ""
	switch {
	case n < len(head):
	case head[0] == 22 && head[1] == 3: // a TLS handshake record
		rec := make([]byte, 5+(int(head[3])<<8|int(head[4])))
		copy(rec, head[:])
		m, _ := io.ReadFull(conn, rec[5:])
		b = rec[:5+m]
		host = serverName(b)
	case isMethod(head[:]):
		buf := make([]byte, 4<<10)
		copy(buf, head[:])
		for !bytes.Contains(buf[:n], []byte("\r\n\r\n")) && n < len(buf) {
			m, err := conn.Read(buf[n:])
			n += m
			if err != nil {
				break
			}
		}
		b = buf[:n]
		if r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b))); err == nil {
			host = r.Host
			if h, _, err := net.SplitHostPort(host); err == nil {
				host = h
			}
		}
	}
	return &replay{Conn: conn, head: b}, host
}

// serverName is the server name of the ClientHello in rec, or "": crypto/tls
// parses it, and the handshake goes no further.
func serverName(rec []byte) string {
	var name string
	stop := errors.New("")
	tls.Server(&replay{Conn: discard{}, head: rec}, &tls.Config{
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			name = h.ServerName
			return nil, stop
		},
	}).Handshake()
	return name
}

func isMethod(b []byte) bool {
	for _, m := range []string{"GET ", "POST", "HEAD", "PUT ", "DELE", "OPTI", "PATC", "CONN"} {
		if string(b[:4]) == m {
			return true
		}
	}
	return false
}

// replay is a connection whose first bytes, read already, are read again.
type replay struct {
	net.Conn
	head []byte
}

func (r *replay) Read(p []byte) (int, error) {
	if len(r.head) > 0 {
		n := copy(p, r.head)
		r.head = r.head[n:]
		return n, nil
	}
	return r.Conn.Read(p)
}

// discard is a connection that reads nothing and writes nowhere, for
// serverName's handshake.
type discard struct{ net.Conn }

func (discard) Read([]byte) (int, error)         { return 0, io.EOF }
func (discard) Write(p []byte) (int, error)      { return len(p), nil }
func (discard) Close() error                     { return nil }
func (discard) SetDeadline(time.Time) error      { return nil }
func (discard) SetReadDeadline(time.Time) error  { return nil }
func (discard) SetWriteDeadline(time.Time) error { return nil }
func (discard) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (discard) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
