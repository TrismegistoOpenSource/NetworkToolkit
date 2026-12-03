// SPDX-License-Identifier: MIT

// Package changer applica i cambi di MAC. È la parte PRIVILEGIATA: gira dentro
// l'helper elevato (un solo prompt di password per clic), mai nella GUI, che
// su macOS non può e non deve girare da root.
//
// L'orchestrazione (ciclo sui target, verifica post-applicazione, raccolta del
// log) è qui e condivisa; ogni OS fornisce solo platformSet e platformReset.
// La rilettura del MAC per la verifica è cross-platform e passa da
// internal/netif, così non si duplica codice di lettura per sistema.
package changer

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"networktoolkit/internal/lingua"
	"networktoolkit/internal/macaddr"
	"networktoolkit/internal/netif"
)

// Errori tipizzati: distinguono le cause di fallimento perché la GUI mostri un
// messaggio utile invece di un generico "non ha funzionato".
var (
	ErrNotSupported   = lingua.Errore{"operazione non supportata da questa scheda o driver", "operation not supported by this adapter or driver", "operación no admitida por este adaptador o controlador"}
	ErrPermission     = lingua.Errore{"permessi insufficienti (servono privilegi di amministratore)", "insufficient permissions (administrator privileges are required)", "permisos insuficientes (se necesitan privilegios de administrador)"}
	ErrDriverRejected = lingua.Errore{"il driver ha rifiutato il MAC", "the driver rejected the MAC", "el controlador rechazó la dirección MAC"}
	ErrVerifyFailed   = lingua.Errore{"il MAC non risulta cambiato dopo l'applicazione", "the MAC does not appear changed after applying", "la dirección MAC no aparece cambiada tras aplicarla"}
)

const (
	ActionSet   = "set"   // applica Target.MAC
	ActionReset = "reset" // torna al MAC di fabbrica e rimuove la persistenza
)

// Target è una scheda da modificare.
type Target struct {
	ID   string `json:"id"`   // identificatore stabile (nome BSD/kernel o GUID)
	Name string `json:"name"` // nome leggibile, solo per i messaggi di log
	Kind string `json:"kind"` // netif.KindWiFi o netif.KindEthernet
	// MAC è il nuovo indirizzo per ActionSet; per ActionReset è il MAC di
	// fabbrica atteso (per la verifica e, dove serve, per riscriverlo).
	MAC string `json:"mac"`
}

// Request è ciò che la GUI passa all'helper (serializzato in JSON base64).
type Request struct {
	Action     string   `json:"action"`
	Persistent bool     `json:"persistent"` // solo per ActionSet
	Targets    []Target `json:"targets"`
	// Lingua della GUI (it, en, es): l'helper è un altro processo e scrive i suoi messaggi nella stessa lingua.
	Lingua string `json:"lingua"`
}

// Result è l'esito per una singola scheda.
type Result struct {
	ID         string `json:"id"`
	OK         bool   `json:"ok"`
	CurrentMAC string `json:"currentMac"` // sempre rilette, così la GUI aggiorna il campo
	Message    string `json:"message"`
}

// Response è ciò che l'helper stampa su stdout.
type Response struct {
	Results []Result `json:"results"`
	Log     []string `json:"log"`
}

// Capabilities dice alla GUI quali pulsanti abilitare per l'OS corrente.
type Capabilities struct {
	OS           string `json:"os"`
	CanTemporary bool   `json:"canTemporary"` // cambio volatile, perso al riavvio
	CanPermanent bool   `json:"canPermanent"` // cambio che sopravvive al riavvio
}

type logbuf struct{ lines []string }

func (l *logbuf) add(format string, a ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, a...))
}

