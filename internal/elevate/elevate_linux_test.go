// SPDX-License-Identifier: MIT

//go:build linux

package elevate

import "testing"

func TestEseguibileAppImage(t *testing.T) {
	t.Setenv("APPIMAGE", "/home/u/NetworkToolkit.AppImage")
	t.Setenv("APPDIR", "/tmp/.mount_Networ1")

	// dentro il montaggio dell'AppImage: si passa il file AppImage
	if got := Eseguibile("/tmp/.mount_Networ1/usr/bin/networktoolkit"); got != "/home/u/NetworkToolkit.AppImage" {
		t.Errorf("dentro l'AppImage: %q", got)
	}
	// binario normale lanciato da un'altra AppImage: la variabile è ereditata, non si usa
	if got := Eseguibile("/usr/local/bin/networktoolkit"); got != "/usr/local/bin/networktoolkit" {
		t.Errorf("fuori dall'AppImage: %q", got)
	}
	// un nome che comincia uguale ma è un'altra cartella
	if got := Eseguibile("/tmp/.mount_Networ12/x"); got != "/tmp/.mount_Networ12/x" {
		t.Errorf("cartella dal nome simile: %q", got)
	}
}
