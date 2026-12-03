// SPDX-License-Identifier: MIT

package elevate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVerificaEseguibileCambiato(t *testing.T) {
	t.Setenv("APPIMAGE", "")
	exe := filepath.Join(t.TempDir(), "prova")
	if err := os.WriteFile(exe, []byte("uno"), 0o755); err != nil {
		t.Fatal(err)
	}
	Ricorda(exe)
	defer func() { sumMu.Lock(); sumAvvio = ""; sumMu.Unlock() }()

	if err := verifica(exe); err != nil {
		t.Fatalf("file invariato rifiutato: %v", err)
	}
	if err := os.WriteFile(exe, []byte("due"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := verifica(exe); err == nil {
		t.Fatal("file cambiato accettato")
	}
}

func TestVerificaSenzaImprontaDiAvvio(t *testing.T) {
	t.Setenv("APPIMAGE", "")
	exe := filepath.Join(t.TempDir(), "prova")
	if err := os.WriteFile(exe, []byte("uno"), 0o755); err != nil {
		t.Fatal(err)
	}
	sumMu.Lock()
	sumAvvio = "" // come se Ricorda non avesse potuto leggere il file
	sumMu.Unlock()
	defer func() { sumMu.Lock(); sumAvvio = ""; sumMu.Unlock() }()

	if err := verifica(exe); err != nil {
		t.Fatalf("prima richiesta rifiutata: %v", err)
	}
	// la prima lettura diventa il riferimento: un cambio dopo non passa più in silenzio
	if err := os.WriteFile(exe, []byte("due"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := verifica(exe); err == nil {
		t.Fatal("file cambiato accettato dopo la prima richiesta")
	}
	if err := verifica(filepath.Join(t.TempDir(), "non-esiste")); err == nil {
		t.Fatal("file illeggibile accettato")
	}
}
