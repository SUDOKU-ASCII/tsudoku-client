package core

import (
	"net/netip"
	"strings"
	"sync"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
)

// fakeIPs gives each name looked up an address of its own in 198.18.0.0/16,
// so that a connection to that address tells which name it is for, and is
// routed by name. Addresses are given round, the oldest name losing its
// address to the newest once all 65536 are given: memory stays bounded,
// and a name keeps its address for as long as it is likely to be held.
type fakeIPs struct {
	mu    sync.Mutex
	names []string       // by address, from the first
	addrs map[string]int // the reverse
	next  int
}

var fakeNet = netip.MustParsePrefix("198.18.0.0/16")

const fakeSize = 1 << 16

func newFakeIPs(from *ctl.Handover) *fakeIPs {
	f := &fakeIPs{names: make([]string, fakeSize), addrs: make(map[string]int)}
	if from != nil && len(from.Names) <= fakeSize {
		copy(f.names, from.Names)
		for i, n := range f.names {
			if n != "" {
				f.addrs[n] = i
			}
		}
		f.next = from.Next % fakeSize
	}
	return f
}

// addr returns the address of name, given it if it has none. Address 0,
// the network's, is never given.
func (f *fakeIPs) addr(name string) netip.Addr {
	f.mu.Lock()
	i, ok := f.addrs[name]
	if !ok {
		if f.next == 0 {
			f.next = 1
		}
		i = f.next
		f.next = (f.next + 1) % fakeSize
		if old := f.names[i]; old != "" {
			delete(f.addrs, old)
		}
		name = strings.Clone(name) // not to pin a packet's buffer
		f.names[i], f.addrs[name] = name, i
	}
	f.mu.Unlock()
	b := fakeNet.Addr().As4()
	b[2], b[3] = byte(i>>8), byte(i)
	return netip.AddrFrom4(b)
}

// name returns the name ip was given for, and whether ip is fake at all.
// A fake address that names nothing, as after a restart, returns "".
func (f *fakeIPs) name(ip netip.Addr) (string, bool) {
	ip = ip.Unmap()
	if !fakeNet.Contains(ip) {
		return "", false
	}
	b := ip.As4()
	f.mu.Lock()
	n := f.names[int(b[2])<<8|int(b[3])]
	f.mu.Unlock()
	return n, true
}

// export returns the pool, for a successor: up to the last name, the rest
// being unused until the addresses come round.
func (f *fakeIPs) export() *ctl.Handover {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := len(f.names)
	for n > 0 && f.names[n-1] == "" {
		n--
	}
	return &ctl.Handover{Names: append([]string(nil), f.names[:n]...), Next: f.next}
}
