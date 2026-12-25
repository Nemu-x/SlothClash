package main

import (
	"encoding/hex"
	"net/netip"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetIpNetEntry2 = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetIpNetEntry2")

// ipNetRow2 is MIB_IPNET_ROW2 (netioapi.h).
type ipNetRow2 struct {
	address        [28]byte // SOCKADDR_INET
	ifIndex        uint32
	ifLUID         uint64
	physical       [32]byte
	physicalLength uint32
	state          uint32
	flags          uint32
	reachability   uint32
}

// neighborMAC returns the link address the system has for ip on an interface,
// "" when it has none. It only reads the neighbour table, nothing is sent.
func neighborMAC(sockaddr *syscall.RawSockaddrAny, length int32, ifIndex uint32) string {
	var row ipNetRow2
	if length <= 0 || int(length) > len(row.address) {
		return ""
	}
	copy(row.address[:], unsafe.Slice((*byte)(unsafe.Pointer(sockaddr)), length))
	row.ifIndex = ifIndex
	if r, _, _ := procGetIpNetEntry2.Call(uintptr(unsafe.Pointer(&row))); r != 0 {
		return ""
	}
	if row.physicalLength == 0 || int(row.physicalLength) > len(row.physical) {
		return ""
	}
	return hex.EncodeToString(row.physical[:row.physicalLength])
}

func desyncGatewayParts() []string {
	const flags = windows.GAA_FLAG_INCLUDE_GATEWAYS | windows.GAA_FLAG_SKIP_ANYCAST | windows.GAA_FLAG_SKIP_MULTICAST | windows.GAA_FLAG_SKIP_DNS_SERVER
	size := uint32(16 << 10)
	var buffer []uint64 // aligned for the structures in it
	for attempt := 0; ; attempt++ {
		buffer = make([]uint64, (size+7)/8)
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, flags, 0, (*windows.IpAdapterAddresses)(unsafe.Pointer(&buffer[0])), &size)
		if err == nil {
			break
		}
		if err != windows.ERROR_BUFFER_OVERFLOW || attempt == 3 {
			return nil
		}
	}
	var gateways []desyncGateway
	for a := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buffer[0])); a != nil; a = a.Next {
		name := windows.UTF16PtrToString(a.FriendlyName)
		if a.OperStatus != windows.IfOperStatusUp || a.FirstGatewayAddress == nil || desyncOwnAdapter(name) {
			continue
		}
		networks := map[bool]string{} // by Is4
		for u := a.FirstUnicastAddress; u != nil; u = u.Next {
			ip, ok := netip.AddrFromSlice(u.Address.IP())
			if ip = ip.Unmap(); !ok || desyncOwnAddress(ip) || ip.IsLinkLocalUnicast() || networks[ip.Is4()] != "" {
				continue
			}
			if network, err := ip.WithZone("").Prefix(int(u.OnLinkPrefixLength)); err == nil {
				networks[ip.Is4()] = network.String()
			}
		}
		var found [2]*desyncGateway // IPv4, IPv6: the first router of each
		for g := a.FirstGatewayAddress; g != nil; g = g.Next {
			ip, ok := netip.AddrFromSlice(g.Address.IP())
			if ip = ip.Unmap(); !ok || desyncOwnAddress(ip) {
				continue
			}
			i, index := 0, a.IfIndex
			if ip.Is6() {
				i, index = 1, a.Ipv6IfIndex
			}
			if found[i] == nil {
				found[i] = &desyncGateway{adapter: name, network: networks[ip.Is4()], address: ip.String(), mac: neighborMAC(g.Address.Sockaddr, g.Address.SockaddrLength, index)}
			}
		}
		// One router describes the adapter's network. IPv6 routers and prefixes
		// come and go on the same network, so they only count without an IPv4 one.
		if found[0] != nil {
			gateways = append(gateways, *found[0])
		} else if found[1] != nil {
			gateways = append(gateways, *found[1])
		}
	}
	return gatewayParts(gateways)
}
