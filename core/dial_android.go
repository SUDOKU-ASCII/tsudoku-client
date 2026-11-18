//go:build android

package core

import (
	"net"
	"net/netip"
	"syscall"

	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/control"

	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/SUDOKU-ASCII/tsudoku/doh"
)

// physical is the network under Android's VpnService: outbound sockets call
// VpnService.protect so they bypass the tunnel without netlink or root.
type physical struct {
	finder control.InterfaceFinder
	dialer net.Dialer
	off    func()
}

func newPhysical() (*physical, error) {
	p := &physical{finder: control.NewDefaultInterfaceFinder()}
	p.dialer = net.Dialer{
		KeepAlive: doh.KeepAlive,
		Control: func(_, _ string, c syscall.RawConn) error {
			var perr error
			if err := c.Control(func(fd uintptr) { perr = vpn.Protect(int(fd)) }); err != nil {
				return err
			}
			return perr
		},
	}
	return p, nil
}

// prepareTUN establishes the TUN through Android's VpnService and gives its
// file descriptor to sing-tun.
func (p *physical) prepareTUN(opts *tun.Options, title string) error {
	opts.MTU = 9000
	opts.InterfaceFinder = p.finder
	opts.EXP_ExternalConfiguration = true
	routes, err := opts.BuildAutoRouteRanges(false)
	if err != nil {
		return err
	}
	fd, err := vpn.Open(vpn.Options{
		Title:     title,
		MTU:       opts.MTU,
		Addresses: append(append([]netip.Prefix(nil), opts.Inet4Address...), opts.Inet6Address...),
		DNS:       []netip.Addr{tunDNS},
		Routes:    routes,
	})
	if err != nil {
		return err
	}
	opts.FileDescriptor = fd
	return nil
}

func (p *physical) onChange(fn func()) {
	p.off = vpn.OnNetworkChange(fn)
}

func (p *physical) ifName() string { return "" }

func (p *physical) has6() bool { return vpn.HasIPv6() }

func (p *physical) close() {
	if p.off != nil {
		p.off()
	}
}
