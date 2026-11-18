//go:build android

package core

import (
	"net"
	"net/netip"

	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/control"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/SUDOKU-ASCII/tsudoku/doh"
)

// physical is the network under Android's VpnService, which leaves the
// app's own sockets out of the TUN.
type physical struct {
	finder control.InterfaceFinder
	dialer net.Dialer
	off    func()
}

func newPhysical() (*physical, error) {
	return &physical{finder: control.NewDefaultInterfaceFinder(), dialer: net.Dialer{KeepAlive: doh.KeepAlive}}, nil
}

// prepareTUN establishes the TUN through Android's VpnService and gives its
// file descriptor to sing-tun.
func (p *physical) prepareTUN(opts *tun.Options, st *ctl.Start) error {
	opts.MTU = 1500
	opts.InterfaceFinder = p.finder
	opts.EXP_ExternalConfiguration = true
	routes, err := opts.BuildAutoRouteRanges(false)
	if err != nil {
		return err
	}
	title := st.Title
	if title == "" {
		title = st.Config.Server
	}
	fd, err := vpn.Open(vpn.Options{
		Title:     title,
		MTU:       opts.MTU,
		Addresses: append(append([]netip.Prefix(nil), opts.Inet4Address...), opts.Inet6Address...),
		DNS:       []netip.Addr{tunDNS},
		Routes:    routes,
		AppMode:   st.AppMode,
		Apps:      st.Apps,
	})
	if err != nil {
		return err
	}
	opts.FileDescriptor = fd
	return nil
}

func (p *physical) onChange(fn func(switched bool)) {
	p.off = vpn.OnNetworkChange(fn)
}

func (p *physical) ifName() string { return "" }

func (p *physical) has6() bool { return vpn.HasIPv6() }

func (p *physical) close() {
	if p.off != nil {
		p.off()
	}
}
