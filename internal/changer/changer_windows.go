// SPDX-License-Identifier: MIT

//go:build windows

package changer

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"networktoolkit/internal/lingua"
	"networktoolkit/internal/macaddr"
)

// Caps: su Windows il MAC si cambia scrivendo il valore di registro
// NetworkAddress, che è di per sé PERMANENTE (sopravvive al riavvio). Non
// esiste un equivalente "solo per questa sessione", quindi il cambio temporaneo
// non è offerto.
func Caps() Capabilities {
	return Capabilities{OS: "windows", CanTemporary: false, CanPermanent: true}
}

// La classe {4d36e972-...} raccoglie tutte le schede di rete. Ogni scheda è una
// sottochiave 0000, 0001, ... il cui valore NetCfgInstanceId è il GUID
// dell'interfaccia: è la chiave di join autorevole con l'ID che arriva dalla
// GUI (AdapterName di GetAdaptersAddresses).
const classPath = `SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}`

func platformSet(t Target, _ bool, log *logbuf) error {
	// Il flag persistent è ignorato di proposito: su Windows la scrittura del
	// registro è comunque permanente (vedi Caps).
	hex, err := macaddr.Hex12(t.MAC)
	if err != nil {
		return err
	}
	if macaddr.IsLocallyAdministered(t.MAC) {
		log.add("%s", lingua.T("  MAC locally-administered: accettato dai driver Wi-Fi/Intel (secondo nibble 2/6/A/E)", "  locally-administered MAC: accepted by Wi-Fi/Intel drivers (second digit 2/6/A/E)", "  dirección MAC administrada localmente: aceptada por los controladores Wi-Fi/Intel (segundo dígito 2/6/A/E)"))
	} else {
		log.add("%s", lingua.T("  NOTA: MAC non locally-administered — alcune schede Wi-Fi lo ignorano in silenzio", "  NOTE: MAC not locally-administered — some Wi-Fi adapters silently ignore it", "  NOTA: dirección MAC no administrada localmente — algunos adaptadores Wi-Fi la ignoran en silencio"))
	}

	subkey, err := findSubkeyByGUID(t.ID)
	if err != nil {
		return err
	}
	if err := writeNetworkAddress(subkey, hex, log); err != nil {
		return err
	}
	return restartAdapter(t.ID, log)
}

func platformReset(t Target, log *logbuf) error {
	subkey, err := findSubkeyByGUID(t.ID)
	if err != nil {
		return err
	}
	if err := deleteNetworkAddress(subkey, log); err != nil {
		return err
	}
	return restartAdapter(t.ID, log)
}

