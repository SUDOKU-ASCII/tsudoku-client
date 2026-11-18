//go:build android && !with_gvisor

package core

// Android's VpnService excludes our own UID from the TUN's policy routing
// table, so sing-tun's kernel-listener stack cannot reply to packets on the
// TUN subnet. Android builds must always set -tags=with_gvisor.
const _ = androidRequiresWithGVisorBuildTag
