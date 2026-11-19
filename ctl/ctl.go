// Package ctl is how the desktop client runs its core, the process that
// carries the traffic: a loopback connection of JSON lines that the core
// dials back to, proving itself with a one-time token. The token is passed
// in a file only the user can read, which the core removes, never as an
// argument: arguments are visible to all, and whoever proved the token
// would be sent the node's private key.
//
// The client sends a Start and later, perhaps, a Respawn; the core sends
// Events. The core ends when the connection does, so it never outlives
// the client.
package ctl

import (
	"bufio"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
)

// Start is what to run.
type Start struct {
	Config   profile.Config `json:"config"`          // the node, settings applied
	Title    string         `json:"title,omitempty"` // the node's display name
	TUN      bool           `json:"tun"`
	Stack    string         `json:"stack,omitempty"`    // the TUN's: go ("") or system
	AppMode  string         `json:"appMode,omitempty"`  // Android TUN: "" (all), "bypass" or "only"
	Apps     []string       `json:"apps,omitempty"`     // Android package names bypassed or proxied
	Handover *Handover      `json:"handover,omitempty"` // a predecessor's
	Tests    []Test         `json:"tests,omitempty"`    // only these to run, then end
	// System is the file the client keeps what it changed of the system's
	// settings in, until it put them back: a core whose client went
	// first, killed, puts them back from it before its TUN goes.
	System string `json:"system,omitempty"`
}

// Command is a later instruction. Respawn asks the core to end and start
// its successor, which dials back with that token: a core run as root
// passes root on, so changing nodes asks for no password again.
type Command struct {
	Respawn string `json:"respawn,omitempty"`
	Mode    string `json:"mode,omitempty"`    // pac, global or direct
	Log     string `json:"log,omitempty"`     // the level sent: error, warn, info or debug
	Quiet   *bool  `json:"quiet,omitempty"`   // hold 1 Hz traffic and logs while no window watches
	Conns   bool   `json:"conns,omitempty"`   // ask for the connections
	Close   string `json:"close,omitempty"`   // close the connection of that ID, or "*" all
	Delay   string `json:"delay,omitempty"`   // test the node with this URL
	Test    *Test  `json:"test,omitempty"`    // test another node, past the TUN
	Lists   bool   `json:"lists,omitempty"`   // ask for the rule lists
	Refresh string `json:"refresh,omitempty"` // download the list of that name again
	Rebind  bool   `json:"rebind,omitempty"`  // drop stale upstream sessions after roam or Doze
}

// Event is what the core reports. Traffic comes every second while watched.
type Event struct {
	Ready    *Ready       `json:"ready,omitempty"`
	Log      *Log         `json:"log,omitempty"`
	Logs     []Log        `json:"logs,omitempty"` // held while quiet, sent together on waking
	Traffic  *Traffic     `json:"traffic,omitempty"`
	Conns    []Connection `json:"conns,omitzero"` // never nil when sent
	Delay    *Delay       `json:"delay,omitempty"`
	Lists    []List       `json:"lists,omitzero"`     // never nil when sent
	Handover *Handover    `json:"handover,omitempty"` // for the successor
	Mode     string       `json:"mode,omitempty"`     // the mode, as the external API set it
	Level    string       `json:"level,omitempty"`    // the log level, likewise: error, warning, info or debug
	Fatal    string       `json:"fatal,omitempty"`    // why the core is ending
}

// Traffic is bytes a second, and in all.
type Traffic struct {
	Up        uint64 `json:"up"`
	Down      uint64 `json:"down"`
	UpTotal   uint64 `json:"upTotal"`
	DownTotal uint64 `json:"downTotal"`
	// Seconds are the bytes of each second held back while quiet, up and
	// down, the oldest first: Up and Down are then their sum.
	Seconds [][2]uint64 `json:"seconds,omitempty"`
}

// Connection is an open connection.
type Connection struct {
	ID      string    `json:"id"`
	Network string    `json:"network"` // tcp or udp
	Inbound string    `json:"inbound"` // TUN, Socks5, HTTP or HTTPS
	Source  string    `json:"source,omitempty"`
	Host    string    `json:"host,omitempty"`
	IP      string    `json:"ip,omitempty"`
	Port    uint16    `json:"port"`
	Route   string    `json:"route"` // proxy or direct
	Rule    string    `json:"rule,omitempty"`
	Start   time.Time `json:"start"`
	Up      uint64    `json:"up"`
	Down    uint64    `json:"down"`
}

// Test is a node to test with a HEAD of URL, as Delay tests the one in
// use: a new client, which ends with the test.
type Test struct {
	ID     string         `json:"id"`
	URL    string         `json:"url"`
	Config profile.Config `json:"config"`
}

// Delay is a test's result: the time to a response through the node, of
// the Test of ID, or "" the one in use.
type Delay struct {
	ID    string `json:"id,omitempty"`
	MS    int    `json:"ms"`
	Error string `json:"error,omitempty"`
}

