// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"strings"

	"networktoolkit/internal/lingua"
	"networktoolkit/internal/store"
)

// tr dà il testo nella lingua dell'interfaccia (internal/lingua).
func tr(it, en, es string) string { return lingua.T(it, en, es) }

const fileLingua = "language.txt"

// leggiLingua legge la lingua scelta (it, en o es); senza file o con un file strano è l'italiano.
func leggiLingua() string {
	d, err := store.ConfigDir()
	if err != nil {
		return "it"
	}
	b, err := os.ReadFile(filepath.Join(d, fileLingua))
	if err != nil {
		return "it"
	}
	return lingua.Valida(strings.TrimSpace(string(b)))
}

// SetLanguage cambia la lingua dell'interfaccia e la ricorda per la prossima apertura.
func (a *App) SetLanguage(code string) error {
	code = lingua.Valida(code)
	lingua.Imposta(code)
	d, err := store.ConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d, fileLingua), []byte(code), 0o644)
}

// GetLanguage dice al frontend la lingua scelta.
func (a *App) GetLanguage() string { return lingua.Corrente() }
