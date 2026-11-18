//go:build unix && !android

package launch

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
)

// As a core, the test binary dials back and waits for the end.
func TestMain(m *testing.M) {
	if os.Getenv("FAKE_CORE") == "" {
		os.Exit(m.Run())
	}
	control := flag.String("control", "", "")
	tokenFile := flag.String("token-file", "", "")
	flag.Parse()
	token, err := os.ReadFile(*tokenFile)
	os.Remove(*tokenFile)
	if err != nil {
		os.Exit(3)
	}
	c, err := ctl.Dial(*control, string(token))
	if err != nil {
		os.Exit(4)
	}
	var st ctl.Start
	c.Recv(&st)
	c.Send(ctl.Event{Ready: &ctl.Ready{TUN: "utun9"}})
	c.Recv(&st) // until the client goes
}

// fakeSudo takes "right" as the password, and asks again for any other.
const fakeSudo = `#!/bin/sh
while [ "$1" != "--" ]; do [ "$1" = "-p" ] && prompt=$2; shift; done; shift
for try in 1 2; do
	printf '%s' "$prompt" >&2
	read -r pw || { echo "sudo: no password was provided" >&2; exit 1; }
	[ "$pw" = right ] && exec "$@"
	echo "Sorry, try again." >&2
done
exit 1
`

func TestStartRoot(t *testing.T) {
	dir := t.TempDir()
	sudo = filepath.Join(dir, "sudo")
	os.WriteFile(sudo, []byte(fakeSudo), 0o755)
	self, _ := os.Executable()
	t.Setenv("FAKE_CORE", "1")
	la, err := New(self, filepath.Join(dir, "tokens"))
	if err != nil {
		t.Fatal(err)
	}
	defer la.Close()

	pw := []byte("wrong")
	if _, err := la.StartRoot(&ctl.Start{}, pw); !errors.Is(err, ErrPassword) {
		t.Fatalf("a wrong password: %v", err)
	}
	if string(pw) != "\x00\x00\x00\x00\x00" {
		t.Fatalf("the password was not cleared: %q", pw)
	}
	pw = []byte("right")
	c, err := la.StartRoot(&ctl.Start{}, pw)
	if err != nil {
		t.Fatal(err)
	}
	var e ctl.Event
	if err := c.Recv(&e); err != nil || e.Ready == nil || e.Ready.TUN != "utun9" {
		t.Fatalf("ready: %+v %v", e, err)
	}
	c.Close()
	if string(pw) != "\x00\x00\x00\x00\x00" {
		t.Fatalf("the password was not cleared: %q", pw)
	}
	if l, _ := os.ReadDir(filepath.Join(dir, "tokens")); len(l) != 0 {
		t.Fatalf("token files left: %v", l)
	}
}
