package ctl

import (
	"testing"
	"time"
)

// Cores dialing back at once each reach the Accept waiting for their
// token; a wrong token reaches none.
func TestAcceptAtOnce(t *testing.T) {
	l, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	tokens := []string{Token(), Token()}
	got := make(chan string, len(tokens))
	for _, tok := range tokens {
		go func() {
			c, err := l.Accept(tok, time.Now().Add(5*time.Second), nil)
			if err != nil {
				got <- err.Error()
				return
			}
			var s string
			c.Recv(&s)
			got <- s
		}()
	}
	time.Sleep(50 * time.Millisecond)
	if _, err := Dial(l.Addr(), "wrong"); err != nil {
		t.Fatal(err)
	}
	for i := len(tokens) - 1; i >= 0; i-- {
		c, err := Dial(l.Addr(), tokens[i])
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.Send(tokens[i])
	}
	seen := map[string]bool{}
	for range tokens {
		seen[<-got] = true
	}
	for _, tok := range tokens {
		if !seen[tok] {
			t.Fatalf("%s did not reach its Accept: %v", tok[:8], seen)
		}
	}
	if _, err := l.Accept(Token(), time.Now().Add(50*time.Millisecond), nil); err != ErrTimeout {
		t.Fatalf("no core: %v", err)
	}
}

// A core dialing back before its Accept waits is kept for it.
func TestAcceptLate(t *testing.T) {
	l, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	tok := Token()
	c, err := Dial(l.Addr(), tok)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.Send("hi")
	time.Sleep(100 * time.Millisecond)
	a, err := l.Accept(tok, time.Now().Add(5*time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	var s string
	if err := a.Recv(&s); err != nil || s != "hi" {
		t.Fatalf("%q, %v", s, err)
	}
}
