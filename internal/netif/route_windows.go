// SPDX-License-Identifier: MIT

//go:build windows

package netif

import (
	"errors"

	"golang.org/x/sys/windows"

	"networktoolkit/internal/lingua"
)

// DefaultRoute dà il GUID della scheda che porta il traffico verso Internet: GetBestInterfaceEx verso
// 1.1.1.1 dà l'indice della scheda, poi si cerca il suo GUID fra le schede (GetAdaptersAddresses).
func DefaultRoute() (string, error) {
	var indice uint32
	sa := &windows.SockaddrInet4{Addr: [4]byte{1, 1, 1, 1}}
	if err := windows.GetBestInterfaceEx(sa, &indice); err != nil {
		return "", err
	}
	buf, addr, err := adapters()
	if err != nil {
		return "", err
	}
	if addr == nil {
		return "", errors.New(lingua.T("nessuna scheda", "no adapter", "ningún adaptador"))
	}
	_ = buf
	for a := addr; a != nil; a = a.Next {
		if a.IfIndex == indice {
			return windows.BytePtrToString(a.AdapterName), nil
		}
	}
	return "", errors.New(lingua.T("scheda della rotta predefinita non trovata", "default route adapter not found", "no se encontró el adaptador de la ruta predeterminada"))
}
