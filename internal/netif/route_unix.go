// SPDX-License-Identifier: MIT

//go:build !windows

package netif

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"time"

	"networktoolkit/internal/lingua"
)

// DefaultRoute dà il nome della scheda che porta il traffico verso Internet (la rotta predefinita), con lo
// stesso comando che si userebbe da terminale: `route -n get default` su macOS, `ip route get 1.1.1.1` su Linux.
func DefaultRoute() (string, error) {
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if runtime.GOOS == "darwin" {
		out, err := exec.CommandContext(ctx, "route", "-n", "get", "default").Output()
		if err != nil {
			return "", err
		}
		return nonVuoto(parseRouteDarwin(string(out)))
	}
	out, err := exec.CommandContext(ctx, "ip", "route", "get", "1.1.1.1").Output()
	if err != nil {
		return "", err
	}
	return nonVuoto(parseRouteLinux(string(out)))
}

func nonVuoto(nome string) (string, error) {
	if nome == "" {
		return "", errors.New(lingua.T("rotta predefinita non trovata", "default route not found", "ruta predeterminada no encontrada"))
	}
	return nome, nil
}
