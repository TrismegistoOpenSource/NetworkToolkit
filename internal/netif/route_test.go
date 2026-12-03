// SPDX-License-Identifier: MIT

package netif

import "testing"

func TestParseRouteDarwin(t *testing.T) {
	out := `   route to: default
destination: default
       mask: default
    gateway: 192.168.1.1
  interface: en7
      flags: <UP,GATEWAY,DONE,STATIC,PRCLONING,GLOBAL>
`
	if got := parseRouteDarwin(out); got != "en7" {
		t.Fatalf("interfaccia %q, attesa en7", got)
	}
	if got := parseRouteDarwin("route: writing to routing socket: not in table"); got != "" {
		t.Fatalf("senza rotta: %q", got)
	}
}

func TestParseRouteLinux(t *testing.T) {
	out := "1.1.1.1 via 192.168.1.1 dev enp3s0 src 192.168.1.20 uid 1000 \n    cache \n"
	if got := parseRouteLinux(out); got != "enp3s0" {
		t.Fatalf("interfaccia %q, attesa enp3s0", got)
	}
	if got := parseRouteLinux("RTNETLINK answers: Network is unreachable"); got != "" {
		t.Fatalf("senza rotta: %q", got)
	}
	if got := parseRouteLinux("1.1.1.1 dev"); got != "" {
		t.Fatalf("riga troncata: %q", got)
	}
}
