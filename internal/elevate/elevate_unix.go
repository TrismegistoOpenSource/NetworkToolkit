// SPDX-License-Identifier: MIT

//go:build darwin || linux

package elevate

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"networktoolkit/internal/lingua"
)

// errWithOutput allega alla causa la coda dell'output del comando di
// elevazione, dove finisce il motivo vero del fallimento.
func errWithOutput(err error, out string) error {
	out = strings.TrimSpace(out)
	if out == "" {
		return err
	}
	if len(out) > 800 {
		out = out[len(out)-800:]
	}
	return fmt.Errorf("%v — %s", err, out)
}

// scriviEsito scrive il risultato nel file creato dalla GUI, SENZA crearlo: con root che crea un file di un altro utente in /tmp,
// il kernel (fs.protected_regular) può rifiutare. Da root non ci si fida del percorso: O_NOFOLLOW non segue un collegamento
// messo al posto del file, O_NONBLOCK evita di restare appesi su un FIFO, e il controllo dopo l'apertura accetta solo un file
// normale, vuoto (la GUI lo ha creato vuoto) e con un solo nome (niente hard link a file di root).
func scriviEsito(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); !st.Mode().IsRegular() || st.Size() != 0 || !ok || sys.Nlink != 1 {
		return fmt.Errorf("%s", lingua.T("file di uscita non valido", "invalid output file", "archivo de salida no válido"))
	}
	_, err = f.Write(data)
	return err
}
