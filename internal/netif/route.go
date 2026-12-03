// SPDX-License-Identifier: MIT

package netif

import "strings"

// parseRouteDarwin legge l'uscita di `route -n get default` e dà il nome della scheda della rotta
// predefinita (riga «interface: en0»). Vuoto se non c'è.
func parseRouteDarwin(out string) string {
	for _, riga := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(riga), ":"); ok && k == "interface" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// parseRouteLinux legge l'uscita di `ip route get 1.1.1.1` («1.1.1.1 via 192.168.1.1 dev eth0 src …») e
// dà il nome della scheda dopo «dev». Vuoto se non c'è.
func parseRouteLinux(out string) string {
	campi := strings.Fields(out)
	for i := 0; i+1 < len(campi); i++ {
		if campi[i] == "dev" {
			return campi[i+1]
		}
	}
	return ""
}
