// SPDX-License-Identifier: MIT

//go:build linux

package elevate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"networktoolkit/internal/lingua"
)

// platformElevate usa pkexec, che apre il dialog grafico di polkit. È la via
// giusta da una GUI: sudo/doas vogliono un terminale e non propagano
// $DISPLAY/$XAUTHORITY. pkexec passa gli argomenti direttamente al programma,
// quindi non serve alcun quoting per la shell.
func platformElevate(exe, b64, outPath string, _ time.Duration) error {
	if _, err := exec.LookPath("pkexec"); err != nil {
		return fmt.Errorf(lingua.T("pkexec non trovato: installa polkit, oppure esegui l'helper da terminale con sudo (%w)", "pkexec not found: install polkit, or run the helper from a terminal with sudo (%w)", "pkexec no encontrado: instala polkit, o ejecuta el ayudante desde una terminal con sudo (%w)"), err)
	}
	c := exec.Command(pkexecPath(), exe, HelperArg, b64, outPath)
	out, err := c.CombinedOutput()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			switch ee.ExitCode() {
			case 126:
				return ErrCanceled // autorizzazione negata o dialog chiuso
			case 127:
				return fmt.Errorf("%s", lingua.T("autenticazione pkexec fallita", "pkexec authentication failed", "falló la autenticación de pkexec"))
			}
		}
		return errWithOutput(err, string(out))
	}
	return nil
}

// Eseguibile dà il file che parte con i privilegi. Dentro un AppImage l'eseguibile sta in un montaggio FUSE dell'utente, che root
// non può eseguire: si passa il file AppImage ($APPIMAGE), che root monta da sé.
//
// $APPIMAGE vale solo se questo eseguibile sta davvero dentro quell'AppImage ($APPDIR): se NetworkToolkit è un binario normale
// lanciato da un'altra AppImage, la variabile è ereditata e non è nostra.
func Eseguibile(exe string) string {
	ai, dir := os.Getenv("APPIMAGE"), os.Getenv("APPDIR")
	if ai != "" && dir != "" && strings.HasPrefix(exe, filepath.Clean(dir)+"/") {
		return ai
	}
	return exe
}

// pkexecPath: percorso fisso di pkexec, così un «pkexec» messo dall'utente in una cartella del suo PATH non prende il suo posto.
func pkexecPath() string {
	if _, err := os.Stat("/usr/bin/pkexec"); err == nil {
		return "/usr/bin/pkexec"
	}
	return "pkexec"
}
