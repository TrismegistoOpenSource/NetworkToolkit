// SPDX-License-Identifier: MIT

package speedtest

import (
	"errors"

	"networktoolkit/internal/lingua"
	"networktoolkit/internal/netif"
)

// activeInterfaceName riusa l'elenco schede già scritto per il MAC changer:
// stessa nozione di "scheda attiva" in tutto il toolkit, condivisa fra i tre
// lettori di contatori per-OS.
func activeInterfaceName() (string, error) {
	list, err := netif.List()
	if err != nil {
		return "", err
	}
	// La scheda che porta davvero il traffico verso Internet (rotta predefinita): con Wi-Fi e cavo insieme
	// è quella giusta. Se il comando non risponde, si torna alla prima scheda attiva.
	rotta, _ := netif.DefaultRoute()
	return sceltaScheda(list, rotta)
}

// sceltaScheda: la scheda della rotta predefinita se c'è nell'elenco, altrimenti la prima attiva, altrimenti la prima.
func sceltaScheda(list []netif.Interface, rotta string) (string, error) {
	for _, it := range list {
		if rotta != "" && it.Name == rotta {
			return it.Name, nil
		}
	}
	for _, it := range list {
		if it.IsActive {
			return it.Name, nil
		}
	}
	if len(list) > 0 {
		return list[0].Name, nil // nessuna "attiva" rilevata: la prima è un fallback ragionevole
	}
	return "", errors.New(lingua.T("nessuna interfaccia di rete trovata", "no network interface found", "no se ha encontrado ninguna interfaz de red"))
}
