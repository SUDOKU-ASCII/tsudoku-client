//go:build unix && !android

package launch

import (
	"bytes"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
)

var sudo = "sudo"

// StartRoot runs a core as root through sudo, typing password at its
// prompt, then clearing it. A wrong one returns ErrPassword.
func (la *Launcher) StartRoot(st *ctl.Start, password []byte) (*ctl.Conn, error) {
	pw := &secret{b: password}
	defer pw.wipe()
	return la.run(st, func(args []string) (func() error, error) {
		// A prompt of our own, which no other output could be taken for.
		prompt := []byte("[tsudoku " + ctl.Token()[:12] + "]")
		c := exec.Command(sudo, append([]string{"-S", "-k", "-p", string(prompt), "--", la.exe}, args...)...)
		c.Env = append(os.Environ(), "LC_ALL=C")
		stdin, err := c.StdinPipe()
		if err != nil {
			return nil, err
		}
		stderr, err := c.StderrPipe()
		if err != nil {
			return nil, err
		}
		if err := c.Start(); err != nil {
			return nil, err
		}
		var out limited
		var wrong atomic.Bool
		read := make(chan struct{})
		go func() { // the password at the first prompt; a second means it was wrong
			defer close(read)
			var b []byte
			prompts := 0
			p := make([]byte, 1024)
			for {
				n, err := stderr.Read(p)
				b = append(b, p[:n]...)
				for {
					i := bytes.Index(b, prompt)
					if i < 0 {
						break
					}
					out.Write(b[:i])
					b = b[i+len(prompt):]
					if prompts++; prompts == 1 {
						pw.writeTo(stdin)
					} else {
						wrong.Store(true)
					}
					stdin.Close() // sudo asking again reads nothing, and gives up
				}
				if len(b) > len(prompt) { // keep what may begin a prompt
					out.Write(b[:len(b)-len(prompt)])
					b = b[len(b)-len(prompt):]
				}
				if err != nil {
					out.Write(b)
					return
				}
			}
		}()
		return func() error {
			<-read
			c.Wait()
			pw.wipe()
			if wrong.Load() {
				return ErrPassword
			}
			return out.err()
		}, nil
	})
}

// secret is a password, written once and cleared.
type secret struct {
	mu sync.Mutex
	b  []byte
}

func (s *secret) writeTo(w interface{ Write([]byte) (int, error) }) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.b == nil {
		return
	}
	w.Write(s.b) // not appended to: a copy would not be cleared
	w.Write([]byte{'\n'})
	clear(s.b)
	s.b = nil
}

func (s *secret) wipe() {
	s.mu.Lock()
	clear(s.b)
	s.b = nil
	s.mu.Unlock()
}

// Elevated reports whether we run as root already, needing no sudo.
func Elevated() bool { return os.Geteuid() == 0 }

// AsksPassword reports whether StartRoot takes a password the user types.
const AsksPassword = true
