//go:build !android

package core

import (
	"net"
	"syscall"

	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/control"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku/doh"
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

// prepareTUN configures opts to create and monitor the system's TUN.
func (p *physical) prepareTUN(opts *tun.Options, _ *ctl.Start) error {
	opts.InterfaceFinder = p.finder
	opts.InterfaceMonitor = p.ifMon
	return nil
}

func (p *physical) onChange(fn func(switched bool)) {
	p.ifMon.RegisterCallback(func(*control.Interface, int) { fn(true) })
}

// ifName is the default interface's name, or "".
func (p *physical) ifName() string {
	if i := p.ifMon.DefaultInterface(); i != nil {
		return i.Name
	}
	return ""
}

// has6 tells whether the default interface has a global IPv6 address, by
// which what goes direct to an IPv6 address can leave. Many networks give
// none, though the TUN takes IPv6, so that none of it leaks.
func (p *physical) has6() bool {
	if i := p.ifMon.DefaultInterface(); i != nil {
		for _, a := range i.Addresses {
			if ip := a.Addr(); ip.Is6() && !ip.Is4In6() && ip.IsGlobalUnicast() && !ip.IsPrivate() {
				return true
			}
		}
	}
	return false
}

func (p *physical) close() {
	p.ifMon.Close()
	p.netMon.Close()
}
