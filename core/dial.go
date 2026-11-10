package core

import (
	"errors"
	"net"
	"net/netip"
	"syscall"

	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/control"

	"github.com/SUDOKU-ASCII/tsudoku/doh"
)

// The TUN's addresses. Its DNS address, the next one, is where the system
// is told to ask, and every query on port 53 is answered as if asked there.
var (
	tunNet4 = netip.MustParsePrefix("172.19.0.1/30")
	tunNet6 = netip.MustParsePrefix("fdfe:dcba:9876::1/126")
	tunDNS  = tunNet4.Addr().Next()
)

// physical is the network under the TUN: what is routed direct is dialed
// bound to the default interface, so that it leaves by it, not by the TUN
// again.
type physical struct {
	finder control.InterfaceFinder
	netMon tun.NetworkUpdateMonitor
	ifMon  tun.DefaultInterfaceMonitor
	dialer net.Dialer
}

func newPhysical() (*physical, error) {
	p := &physical{finder: control.NewDefaultInterfaceFinder()}
	var err error
	if p.netMon, err = tun.NewNetworkUpdateMonitor(singLog{}); err != nil {
		return nil, err
	}
	p.ifMon, err = tun.NewDefaultInterfaceMonitor(p.netMon, singLog{},
		tun.DefaultInterfaceMonitorOptions{InterfaceFinder: p.finder})
	if err != nil {
		return nil, err
	}
	if err = p.netMon.Start(); err != nil {
		return nil, err
	}
	if err = p.ifMon.Start(); err != nil {
		p.netMon.Close()
		return nil, err
	}
	bind := control.BindToInterfaceFunc(p.finder, func(string, string) (string, int, error) {
		i := p.ifMon.DefaultInterface()
		if i == nil {
			return "", -1, errNoNetwork
		}
		return i.Name, i.Index, nil
	})
	p.dialer = net.Dialer{KeepAlive: doh.KeepAlive,
		Control: func(network, address string, c syscall.RawConn) error { return bind(network, address, c) }}
	return p, nil
}

var errNoNetwork = errors.New("no network")

// ifName is the default interface's name, or "".
func (p *physical) ifName() string {
	if i := p.ifMon.DefaultInterface(); i != nil {
		return i.Name
	}
	return ""
}

func (p *physical) close() {
	p.ifMon.Close()
	p.netMon.Close()
}
