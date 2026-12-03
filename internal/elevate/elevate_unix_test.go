// SPDX-License-Identifier: MIT

//go:build darwin || linux

package elevate

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestScriviEsito(t *testing.T) {
	dir := t.TempDir()

	// il file creato dalla GUI è vuoto e viene riempito
	p := filepath.Join(dir, "esito.json")
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := scriviEsito(p, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "{}" {
		t.Fatalf("contenuto %q", b)
	}

	// senza file non si crea niente
	assente := filepath.Join(dir, "assente.json")
	if err := scriviEsito(assente, []byte("{}")); err == nil {
		t.Fatal("ha creato un file che non c'era")
	}
	if _, err := os.Stat(assente); err == nil {
		t.Fatal("il file assente è comparso")
	}

	// un file che non è vuoto non si tocca
	pieno := filepath.Join(dir, "pieno.json")
	if err := os.WriteFile(pieno, []byte("di qualcun altro"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := scriviEsito(pieno, []byte("{}")); err == nil {
		t.Fatal("ha scritto in un file non vuoto")
	}
	if b, _ := os.ReadFile(pieno); string(b) != "di qualcun altro" {
		t.Fatalf("file toccato: %q", b)
	}
}

func TestScriviEsitoNonSegueCollegamenti(t *testing.T) {
	dir := t.TempDir()
	bersaglio := filepath.Join(dir, "bersaglio")
	if err := os.WriteFile(bersaglio, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	// collegamento simbolico al posto del file
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(bersaglio, link); err != nil {
		t.Fatal(err)
	}
	if err := scriviEsito(link, []byte("{}")); err == nil {
		t.Fatal("ha seguito il collegamento simbolico")
	}

	// hard link: il file ha due nomi, potrebbe essere un file di un altro
	hard := filepath.Join(dir, "hard.json")
	if err := os.Link(bersaglio, hard); err != nil {
		t.Skip("hard link non possibili qui:", err)
	}
	if err := scriviEsito(hard, []byte("{}")); err == nil {
		t.Fatal("ha scritto in un file con due nomi")
	}
	if b, _ := os.ReadFile(bersaglio); len(b) != 0 {
		t.Fatalf("bersaglio toccato: %q", b)
	}
}

func TestScriviEsitoNonSiBloccaSuFifo(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "fifo.json")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skip("fifo non possibili qui:", err)
	}
	fatto := make(chan error, 1)
	go func() { fatto <- scriviEsito(fifo, []byte("{}")) }()
	if err := <-fatto; err == nil {
		t.Fatal("ha scritto in un FIFO")
	}
}