func findSubkeyByGUID(guid string) (string, error) {
	base, err := registry.OpenKey(registry.LOCAL_MACHINE, classPath, registry.READ)
	if err != nil {
		return "", fmt.Errorf(lingua.T("%w: apertura chiave di classe (%v)", "%w: opening class key (%v)", "%w: apertura de la clave de clase (%v)"), ErrPermission, err)
	}
	defer base.Close()
	names, err := base.ReadSubKeyNames(-1)
	if err != nil {
		return "", err
	}
	for _, n := range names {
		sk, err := registry.OpenKey(registry.LOCAL_MACHINE, classPath+`\`+n, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		id, _, _ := sk.GetStringValue("NetCfgInstanceId")
		sk.Close()
		if strings.EqualFold(id, guid) {
			return n, nil
		}
	}
	return "", fmt.Errorf(lingua.T("%w: nessuna sottochiave di registro per la scheda %s", "%w: no registry subkey for adapter %s", "%w: ninguna subclave de registro para el adaptador %s"), ErrNotSupported, guid)
}

func writeNetworkAddress(subkey, hex12 string, log *logbuf) error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, classPath+`\`+subkey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf(lingua.T("%w: scrittura NetworkAddress (%v)", "%w: writing NetworkAddress (%v)", "%w: escritura de NetworkAddress (%v)"), ErrPermission, err)
	}
	defer k.Close()
	if err := k.SetStringValue("NetworkAddress", hex12); err != nil {
		return err
	}
	log.add(lingua.T(`  registro: NetworkAddress = %s (sottochiave %s)`, `  registry: NetworkAddress = %s (subkey %s)`, `  registro: NetworkAddress = %s (subclave %s)`), hex12, subkey)
	return nil
}

func deleteNetworkAddress(subkey string, log *logbuf) error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, classPath+`\`+subkey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf(lingua.T("%w: accesso NetworkAddress (%v)", "%w: accessing NetworkAddress (%v)", "%w: acceso a NetworkAddress (%v)"), ErrPermission, err)
	}
	defer k.Close()
	if err := k.DeleteValue("NetworkAddress"); err != nil && err != registry.ErrNotExist {
		return err
	}
	log.add(lingua.T("  registro: NetworkAddress rimosso (sottochiave %s) → torna il MAC di fabbrica", "  registry: NetworkAddress removed (subkey %s) → the factory MAC is back", "  registro: NetworkAddress eliminado (subclave %s) → vuelve la dirección MAC de fábrica"), subkey)
	return nil
}

// powershellTimeout: se Restart-NetAdapter si blocca, la GUI (che tiene il blocco delle operazioni) non deve restare appesa.
const powershellTimeout = 60 * time.Second

// restartAdapter riavvia la scheda perché Windows rilegga NetworkAddress.
// Disable-NetAdapter è asincrona: Restart-NetAdapter fa da sé disable+enable
// aspettando il completamento. Si individua la scheda per InterfaceGuid, che
// coincide con l'ID che usiamo ovunque.
func restartAdapter(guid string, log *logbuf) error {
	ps := fmt.Sprintf(
		`$a = Get-NetAdapter -IncludeHidden | Where-Object { $_.InterfaceGuid -eq '%s' }; `+
			`if (-not $a) { Write-Error '%s'; exit 1 }; `+
			`Restart-NetAdapter -Name $a.Name -Confirm:$false`, guid, lingua.T("scheda non trovata", "adapter not found", "adaptador no encontrado"))
	ctx, stop := context.WithTimeout(context.Background(), powershellTimeout)
	defer stop()
	out, err := powershell(ctx, ps).CombinedOutput()
	trimmed := strings.TrimSpace(string(out))
	if ctx.Err() != nil {
		return fmt.Errorf(lingua.T("%w: riavvio scheda scaduto dopo %v", "%w: adapter restart timed out after %v", "%w: el reinicio del adaptador agotó el tiempo tras %v"), ErrDriverRejected, powershellTimeout)
	}
	if err != nil {
		return fmt.Errorf(lingua.T("%w: riavvio scheda fallito (%v) %s", "%w: adapter restart failed (%v) %s", "%w: el reinicio del adaptador falló (%v) %s"), ErrDriverRejected, err, trimmed)
	}
	log.add("%s", lingua.T("  scheda riavviata (Restart-NetAdapter)", "  adapter restarted (Restart-NetAdapter)", "  adaptador reiniciado (Restart-NetAdapter)"))
	return nil
}

// powershell prepara il comando senza finestra di console. L'helper è l'exe
// di Wails, un programma GUI senza console: senza CREATE_NO_WINDOW powershell
// se ne aprirebbe una, una finestra nera per tutto il riavvio della scheda.
func powershell(ctx context.Context, script string) *exec.Cmd {
	// Percorso fisso e moduli solo di sistema: da amministratore non si carica niente dalle cartelle dell'utente.
	exe, moduli := "powershell", ""
	if root := os.Getenv("SystemRoot"); root != "" {
		dir := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0")
		exe, moduli = filepath.Join(dir, "powershell.exe"), filepath.Join(dir, "Modules")
	}
	cmd := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-Command", script)
	if moduli != "" {
		cmd.Env = append(os.Environ(), "PSModulePath="+moduli)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd
}
