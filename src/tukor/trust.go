// Tükör – who may say in a header where a visitor comes from. The apps believe Cf-Connecting-Ip (it
// counts wrong passwords, and decides whether a phone code is asked), so only the tunnel and the
// other Umbrel may send it. A device on the Wi-Fi that writes it itself loses it here.
package main

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
)

// Networks: the address ranges of Docker's own networks, or nil if Docker doesn't answer.
func (d *dockerCtl) Networks() []*net.IPNet {
	resp, err := d.client.Get("http://docker/networks")
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var nets []struct {
		IPAM struct {
			Config []struct {
				Subnet string `json:"Subnet"`
			} `json:"Config"`
		} `json:"IPAM"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&nets) != nil {
		return nil
	}
	var out []*net.IPNet
	for _, x := range nets {
		for _, c := range x.IPAM.Config {
			if _, s, err := net.ParseCIDR(c.Subnet); err == nil {
				out = append(out, s)
			}
		}
	}
	return out
}

func (e execCtl) Networks() []*net.IPNet { return nil }

func ownAddress(ip net.IP) bool {
	if ip.IsLoopback() {
		return true
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if x, ok := a.(*net.IPNet); ok && x.IP.Equal(ip) {
			return true
		}
	}
	return false
}

// otherUmbrel: the request comes from the paired server over Tailscale.
func (n *Node) otherUmbrel(ip net.IP) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	other := n.st.StandbyIP
	if n.cfg.Role != "primary" {
		other, _, _ = net.SplitHostPort(n.cfg.Peer)
	}
	return ip != nil && other != "" && ip.Equal(net.ParseIP(other))
}

// believed: the tunnel (a container on this machine or this machine itself) or the other Umbrel. While
// Docker hasn't told its networks, everybody is, because losing the header of real visitors is worse.
func (n *Node) believed(ip net.IP) bool {
	n.mu.Lock()
	nets := n.dockerNets
	n.mu.Unlock()
	if len(nets) == 0 {
		return true
	}
	if ip == nil {
		return false
	}
	for _, s := range nets {
		if s.Contains(ip) {
			return true
		}
	}
	return ownAddress(ip) || n.otherUmbrel(ip)
}

func stripOrigin(h http.Header) {
	for k := range h {
		l := strings.ToLower(k)
		if strings.HasPrefix(l, "cf-") || strings.HasPrefix(l, "x-forwarded-") || l == "forwarded" || l == "x-real-ip" || l == "tailscale-funnel-request" {
			delete(h, k)
		}
	}
}