// List is a rule list, or the rules given inline for a route.
type List struct {
	Name    string    `json:"name"`
	URL     string    `json:"url,omitempty"`
	Route   string    `json:"route"` // reject, proxy or direct
	Size    int       `json:"size"`
	Updated time.Time `json:"updated,omitzero"`
	Heeded  bool      `json:"heeded"`
}

// Handover is what a core passes to its successor, through the client and
// never to disk: the names given fake addresses, by address from the
// first, up to the last given, so that the addresses applications still hold stay valid; and
// the local network's DNS servers, which the system no longer shows once
// it is told to ask the TUN.
type Handover struct {
	Names []string `json:"names"`
	Next  int      `json:"next"`
	LAN   []string `json:"lan,omitempty"`
}

type Ready struct {
	API string `json:"api,omitempty"` // the external API's host:port, if served
	TUN string `json:"tun,omitempty"` // the interface, if a TUN runs
	DNS string `json:"dns,omitempty"` // the address the TUN answers DNS on
}

type Log struct {
	Time    time.Time `json:"time"`
	Level   string    `json:"level"` // error, warning, info or debug
	Message string    `json:"message"`
}

// Conn is either end. Send may be called concurrently.
type Conn struct {
	c   net.Conn
	dec *json.Decoder
	mu  sync.Mutex
	enc *json.Encoder
}

func newConn(c net.Conn, r *bufio.Reader) *Conn {
	return &Conn{c: c, dec: json.NewDecoder(r), enc: json.NewEncoder(c)}
}

func (c *Conn) Send(v any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.enc.Encode(v)
}

// Recv reads the next message into v.
func (c *Conn) Recv(v any) error { return c.dec.Decode(v) }

func (c *Conn) Close() error { return c.c.Close() }

// Dial connects the core to the client.
func Dial(addr, token string) (*Conn, error) {
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	if _, err := c.Write([]byte(token + "\n")); err != nil {
		c.Close()
		return nil, err
	}
	return newConn(c, bufio.NewReaderSize(c, 64<<10)), nil
}

// Listener waits for cores, any number at once, each by its token.
type Listener struct {
	ln      net.Listener
	mu      sync.Mutex
	waiting map[string]chan *Conn
	early   map[string]*Conn // came before their Accept, kept a while
}

func Listen() (*Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	l := &Listener{ln: ln, waiting: map[string]chan *Conn{}, early: map[string]*Conn{}}
	go l.serve()
	return l, nil
}

// serve gives each connection to the Accept waiting for its token, and
// closes the rest.
func (l *Listener) serve() {
	for {
		c, err := l.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		go func() {
			c.SetReadDeadline(time.Now().Add(5 * time.Second))
			r := bufio.NewReaderSize(c, 64<<10)
			line, err := r.ReadSlice('\n')
			if err == nil {
				c.SetReadDeadline(time.Time{})
				if l.give(string(line[:len(line)-1]), newConn(c, r)) {
					return
				}
			}
			c.Close()
		}()
	}
}

// give hands c to the Accept waiting for token, or, a well-formed token
// with none waiting yet, keeps it for one to come within 5 seconds.
func (l *Listener) give(token string, c *Conn) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for t, w := range l.waiting {
		if subtle.ConstantTimeCompare([]byte(token), []byte(t)) == 1 {
			delete(l.waiting, t)
			w <- c
			return true
		}
	}
	if len(token) != 48 || len(l.early) >= 8 {
		return false
	}
	if old := l.early[token]; old != nil {
		old.Close()
	}
	l.early[token] = c
	time.AfterFunc(5*time.Second, func() {
		l.mu.Lock()
		if l.early[token] == c {
			delete(l.early, token)
			c.Close()
		}
		l.mu.Unlock()
	})
	return true
}

func (l *Listener) Addr() string { return l.ln.Addr().String() }
func (l *Listener) Close() error { return l.ln.Close() }

// LastWords is the file, beside the token's, that a core's standard error
// goes to once it reached the client: a crash's panic and stack, or the
// error it ended with. The client reads it when a core ends unasked.
const LastWords = "core.log"

// Token returns a new one-time token.
func Token() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

var ErrTimeout = errors.New("ctl: the core did not start")

// Accept returns the core proving token, unless none does before the
// deadline or abort is closed.
func (l *Listener) Accept(token string, deadline time.Time, abort <-chan struct{}) (*Conn, error) {
	w := make(chan *Conn, 1)
	l.mu.Lock()
	for t, c := range l.early {
		if subtle.ConstantTimeCompare([]byte(token), []byte(t)) == 1 {
			delete(l.early, t)
			l.mu.Unlock()
			return c, nil
		}
	}
	l.waiting[token] = w
	l.mu.Unlock()
	t := time.NewTimer(time.Until(deadline))
	defer t.Stop()
	select {
	case c := <-w:
		return c, nil
	case <-t.C:
	case <-abort:
	}
	l.mu.Lock()
	delete(l.waiting, token)
	l.mu.Unlock()
	select {
	case c := <-w: // came as we gave up
		c.Close()
	default:
	}
	return nil, ErrTimeout
}
