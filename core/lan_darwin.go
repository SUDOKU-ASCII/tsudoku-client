package core

import (
	"net/netip"
	"os/exec"
	"strings"
)

// localServers returns the resolvers' servers, or once we have set our own
// on every service, those the DHCP server gave the default interface.
func localServers(ifName string) []netip.Addr {
	out, _ := exec.Command("/usr/sbin/scutil", "--dns").Output()
	l := nameservers(out, "nameserver")
	if len(l) == 0 && ifName != "" {
		out, _ = exec.Command("/usr/sbin/ipconfig", "getoption", ifName, "domain_name_server").Output()
		ip, _ := netip.ParseAddr(strings.TrimSpace(string(out)))
		l = keepServer(l, ip)
	}
	return l
}
