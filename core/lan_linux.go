//go:build linux && !android

package core

import (
	"net/netip"
	"os"
)

// localServers returns systemd-resolved's servers, or resolv.conf's.
func localServers(string) []netip.Addr {
	for _, f := range []string{"/run/systemd/resolve/resolv.conf", "/etc/resolv.conf"} {
		if b, err := os.ReadFile(f); err == nil {
			if l := nameservers(b, "nameserver"); len(l) > 0 {
				return l
			}
		}
	}
	return nil
}
