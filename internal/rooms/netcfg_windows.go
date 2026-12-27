//go:build windows

package rooms

import (
	"net"
	"net/netip"
	"strconv"
)

func linkUp(name string, mtu int) error {
	return netsh("interface", "ipv4", "set", "subinterface", name, "mtu="+strconv.Itoa(mtu), "store=active")
}

// syncAddresses adds each address with its room's mask; Windows adds the room's
// on-link route and picks that address as the source.
func syncAddresses(name string, add, remove []netip.Prefix) error {
	for _, a := range remove {
		_ = netsh("interface", "ipv4", "delete", "address", "name="+name, "address="+a.Addr().String())
	}
	for _, a := range add {
		if err := netsh("interface", "ipv4", "add", "address", "name="+name, "address="+a.Addr().String(), "mask="+mask(a), "store=active"); err != nil {
			return err
		}
	}
	return nil
}

func openRoutes(name string) error {
	for _, args := range windowsOpenCommands(name) {
		if err := netsh(args...); err != nil {
			return err
		}
	}
	return nil
}

func syncRoutes(name string, broadcasts bool) error {
	return netsh(windowsMetricCommand(name, broadcasts)...)
}

func allowMembers(name string) error { return powershell(allowMembersScript(name)) }

func setDNS(string) error {
	clearDNS("")
	return powershell(setDNSScript())
}

func clearDNS(string) { _ = powershell(clearDNSScript()) }

func powershell(script string) error {
	return run("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
}

func mask(p netip.Prefix) string {
	return net.IP(net.CIDRMask(p.Bits(), 32)).String()
}

func netsh(args ...string) error { return run("netsh", args...) }
