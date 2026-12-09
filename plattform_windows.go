//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procMessageBoxW  = user32.NewProc("MessageBoxW")
	procCreateMutexW = kernel32.NewProc("CreateMutexW")
)

func Meldung(titel, text string, frage bool) bool {
	t, _ := syscall.UTF16PtrFromString(titel)
	m, _ := syscall.UTF16PtrFromString(text)
	flags := uintptr(0x40 | 0x10000 | 0x40000)
	if frage {
		flags = 0x4 | 0x20 | 0x10000 | 0x40000
	}
	r, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags)
	return r == 6 || (!frage && r == 1)
}

// Nur eine Instanz je Benutzer
func EinzelInstanz() bool {
	n, _ := syscall.UTF16PtrFromString("Local\\LadegeraetePruefung-" + BenutzerName())
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(n)))
	if err == syscall.Errno(183) {
		syscall.CloseHandle(syscall.Handle(h))
		return false
	}
	return true
}

func versteckt(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

func edgePfad() string {
	for _, p := range []string{
		os.Getenv("ProgramFiles(x86)") + `\Microsoft\Edge\Application\msedge.exe`,
		os.Getenv("ProgramFiles") + `\Microsoft\Edge\Application\msedge.exe`,
		os.Getenv("LOCALAPPDATA") + `\Microsoft\Edge\Application\msedge.exe`,
		os.Getenv("ProgramFiles") + `\Google\Chrome\Application\chrome.exe`,
		os.Getenv("ProgramFiles(x86)") + `\Google\Chrome\Application\chrome.exe`,
		os.Getenv("LOCALAPPDATA") + `\Google\Chrome\Application\chrome.exe`,
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// Oberfläche als eigenes App-Fenster (Edge im App-Modus); der Kanal schließt sich, wenn das Fenster zu ist.
func FensterOeffnen(url string, datenOrdner string) (<-chan struct{}, error) {
	if e := edgePfad(); e != "" {
		profil := filepath.Join(datenOrdner, "Fenster")
		cmd := exec.Command(e, "--app="+url, "--user-data-dir="+profil, "--no-first-run",
			"--no-default-browser-check", "--disable-features=Translate", "--start-maximized",
			"--disable-background-timer-throttling", "--disable-renderer-backgrounding",
			"--disable-backgrounding-occluded-windows", "--disable-background-mode")
		if err := cmd.Start(); err == nil {
			zu := make(chan struct{})
			go func() { cmd.Wait(); close(zu) }()
			return zu, nil
		}
	}
	return nil, exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func Oeffnen(pfad string) error {
	return versteckt(exec.Command("rundll32", "url.dll,FileProtocolHandler", pfad)).Start()
}

func OrdnerZeigen(pfad string) error {
	return exec.Command("explorer.exe", "/select,"+pfad).Start()
}

func InstallOrdner() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Ladegeraete-Pruefung")
}

const verknuepfungSkript = `$sh = New-Object -ComObject WScript.Shell
foreach ($n in 'Desktop','Programs') {
  $p = $sh.SpecialFolders.Item($n); if (-not $p) { continue }
  $l = $sh.CreateShortcut((Join-Path $p 'Ladegeräte-Prüfung.lnk'))
  $l.TargetPath = $env:LP_EXE; $l.WorkingDirectory = Split-Path $env:LP_EXE
  $l.IconLocation = $env:LP_ICO + ',0'; $l.Description = 'Ladegeräte-Prüfung – Prüfprotokoll elektr. Geräte'
  $l.Save()
}`

func Verknuepfungen(exe string) error {
	symbol := exe
	if ico, err := webDateien.ReadFile("web/Ladegeraete.ico"); err == nil {
		ordner := filepath.Dir(exe)
		pfad := filepath.Join(ordner, "symbol-"+Version+".ico")
		if os.WriteFile(pfad, ico, 0o644) == nil {
			symbol = pfad
			files, _ := filepath.Glob(filepath.Join(ordner, "symbol-*.ico"))
			for _, f := range files {
				if f != pfad {
					os.Remove(f)
				}
			}
		}
	}
	defer syscall.NewLazyDLL("shell32.dll").NewProc("SHChangeNotify").Call(0x08000000, 0, 0, 0)
	cmd := versteckt(exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", verknuepfungSkript))
	cmd.Env = append(os.Environ(), "LP_EXE="+exe, "LP_ICO="+symbol)
	return cmd.Run()
}

func NeuStarten(exe string, args ...string) error { return exec.Command(exe, args...).Start() }

// Bei jedem Start der installierten Version: Verknüpfungen und Symbol auffrischen.
func SymbolAktualisieren() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "symbol-"+Version+".ico")); err == nil {
		return
	}
	_ = Verknuepfungen(exe)
}
