package core

import (
	"bufio"
	"bytes"
	"net/netip"
	"slices"
	"strings"
)

// The local network's DNS servers are found before the TUN is up, and
// again when the network changes; never our own address, nor a stub that
// would ask us back.
func keepServer(l []netip.Addr, ip netip.Addr) []netip.Addr {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsUnspecified() || ip == tunDNS || ip == stub || fakeNet.Contains(ip) ||
		tunNet4.Contains(ip) || slices.Contains(l, ip) {
		return l
	}
	return append(l, ip)
}

var stub = netip.MustParseAddr("127.0.0.53") // systemd-resolved's

// nameservers reads the servers of a resolv.conf, or of scutil's report.
func nameservers(b []byte, prefix string) []netip.Addr {
	var l []netip.Addr
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			if i := strings.IndexByte(rest, ']'); strings.HasPrefix(rest, "[") && i > 0 {
				rest = rest[i+1:] // scutil's "nameserver[0] : 192.168.1.1"
			}
			f := strings.Fields(strings.TrimLeft(rest, " \t:"))
			if len(f) > 0 {
				ip, _ := netip.ParseAddr(f[0])
				l = keepServer(l, ip)
			}
		}
	}
	return l
}
