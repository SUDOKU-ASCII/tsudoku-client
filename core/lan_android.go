//go:build android

package core

import (
	"net/netip"

	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
)

// localServers returns the active underlying network's DNS servers.
func localServers(string) []netip.Addr {
	var l []netip.Addr
	for _, ip := range vpn.DNSServers() {
		l = keepServer(l, ip)
	}
	return l
}
