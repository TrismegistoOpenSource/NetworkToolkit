// SPDX-License-Identifier: MIT

//go:build windows

package elevate

import (
	"fmt"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"networktoolkit/internal/lingua"
)

// platformElevate rilancia l'helper con il verbo "runas": Windows mostra il
// prompt UAC. Con SEE_MASK_NOCLOSEPROCESS otteniamo l'handle del processo
// elevato e ne aspettiamo la fine, così alla lettura il file di uscita è già
// stato scritto.
//
// ShellExecuteExW non è esposto da x/sys/windows: lo si dichiara qui su
// shell32. Il binario gira nel sottosistema GUI, ma in modo helper non apre
// finestre (main.go dirotta prima di avviare la UI), e nShow=SW_HIDE evita
// qualunque lampo di finestra.
func platformElevate(exe, b64, outPath string, attesa time.Duration) error {
	const (
		seeMaskNoCloseProcess = 0x00000040
		swHide                = 0
	)

	verb, _ := windows.UTF16PtrFromString(elevateVerb)
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	params := HelperArg + " " + b64 + ` "` + outPath + `"`
	paramsPtr, err := windows.UTF16PtrFromString(params)
	if err != nil {
		return err
	}

	info := shellExecuteInfo{
		fMask:        seeMaskNoCloseProcess,
		lpVerb:       verb,
		lpFile:       file,
		lpParameters: paramsPtr,
		nShow:        swHide,
	}
	info.cbSize = uint32(unsafe.Sizeof(info))

	if err := shellExecuteEx(&info); err != nil {
		if err == windows.ERROR_CANCELLED {
			return ErrCanceled
		}
		return fmt.Errorf(lingua.T("elevazione UAC fallita: %w", "UAC elevation failed: %w", "la elevación UAC falló: %w"), err)
	}
	if info.hProcess == 0 {
		return fmt.Errorf("%s", lingua.T("processo elevato non avviato", "elevated process not started", "el proceso elevado no se inició"))
	}
	defer windows.CloseHandle(info.hProcess)

	// Il prompt UAC è già stato risolto: l'helper deve finire entro «attesa» (il riavvio di ogni scheda ha 60 s).
	ev, err := windows.WaitForSingleObject(info.hProcess, uint32(attesa/time.Millisecond))
	if err != nil {
		return err
	}
	if ev == uint32(windows.WAIT_TIMEOUT) {
		return fmt.Errorf(lingua.T("l'operazione elevata non è finita in %v", "the elevated operation did not finish within %v", "la operación elevada no terminó en %v"), attesa)
	}
	return nil
}

// elevateVerb è "runas" (prompt UAC). Solo i test lo cambiano in "open", per
// provare tutto il resto del giro senza il prompt.
var elevateVerb = "runas"

type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         uintptr
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     windows.Handle
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    windows.Handle
	dwHotKey     uint32
	hIcon        windows.Handle // union hIcon/hMonitor
	hProcess     windows.Handle
}

var (
	modshell32       = windows.NewLazySystemDLL("shell32.dll")
	procShellExecute = modshell32.NewProc("ShellExecuteExW")
)

func shellExecuteEx(info *shellExecuteInfo) error {
	r, _, e := procShellExecute.Call(uintptr(unsafe.Pointer(info)))
	if r == 0 {
		// ShellExecuteExW ritorna FALSE: e porta il vero GetLastError.
		if errno, ok := e.(windows.Errno); ok && errno != 0 {
			return errno
		}
		return fmt.Errorf("%s", lingua.T("ShellExecuteExW ha restituito FALSE", "ShellExecuteExW returned FALSE", "ShellExecuteExW devolvió FALSE"))
	}
	return nil
}

// scriviEsito scrive il risultato nel file creato dalla GUI, senza crearlo. Da elevato non ci si fida del percorso: il file
// si apre SENZA seguire i collegamenti (FILE_FLAG_OPEN_REPARSE_POINT) e si accetta solo un file normale, vuoto e con un solo nome.
func scriviEsito(path string, data []byte) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_WRITE, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(h), path)
	defer f.Close()
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 ||
		info.NumberOfLinks != 1 || info.FileSizeHigh != 0 || info.FileSizeLow != 0 {
		return fmt.Errorf("%s", lingua.T("file di uscita non valido", "invalid output file", "archivo de salida no válido"))
	}
	_, err = f.Write(data)
	return err
}

// Eseguibile dà il file che parte con i privilegi: qui è lo stesso eseguibile.
func Eseguibile(exe string) string { return exe }
