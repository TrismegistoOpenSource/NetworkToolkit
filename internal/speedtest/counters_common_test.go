// SPDX-License-Identifier: MIT

package speedtest

import (
	"testing"

	"networktoolkit/internal/netif"
)

func TestSceltaScheda(t *testing.T) {
	wifi := netif.Interface{Name: "en0", IsActive: true}
	cavo := netif.Interface{Name: "en7", IsActive: true}
	spenta := netif.Interface{Name: "en9"}

	casi := []struct {
		nome   string
		lista  []netif.Interface
		rotta  string
		atteso string
	}{
		{"Wi-Fi e cavo: vince la rotta", []netif.Interface{wifi, cavo}, "en7", "en7"},
		{"rotta sconosciuta: prima attiva", []netif.Interface{spenta, wifi, cavo}, "utun3", "en0"},
		{"nessuna rotta: prima attiva", []netif.Interface{spenta, cavo}, "", "en7"},
		{"nessuna attiva: la prima", []netif.Interface{spenta}, "", "en9"},
	}
	for _, c := range casi {
		got, err := sceltaScheda(c.lista, c.rotta)
		if err != nil || got != c.atteso {
			t.Errorf("%s: %q, %v (atteso %q)", c.nome, got, err, c.atteso)
		}
	}
	if _, err := sceltaScheda(nil, "en0"); err == nil {
		t.Error("elenco vuoto: atteso un errore")
	}
}
