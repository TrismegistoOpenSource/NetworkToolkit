// SPDX-License-Identifier: MIT

// Package elevate esegue l'helper privilegiato: lo stesso binario, rilanciato
// in "modo helper" con privilegi di amministratore. La GUI resta non
// privilegiata (obbligatorio su macOS, buona norma ovunque) e chiede la
// password una sola volta per ogni switch, tramite il dialog nativo dell'OS.
//
// Protocollo, identico sui tre sistemi:
//
//	<exe> __apply <richiesta-base64> <file-di-uscita>
//
// L'helper decodifica la richiesta, applica i cambi e scrive la Response JSON
// nel file di uscita (creato dalla GUI, così lei lo può rileggere). Si
// usa un file invece dello stdout perché su Windows l'elevazione via
// ShellExecute non lo cattura: un unico meccanismo per tutti evita divergenze.
package elevate

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"networktoolkit/internal/changer"
	"networktoolkit/internal/lingua"
)

// HelperArg è il primo argomento che mette il binario in modo helper.
const HelperArg = "__apply"

// IsHelperInvocation dice se questo processo è stato lanciato come helper.
func IsHelperInvocation(args []string) bool {
	return len(args) >= 2 && args[1] == HelperArg
}

// RunHelper esegue il modo helper: decodifica la richiesta dall'argomento
// base64, applica i cambi e scrive la Response nel file indicato. Restituisce
// il codice di uscita del processo.
func RunHelper(args []string) int {
	if len(args) < 4 {
		fmt.Fprintln(os.Stderr, lingua.T("uso: <exe> __apply <richiesta-base64> <file-uscita>", "usage: <exe> __apply <request-base64> <output-file>", "uso: <exe> __apply <solicitud-base64> <archivo-de-salida>"))
		return 2
	}
	raw, err := base64.StdEncoding.DecodeString(args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, lingua.T("richiesta non decodificabile:", "request cannot be decoded:", "la solicitud no se puede decodificar:"), err)
		return 2
	}
	var req changer.Request
	if err := json.Unmarshal(raw, &req); err != nil {
		fmt.Fprintln(os.Stderr, lingua.T("richiesta non valida:", "invalid request:", "solicitud no válida:"), err)
		return 2
	}

	lingua.Imposta(req.Lingua)
	resp := changer.Apply(req)

	data, err := json.Marshal(resp)
	if err != nil {
		fmt.Fprintln(os.Stderr, lingua.T("serializzazione risposta fallita:", "response serialization failed:", "falló la serialización de la respuesta:"), err)
		return 1
	}
	if err := scriviEsito(args[3], data); err != nil {
		fmt.Fprintln(os.Stderr, lingua.T("scrittura risposta fallita:", "writing the response failed:", "falló la escritura de la respuesta:"), err)
		return 1
	}
	return 0
}

var (
	sumMu    sync.Mutex
	sumAvvio string
)

// Ricorda registra l'impronta SHA-256 del file che verrà eseguito con i privilegi: va chiamata all'avvio. Prima di ogni
// elevazione Run la ricontrolla e rifiuta se il file è cambiato nel frattempo (un programma malevolo con i permessi
// dell'utente potrebbe averlo sostituito). Riduce il rischio, non lo annulla: il file parte solo DOPO la password, quindi
// resta una finestra lunga quanto la richiesta della password, in cui un programma con i permessi dell'utente può sostituirlo.
func Ricorda(exe string) {
	if s, err := impronta(Eseguibile(exe)); err == nil {
		sumMu.Lock()
		sumAvvio = s
		sumMu.Unlock()
	}
}

func verifica(exe string) error {
	s, err := impronta(Eseguibile(exe))
	sumMu.Lock()
	if sumAvvio == "" && err == nil {
		sumAvvio = s // all'avvio non si era potuto leggere: da ora in poi si confronta con questa
	}
	atteso := sumAvvio
	sumMu.Unlock()
	if err != nil || s != atteso {
		return fmt.Errorf("%s", lingua.T(
			"il programma è cambiato dopo l'avvio: chiudi e riapri NetworkToolkit",
			"the program changed after it started: close and reopen NetworkToolkit",
			"el programa cambió después de iniciarse: cierra y vuelve a abrir NetworkToolkit"))
	}
	return nil
}

func impronta(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ErrCanceled indica che l'utente ha annullato il dialog della password.
var ErrCanceled = lingua.Errore{"operazione annullata", "operation cancelled", "operación cancelada"}

// Run costruisce la richiesta, lancia l'helper elevato e restituisce la
// Response. Un fallimento di elevazione (password annullata, pkexec assente)
// torna come errore; i fallimenti per singola scheda stanno dentro la Response.
func Run(exe string, req changer.Request) (changer.Response, error) {
	var zero changer.Response

	exe = Eseguibile(exe)
	if err := verifica(exe); err != nil {
		return zero, err
	}
	req.Lingua = lingua.Corrente()
	payload, err := json.Marshal(req)
	if err != nil {
		return zero, err
	}
	b64 := base64.StdEncoding.EncodeToString(payload)

	out, err := os.CreateTemp("", "ntk-result-*.json")
	if err != nil {
		return zero, err
	}
	outPath := out.Name()
	out.Close()
	defer os.Remove(outPath)

	// Attesa massima dopo la password (usata solo su Windows): ogni scheda può impiegare fino a 60 s per riavviarsi.
	attesa := time.Duration(len(req.Targets))*60*time.Second + 30*time.Second
	if err := platformElevate(exe, b64, outPath, attesa); err != nil {
		return zero, err
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		return zero, fmt.Errorf(lingua.T("helper terminato senza produrre un risultato: %w", "helper ended without producing a result: %w", "el ayudante terminó sin producir un resultado: %w"), err)
	}
	var resp changer.Response
	if err := json.Unmarshal(data, &resp); err != nil {
		return zero, fmt.Errorf(lingua.T("risposta dell'helper illeggibile: %w", "helper response unreadable: %w", "la respuesta del ayudante no se puede leer: %w"), err)
	}
	return resp, nil
}
