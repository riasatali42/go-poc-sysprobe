package network

import (
	"context"
	"net"

	gnet "github.com/shirou/gopsutil/v4/net"
)

type IPAddr struct {
	Addr   string `json:"addr"`
	Family string `json:"family"`
}

type Adapter struct {
	Name      string   `json:"name"`
	MAC       string   `json:"mac,omitempty"`
	MTU       int      `json:"mtu,omitempty"`
	IPs       []IPAddr `json:"ips,omitempty"`
	Flags     []string `json:"flags,omitempty"`
}

func Adapters(ctx context.Context) ([]Adapter, error) {
	ifs, err := gnet.InterfacesWithContext(ctx)
	if err != nil { return nil, err }
	out := make([]Adapter, 0, len(ifs))
	for _, in := range ifs {
		ad := Adapter{Name: in.Name, MAC: in.HardwareAddr, MTU: int(in.MTU), Flags: in.Flags}
		for _, a := range in.Addrs {
			family := "ipv4"
			ipStr := a.Addr
			if ip, _, err := net.ParseCIDR(a.Addr); err == nil {
				if ip.To4() == nil { family = "ipv6" }
				ipStr = ip.String()
			}
			ad.IPs = append(ad.IPs, IPAddr{Addr: ipStr, Family: family})
		}
		out = append(out, ad)
	}
	return out, nil
}
