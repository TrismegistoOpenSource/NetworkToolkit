// SPDX-License-Identifier: MIT

// NetworkToolkit — cassetta degli attrezzi di rete. Primo strumento: cambio del
// MAC address della scheda di rete. Layout Aurora: menù dei toolkit a sinistra,
// interfaccia dello strumento a destra.
package main

import (
	"embed"
	"io/fs"
	"os"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"

	"networktoolkit/internal/elevate"
	"networktoolkit/internal/licenze"
	"networktoolkit/internal/lingua"
)

//go:embed all:frontend/dist
var assets embed.FS

// I testi delle licenze (raccolti a ogni build in internal/licenze/testi/raccolta) viaggiano dentro l'eseguibile.
//
//go:embed all:internal/licenze/testi
var testiLicenze embed.FS

// usaLicenzeIncorporate passa al pacchetto licenze i testi incorporati (percorso → testo).
func usaLicenzeIncorporate() {
	m := map[string]string{}
	_ = fs.WalkDir(testiLicenze, "internal/licenze", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if b, e := testiLicenze.ReadFile(p); e == nil {
				m[strings.TrimPrefix(p, "internal/licenze/")] = string(b)
			}
		}
		return nil
	})
	licenze.Usa(m)
}

// menuMac: su macOS la voce «Informazioni su NetworkToolkit» del menu dell'app apre la finestra delle licenze dentro il programma (il riquadro
// di sistema non può elencarle). Su Windows e Linux non c'è menu: la finestra si apre con il clic sul numero di versione.
// shortcut: il testo del menu si legge all'avvio, una lingua cambiata dopo si vede al riavvio.
func menuMac(app *App) *menu.Menu {
	if runtime.GOOS != "darwin" {
		return nil
	}
	m := menu.NewMenu()
	m.Append(menu.SubMenu("NetworkToolkit", menu.NewMenuFromItems(
		menu.Text(tr("Informazioni su NetworkToolkit e licenze…", "About NetworkToolkit and licenses…", "Acerca de NetworkToolkit y licencias…"), nil, func(_ *menu.CallbackData) {
			if app.ctx != nil {
				wr.EventsEmit(app.ctx, "apri-licenze")
			}
		}),
		menu.Separator(),
		menu.Text(tr("Nascondi NetworkToolkit", "Hide NetworkToolkit", "Ocultar NetworkToolkit"), keys.CmdOrCtrl("h"), func(_ *menu.CallbackData) { wr.Hide(app.ctx) }),
		menu.Separator(),
		menu.Text(tr("Esci da NetworkToolkit", "Quit NetworkToolkit", "Salir de NetworkToolkit"), keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) { wr.Quit(app.ctx) }),
	)))
	m.Append(menu.EditMenu())
	m.Append(menu.WindowMenu())
	return m
}

func main() {
	// Modo helper: lo stesso binario, rilanciato con privilegi di
	// amministratore per applicare i cambi di MAC (la GUI resta non
	// privilegiata). Va intercettato PRIMA di avviare Wails, così l'helper non
	// apre alcuna finestra.
	if elevate.IsHelperInvocation(os.Args) {
		os.Exit(elevate.RunHelper(os.Args))
	}
	// Modo speedtest headless: nessun privilegio, va intercettato allo stesso
	// modo prima di avviare Wails (vedi cmd_speedtest.go).
	if IsSpeedtestInvocation(os.Args) {
		os.Exit(RunSpeedtestHeadless())
	}

	lingua.Imposta(leggiLingua())
	usaLicenzeIncorporate()
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "NetworkToolkit",
		Width:     1040,
		Height:    720,
		MinWidth:  920,
		MinHeight: 620,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 14, G: 16, B: 22, A: 255},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		Menu:    menuMac(app),
		Windows: windowsOptions(),
		Linux: &linux.Options{
			Icon: windowIcon(appIcon), // ridotta: vedi icon_linux.go
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarHiddenInset(),
			About: &mac.AboutInfo{
				Title:   "NetworkToolkit " + Version,
				Message: tr("Cassetta degli attrezzi di rete", "Network toolbox", "Caja de herramientas de red") + "\n© 2026 Trismegisto Open Source — MIT",
			},
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