// Apply esegue la richiesta e restituisce l'esito per ogni scheda.
func Apply(req Request) Response {
	log := &logbuf{}
	var resp Response

	for _, t := range req.Targets {
		// L'helper gira come root e la richiesta arriva da riga di comando:
		// si valida tutto prima di toccare il sistema. Un ID con un a capo
		// finirebbe, per esempio, dentro il file .link di systemd-networkd.
		if err := validateTarget(req.Action, t); err != nil {
			log.add(lingua.T("[%s] RIFIUTATO: %v", "[%s] REJECTED: %v", "[%s] RECHAZADO: %v"), sanitizeForLog(t.Name), err)
			resp.Results = append(resp.Results, Result{ID: t.ID, OK: false, Message: err.Error()})
			continue
		}
		var opErr error
		switch req.Action {
		case ActionSet:
			log.add(lingua.T("[%s] applico %s%s", "[%s] applying %s%s", "[%s] aplico %s%s"), t.Name, t.MAC, persistSuffix(req.Persistent))
			opErr = platformSet(t, req.Persistent, log)
		case ActionReset:
			log.add(lingua.T("[%s] ripristino il MAC di fabbrica", "[%s] restoring the factory MAC", "[%s] restaurando la dirección MAC de fábrica"), t.Name)
			opErr = platformReset(t, log)
		default:
			opErr = fmt.Errorf(lingua.T("azione sconosciuta %q", "unknown action %q", "acción desconocida %q"), req.Action)
		}

		res := Result{ID: t.ID}
		cur, readErr := readCurrentMAC(t.ID)
		res.CurrentMAC = cur

		switch {
		case opErr != nil:
			res.OK = false
			res.Message = opErr.Error()
			log.add(lingua.T("[%s] ERRORE: %v", "[%s] ERROR: %v", "[%s] ERROR: %v"), t.Name, opErr)
		case readErr != nil:
			res.OK = false
			res.Message = lingua.T("cambio inviato ma rilettura del MAC fallita: ", "change sent but re-reading the MAC failed: ", "cambio enviado, pero la relectura de la dirección MAC falló: ") + readErr.Error()
			log.add("[%s] %s", t.Name, res.Message)
		case req.Action == ActionSet && !macEqual(cur, t.MAC):
			res.OK = false
			res.Message = fmt.Sprintf(lingua.T("%v: atteso %s, letto %s", "%v: expected %s, read %s", "%v: se esperaba %s, se leyó %s"), ErrVerifyFailed, t.MAC, cur)
			log.add(lingua.T("[%s] VERIFICA FALLITA: %s", "[%s] VERIFICATION FAILED: %s", "[%s] VERIFICACIÓN FALLIDA: %s"), t.Name, res.Message)
		default:
			res.OK = true
			res.Message = "ok"
			log.add(lingua.T("[%s] OK — MAC attuale %s", "[%s] OK — current MAC %s", "[%s] OK — dirección MAC actual %s"), t.Name, cur)
		}
		resp.Results = append(resp.Results, res)
	}

	resp.Log = log.lines
	return resp
}

// idPattern: nomi di interfaccia (en0, wlp0s20f3, enx00e04c68…) e GUID di
// Windows ({4D36E972-…}). Niente spazi, a capo, barre o caratteri di shell.
var idPattern = regexp.MustCompile(`^[A-Za-z0-9{}][A-Za-z0-9{}._:@-]{0,63}$`)

// ErrInvalidRequest: la richiesta all'helper non è ben formata.
var ErrInvalidRequest = lingua.Errore{"richiesta non valida", "invalid request", "solicitud no válida"}

func validateTarget(action string, t Target) error {
	if action != ActionSet && action != ActionReset {
		return fmt.Errorf(lingua.T("%w: azione sconosciuta %q", "%w: unknown action %q", "%w: acción desconocida %q"), ErrInvalidRequest, action)
	}
	if !idPattern.MatchString(t.ID) {
		return fmt.Errorf(lingua.T("%w: identificatore di scheda %q", "%w: adapter identifier %q", "%w: identificador de adaptador %q"), ErrInvalidRequest, t.ID)
	}
	if t.Kind != netif.KindWiFi && t.Kind != netif.KindEthernet {
		return fmt.Errorf(lingua.T("%w: tipo di scheda %q", "%w: adapter type %q", "%w: tipo de adaptador %q"), ErrInvalidRequest, t.Kind)
	}
	// Per il ripristino il MAC può mancare (si legge quello permanente), ma
	// se c'è deve essere un MAC.
	switch {
	case action == ActionSet:
		if _, err := macaddr.Parse(t.MAC); err != nil {
			return err
		}
	case t.MAC != "" && macaddr.Normalize(t.MAC) == "":
		return fmt.Errorf(lingua.T("%w: MAC di fabbrica %q", "%w: factory MAC %q", "%w: dirección MAC de fábrica %q"), ErrInvalidRequest, t.MAC)
	}
	return nil
}

// sanitizeForLog toglie dal nome i caratteri di controllo prima di scriverlo.
func sanitizeForLog(s string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

func persistSuffix(p bool) string {
	if p {
		return lingua.T(" (permanente)", " (permanent)", " (permanente)")
	}
	return lingua.T(" (temporaneo)", " (temporary)", " (temporal)")
}

func macEqual(a, b string) bool {
	na, nb := macaddr.Normalize(a), macaddr.Normalize(b)
	return na != "" && na == nb
}

// readCurrentMAC rilegge il MAC corrente di una scheda ripassando da netif, con
// qualche tentativo: subito dopo un restart dell'adattatore (Windows) o un
// down/up (Linux) la scheda può sparire per un istante dalla lista.
func readCurrentMAC(id string) (string, error) {
	var lastErr error
	for i := 0; i < 10; i++ {
		list, err := netif.List()
		if err != nil {
			lastErr = err
		} else {
			for _, it := range list {
				if strings.EqualFold(it.ID, id) {
					return it.CurrentMAC, nil
				}
			}
			lastErr = fmt.Errorf(lingua.T("scheda %q non più presente nell'elenco", "adapter %q is no longer in the list", "el adaptador %q ya no está en la lista"), id)
		}
		time.Sleep(400 * time.Millisecond)
	}
	return "", lastErr
}
