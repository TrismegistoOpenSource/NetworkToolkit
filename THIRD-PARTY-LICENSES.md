# Componenti di terze parti

NetworkToolkit è distribuito sotto [licenza MIT](LICENSE). Contiene e ridistribuisce
i componenti elencati qui sotto, ciascuno sotto la propria licenza. Tutte le
licenze sono permissive (MIT / BSD / ISC / Apache-2.0 / Unlicense), compatibili con la MIT e
ne permettono la redistribuzione. Unica eccezione: libfuse (LGPL-2.1), dentro il
runtime dell'AppImage Linux, che è un programma separato (voce «Solo nel
pacchetto Linux»).

I testi completi sono nella cartella [`licenses/`](licenses/). Viaggiano anche
**dentro il programma**: un clic sul numero di versione (su macOS: menu
«Informazioni su NetworkToolkit e licenze…») apre la finestra delle licenze,
con il testo di ogni componente: la licenza MIT, questo elenco e il testo di
**ogni modulo Go** compilato nel binario (con le licenze annidate). Li
raccoglie `scripts/raccogli-licenze.sh` a ogni build, partendo da `go.mod`;
non c'è una cartella di licenze accanto al programma.

> **Nessun runtime proprietario.** L'interfaccia gira nel browser **già
> presente nel sistema operativo** (WebKit su macOS, WebView2 su Windows,
> WebKitGTK su Linux): non viene ridistribuito con l'app. Il cambio del MAC usa
> le API/strumenti nativi dell'OS (`ifconfig`/`networksetup` su macOS, netlink
> su Linux, registro + IP Helper API su Windows): nessun binario esterno viene
> scaricato o impacchettato.

## Runtime

| Componente | Licenza | Uso | Copyright / origine |
|---|---|---|---|
| [Wails v2](https://wails.io) (`github.com/wailsapp/wails/v2`) | MIT ([testo](licenses/MIT-wails.txt)) | shell dell'app: finestra webview, binding Go↔frontend, dialoghi | © Lea Anthony e contributori |
| Libreria standard di Go | BSD-3-Clause ([testo](licenses/BSD-3-Clause-Go.txt)) | rete, crypto/rand, embed | © The Go Authors |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | BSD-3-Clause ([testo](licenses/BSD-3-Clause-Go.txt)) | registro Windows, IP Helper API, ShellExecute, syscall | © The Go Authors |

## Solo Linux

| Componente | Licenza | Uso | Copyright / origine |
|---|---|---|---|
| [vishvananda/netlink](https://github.com/vishvananda/netlink) | Apache-2.0 ([testo](licenses/Apache-2.0-netlink.txt)) | cambio MAC e lettura schede via netlink (puro Go, nessun cgo) | © Vishvananda Ishaya, Docker, Inc. e contributori |
| [vishvananda/netns](https://github.com/vishvananda/netns) (dipendenza di netlink) | Apache-2.0 ([testo](licenses/Apache-2.0-netlink.txt)) | gestione namespace di rete | © Vishvananda Ishaya e contributori |

Wails tira dentro ulteriori moduli Go sotto MIT/BSD (l'insieme transitivo del
suo `go.mod`, su Windows per esempio go-webview2, go-ole e go-toast); i
testi delle rispettive licenze viaggiano dentro il programma.

## Solo nel pacchetto Linux

| Componente | Licenza | Uso |
|---|---|---|
| [Runtime di AppImage](https://github.com/AppImage/type2-runtime), con musl, libfuse, squashfuse, Zstandard e zlib collegate staticamente | MIT, LGPL-2.1 (libfuse), BSD, zlib | programma separato che apre l'AppImage; indirizzi del sorgente e testi: `licenses/appimage-runtime.txt` |

## Codice di altri autori dentro i moduli (licenze annidate)

Alcuni moduli contengono, in una sottocartella, pacchetti di altri autori con
una licenza propria. Finiscono nel binario, quindi i loro testi viaggiano con
il programma (li raccoglie
`scripts/raccogli-licenze.sh`, e `scripts/verifica-pacchetto.sh` controlla che
ci siano nel binario):

| Pacchetto | Licenza | Copyright | Dove finisce |
|---|---|---|---|
| `wails/v2/internal/frontend/desktop/windows/winc` | MIT | © 2019 winc Authors | solo Windows |
| `wails/v2/internal/go-common-file-dialog` | MIT | © 2019 Harry Phillips | solo Windows |
| `go-webview2/webviewloader` | ISC | © 2020 John Chadwick, © 2022 Wails Project Developers | solo Windows |
| `wails/v2/internal/typescriptify` | Apache-2.0 | © 2015 Tomo Krajina | tutti i sistemi |

## Strumenti di sistema invocati (non ridistribuiti)

NetworkToolkit chiama strumenti già presenti nell'OS, senza impacchettarli:

- **macOS**: `ifconfig`, `networksetup`, `launchctl`, `osascript`, `netstat` — parte di macOS.
- **Linux**: `pkexec` (polkit), e opzionalmente `nmcli` (NetworkManager) o
  `udevadm` (systemd) per la persistenza — parte della distribuzione. Per i
  toolkit VPN: `systemctl`, `tailscale`, `openvpn` e `curl`, solo se già
  installati dall'utente.
- **Windows**: `powershell` (Restart-NetAdapter) — parte di Windows.

Nessuno di questi viene distribuito con l'app.
