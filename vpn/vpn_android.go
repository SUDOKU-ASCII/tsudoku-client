//go:build android

package vpn

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
)

var plugin = mygo.Native("vpn")

type netState struct {
	dns  []netip.Addr
	has6 bool
	lan  string
}

var (
	state    atomic.Pointer[netState]
	wireOnce sync.Once

	cbMu   sync.Mutex
	netCBs []*func()
	revCBs []*func()
)

func initState() {
	wireOnce.Do(func() {
		state.Store(&netState{})
		plugin.On("network", func(data []byte) {
			applySnapshot(data)
			cbMu.Lock()
			list := slices.Clone(netCBs)
			cbMu.Unlock()
			for _, fn := range list {
				(*fn)()
			}
		})
		plugin.On("revoked", func([]byte) {
			cbMu.Lock()
			list := slices.Clone(revCBs)
			cbMu.Unlock()
			for _, fn := range list {
				(*fn)()
			}
		})
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var raw json.RawMessage
			if plugin.Call(ctx, "network", nil, &raw) == nil {
				applySnapshot(raw)
			}
		}()
	})
}

func applySnapshot(data []byte) {
	if len(data) == 0 {
		return
	}
	var snap struct {
		DNS  []string `json:"dns"`
		Has6 bool     `json:"has6"`
		LAN  string   `json:"lan"`
	}
	if json.Unmarshal(data, &snap) != nil {
		return
	}
	st := &netState{has6: snap.Has6, lan: snap.LAN}
	for _, s := range snap.DNS {
		if ip, err := netip.ParseAddr(s); err == nil {
			st.dns = append(st.dns, ip.Unmap())
		}
	}
	state.Store(st)
}

func current() *netState {
	initState()
	return state.Load()
}

// Prepare asks Android for VPN consent if the app does not yet have it.
func Prepare() error {
	initState()
	var res struct {
		Network json.RawMessage `json:"network"`
	}
	err := plugin.Call(context.Background(), "prepare", nil, &res)
	var ne *mygo.NativeError
	if errors.As(err, &ne) && ne.Code == "Canceled" {
		return ErrCanceled
	}
	if err == nil {
		applySnapshot(res.Network)
	}
	return err
}

// StartService starts the foreground VPN service showing title.
func StartService(title string) error {
	initState()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var res struct {
		Network json.RawMessage `json:"network"`
	}
	err := plugin.Call(ctx, "startService", map[string]any{"title": title}, &res)
	if err == nil {
		applySnapshot(res.Network)
	}
	return err
}

// StopService stops the foreground VPN service.
func StopService() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = plugin.Call(ctx, "stop", nil, nil)
}

// Open establishes the TUN interface on Android's VpnService and returns
// its detached non-blocking file descriptor, which the caller closes.
func Open(opts Options) (int, error) {
	initState()
	addrs := make([]string, len(opts.Addresses))
	for i, p := range opts.Addresses {
		addrs[i] = p.String()
	}
	dns := make([]string, len(opts.DNS))
	for i, a := range opts.DNS {
		dns[i] = a.String()
	}
	routes := make([]string, len(opts.Routes))
	for i, p := range opts.Routes {
		routes[i] = p.String()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var res struct {
		FD      int             `json:"fd"`
		Network json.RawMessage `json:"network"`
	}
	err := plugin.Call(ctx, "open", map[string]any{
		"title":     opts.Title,
		"mtu":       opts.MTU,
		"addresses": addrs,
		"dns":       dns,
		"routes":    routes,
	}, &res)
	if err != nil {
		return 0, err
	}
	applySnapshot(res.Network)
	return res.FD, nil
}

// DNSServers returns the active physical network's DNS servers.
func DNSServers() []netip.Addr {
	return append([]netip.Addr(nil), current().dns...)
}

// HasIPv6 reports whether the active physical network has global IPv6.
func HasIPv6() bool { return current().has6 }

// LANIP returns the device's private IPv4 address on the physical network, or "".
func LANIP() string { return current().lan }

// OnNetworkChange calls fn when the underlying physical network changes.
func OnNetworkChange(fn func()) func() {
	initState()
	p := &fn
	cbMu.Lock()
	netCBs = append(netCBs, p)
	cbMu.Unlock()
	return func() {
		cbMu.Lock()
		for i, x := range netCBs {
			if x == p {
				netCBs = append(netCBs[:i], netCBs[i+1:]...)
				break
			}
		}
		cbMu.Unlock()
	}
}

// OnRevoke calls fn when the system or notification disconnects the VPN.
func OnRevoke(fn func()) func() {
	initState()
	p := &fn
	cbMu.Lock()
	revCBs = append(revCBs, p)
	cbMu.Unlock()
	return func() {
		cbMu.Lock()
		for i, x := range revCBs {
			if x == p {
				revCBs = append(revCBs[:i], revCBs[i+1:]...)
				break
			}
		}
		cbMu.Unlock()
	}
}

// SetTheme informs the host's resume cover whether the app uses "light",
// "dark", or "" (system) appearance.
func SetTheme(theme string) {
	initState()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = plugin.Call(ctx, "setTheme", map[string]any{"theme": theme}, nil)
	}()
}

// FrameShown dismisses the host's resume cover after Go has swapped the
// first resumed frame onto the SurfaceView.
func FrameShown() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = plugin.Call(ctx, "frameShown", nil, nil)
	}()
}
