// Package launch starts the core: as the user, or with root through sudo
// on a password the user types into the app, or through UAC on Windows.
// The password is written to sudo once and then cleared; it is kept
// nowhere.
package launch

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
)

// Launcher starts cores that dial back to it.
type Launcher struct {
	l   *ctl.Listener
	exe string // the core's binary
	dir string // where tokens are passed, the user's alone
}

// New returns a launcher of the core exe, passing tokens in dir.
func New(exe, dir string) (*Launcher, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	l, err := ctl.Listen()
	if err != nil {
		return nil, err
	}
	return &Launcher{l: l, exe: exe, dir: dir}, nil
}

func (la *Launcher) Close() error { return la.l.Close() }

// Core returns the path of the core's binary beside the app's, or in the
// macOS bundle's Resources: where the app's resources are. A link to the
// app, as /usr/bin's to /opt, is followed.
func Core() string {
	self, _ := os.Executable()
	if real, err := filepath.EvalSymlinks(self); err == nil {
		self = real
	}
	dir := filepath.Dir(self)
	name := "tsudoku-core"
	if filepath.Ext(self) == ".exe" {
		name += ".exe"
	}
	for _, p := range []string{filepath.Join(dir, name), filepath.Join(dir, "..", "Resources", name)} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join(dir, name)
}

// LastWords takes what the last core wrote once it ran, as it ended: a
// crash's panic and stack, or the error it ended with; "" if nothing.
func (la *Launcher) LastWords() string {
	name := filepath.Join(la.dir, ctl.LastWords)
	f, err := os.Open(name)
	if err != nil {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(f, 32<<10))
	f.Close()
	os.Remove(name) // not to be taken for the next core's
	return strings.TrimSpace(string(b))
}

// ErrPassword is a password sudo did not take.
var ErrPassword = errors.New("incorrect password")

// ErrCanceled is a UAC prompt declined.
var ErrCanceled = errors.New("canceled")

const startTimeout = 20 * time.Second

// Start runs a core as the user and returns its connection, Start sent.
func (la *Launcher) Start(st *ctl.Start) (*ctl.Conn, error) {
	return la.run(st, func(args []string) (wait func() error, err error) {
		c := exec.Command(la.exe, args...)
		var out limited
		c.Stderr = &out
		if err := c.Start(); err != nil {
			return nil, err
		}
		return func() error { c.Wait(); return out.err() }, nil
	})
}

// Accept waits for the successor a core started on Respawn with token,
// and sends it st, if not nil: else it waits for one.
func (la *Launcher) Accept(token string, st *ctl.Start) (*ctl.Conn, error) {
	c, err := la.l.Accept(token, time.Now().Add(startTimeout), nil)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return c, nil
	}
	if err := c.Send(st); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// run starts a core with start and waits for it to dial back. start
// returns a wait for the process, and why it ended.
func (la *Launcher) run(st *ctl.Start, start func(args []string) (wait func() error, err error)) (*ctl.Conn, error) {
	token := ctl.Token()
	f, err := la.tokenFile(token)
	if err != nil {
		return nil, err
	}
	defer os.Remove(f) // if the core did not
	wait, err := start([]string{"-control", la.l.Addr(), "-token-file", f})
	if err != nil {
		return nil, err
	}
	ended := make(chan struct{})
	var why error
	go func() { why = wait(); close(ended) }()
	c, err := la.l.Accept(token, time.Now().Add(startTimeout), ended)
	if err != nil {
		select {
		case <-ended:
			return nil, why
		default:
			return nil, err
		}
	}
	if err := c.Send(st); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// tokenFile writes token to a new file that only the user may read.
func (la *Launcher) tokenFile(token string) (string, error) {
	f, err := os.CreateTemp(la.dir, ".ctl-*")
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(token)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// limited keeps the first lines a process writes, to tell why it ended.
type limited struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *limited) Write(p []byte) (int, error) {
	l.mu.Lock()
	if n := 4096 - l.b.Len(); n > 0 {
		l.b.Write(p[:min(n, len(p))])
	}
	l.mu.Unlock()
	return len(p), nil
}

func (l *limited) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.TrimSpace(l.b.String())
}

// err is what the process said, as the error it ended with.
func (l *limited) err() error {
	s := l.String()
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	if s == "" {
		s = "the core ended"
	}
	return errors.New(s)
}
