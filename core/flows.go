package core

import (
	"encoding/hex"
	"math/rand/v2"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku/route"
)

// flows keeps the connections the TUN carries, as tsudoku's Tracker keeps
// its proxy's, and counts their bytes.
type flows struct {
	mu       sync.Mutex
	m        map[*flow]struct{}
	up, down int64 // of the closed flows
}

type flow struct {
	ID      string
	Network string // tcp or udp
	Source  netip.AddrPort
	Host    string     // the target's name: looked up through us, or sniffed
	IP      netip.Addr // the target's address, if the application chose it or it routed it
	Port    uint16
	Action  route.Action
	Rule    string
	Start   time.Time

	up, down atomic.Int64
	close    func()
	fs       *flows
}

func newFlows() *flows { return &flows{m: make(map[*flow]struct{})} }

// add keeps f, which close ends, giving it an ID.
func (fs *flows) add(f *flow, close func()) *flow {
	f.ID, f.Start, f.close, f.fs = uuid(), time.Now(), close, fs
	fs.mu.Lock()
	fs.m[f] = struct{}{}
	fs.mu.Unlock()
	return f
}

// done forgets f, keeping its bytes in the totals.
func (f *flow) done() {
	fs := f.fs
	fs.mu.Lock()
	if _, ok := fs.m[f]; ok {
		delete(fs.m, f)
		fs.up += f.up.Load()
		fs.down += f.down.Load()
	}
	fs.mu.Unlock()
}

func (fs *flows) totals() (up, down uint64) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	u, d := fs.up, fs.down
	for f := range fs.m {
		u += f.up.Load()
		d += f.down.Load()
	}
	return uint64(u), uint64(d)
}

func (fs *flows) list() []*flow {
	fs.mu.Lock()
	l := make([]*flow, 0, len(fs.m))
	for f := range fs.m {
		l = append(l, f)
	}
	fs.mu.Unlock()
	slices.SortFunc(l, func(a, b *flow) int { return a.Start.Compare(b.Start) })
	return l
}

// closeID closes the flow of that ID, or all for "*", and reports whether
// there was one.
func (fs *flows) closeID(id string) bool {
	found := false
	for _, f := range fs.list() {
		if id == "*" || f.ID == id {
			f.close()
			found = true
		}
	}
	return found
}

// uuid returns a random version 4 UUID, the form mihomo's dashboards take.
func uuid() string {
	var b [16]byte
	for i := 0; i < 16; i += 8 {
		v := rand.Uint64()
		for j := range 8 {
			b[i+j] = byte(v >> (8 * j))
		}
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	h := hex.EncodeToString(b[:])
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}
