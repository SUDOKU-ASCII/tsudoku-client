package core

import (
	"net/netip"
	"unsafe"

	"golang.org/x/sys/windows"
)

// localServers returns the servers of the adapters that are up.
func localServers(string) []netip.Addr {
	size := uint32(16 << 10)
	var b []byte
	var err error
	for range 3 {
		b = make([]byte, size)
		err = windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_SKIP_ANYCAST|
			windows.GAA_FLAG_SKIP_MULTICAST|windows.GAA_FLAG_SKIP_FRIENDLY_NAME, 0,
			(*windows.IpAdapterAddresses)(unsafe.Pointer(&b[0])), &size)
		if err != windows.ERROR_BUFFER_OVERFLOW {
			break
		}
	}
	if err != nil {
		return nil
	}
	var l []netip.Addr
	for a := (*windows.IpAdapterAddresses)(unsafe.Pointer(&b[0])); a != nil; a = a.Next {
		if a.OperStatus != windows.IfOperStatusUp {
			continue
		}
		for s := a.FirstDnsServerAddress; s != nil; s = s.Next {
			ip, ok := netip.AddrFromSlice(s.Address.IP())
			// fec0:0:0:ffff::1-3 are Windows' placeholders for none.
			if ok && !(ip.Is6() && ip.As16()[0] == 0xfe && ip.As16()[1] == 0xc0) {
				l = keepServer(l, ip)
			}
		}
	}
	return l
}
