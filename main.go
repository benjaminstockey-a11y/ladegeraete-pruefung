package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func main() {
	portabel, warten := false, false
	for _, a := range os.Args[1:] {
		if a == "--portabel" {
			portabel = true
		}
		if a == "--nach-update" || a == "--warten" {
			warten = true
		}
	}
	AltesUpdateAufraeumen()
	daten := DatenOrdner()
	os.MkdirAll(daten, 0o755)
	urlDatei := filepath.Join(daten, "fenster.url")

	if runtime.GOOS == "windows" && !portabel && os.Getenv("LP_DATEN") == "" {
		if installieren() {
			return
		}
		SymbolAktualisieren()
	}

	einzel := EinzelInstanz()
	for i := 0; !einzel && warten && i < 30; i++ {
		time.Sleep(500 * time.Millisecond)
		einzel = EinzelInstanz()
	}
	if !einzel { // läuft schon: nur das Fenster wieder öffnen
		if b, err := os.ReadFile(urlDatei); err == nil {
			_, _ = FensterOeffnen(strings.TrimSpace(string(b)), daten)
		}
		return
	}

	sp, err := SpeicherOeffnen(daten)
	if err != nil {
		Meldung("Ladegeräte-Prüfung", "Der Datenordner kann nicht geöffnet werden:\n"+err.Error(), false)
		return
	}
	app := NeueApp(sp)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		Meldung("Ladegeräte-Prüfung", "Das Programm konnte nicht gestartet werden:\n"+err.Error(), false)
		return
	}
	url := fmt.Sprintf("http://%s/#t=%s", ln.Addr().String(), app.token)
	os.WriteFile(urlDatei, []byte(url), 0o600)
	srv := &http.Server{Handler: app.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)

	go func() {
		test := sp.EinstLaden().Testversionen
		UpdatePruefen(test)
		for {
			time.Sleep(4 * time.Hour)
			UpdatePruefen(sp.EinstLaden().Testversionen)
		}
	}()

	var fensterZu <-chan struct{}
	if os.Getenv("LP_KEIN_FENSTER") == "" {
		fensterZu, _ = FensterOeffnen(url, daten)
	} else {
		fmt.Println(url)
	}
	app.Ueberwachen(fensterZu)
}

// Das Programm endet, wenn das Fenster geschlossen wird (Ersatz: 5 Minuten ohne Lebenszeichen).
func (a *App) Ueberwachen(fensterZu <-chan struct{}) {
	frist := 5 * time.Minute
	if os.Getenv("LP_KEIN_FENSTER") != "" {
		frist = 365 * 24 * time.Hour
	}
	start := time.Now()
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-fensterZu:
			if time.Since(start) > 15*time.Second {
				time.Sleep(4 * time.Second)
				a.pingMu.Lock()
				letzter := a.letzterPing
				a.pingMu.Unlock()
				if time.Since(letzter) > 12*time.Second {
					a.Beenden(false)
					return
				}
			}
			fensterZu = nil
		case <-tick.C:
			a.pingMu.Lock()
			letzter := a.letzterPing
			a.pingMu.Unlock()
			if letzter.IsZero() {
				if time.Since(start) > 3*time.Minute {
					a.Beenden(false)
					return
				}
				continue
			}
			if time.Since(letzter) > frist {
				a.Beenden(false)
				return
			}
		}
	}
}

func (a *App) Beenden(neustart bool) {
	a.ende.Do(func() {
		if neustart {
			if exe, err := os.Executable(); err == nil {
				_ = NeuStarten(exe, "--nach-update")
			}
		}
		os.Exit(0)
	})
}

// Beim ersten Start: in den Benutzer-Programmordner kopieren und Verknüpfungen anlegen.
// true = installierte Version wurde gestartet, diese Instanz beendet sich.
func installieren() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	exe, _ = filepath.EvalSymlinks(exe)
	ziel := filepath.Join(InstallOrdner(), UpdateDatei)
	if strings.EqualFold(filepath.Clean(exe), filepath.Clean(ziel)) {
		return false
	}
	versionDatei := filepath.Join(InstallOrdner(), "version.txt")
	if _, err := os.Stat(ziel); err == nil {
		alt, _ := os.ReadFile(versionDatei)
		if !neuer(Version, strings.TrimSpace(string(alt))) {
			return NeuStarten(ziel) == nil
		}
		os.Remove(ziel + ".alt")
		if err := os.Rename(ziel, ziel+".alt"); err != nil {
			return NeuStarten(ziel) == nil
		}
		if err := dateiKopieren(exe, ziel); err != nil {
			os.Rename(ziel+".alt", ziel)
			return NeuStarten(ziel) == nil
		}
		os.WriteFile(versionDatei, []byte(Version), 0o644)
		_ = Verknuepfungen(ziel)
		return NeuStarten(ziel, "--warten") == nil
	}
	if !Meldung("Ladegeräte-Prüfung", "Ladegeräte-Prüfung jetzt installieren?\n\nDas Programm wird für deinen Benutzer eingerichtet, mit Verknüpfung auf dem Desktop und im Startmenü. Updates kommen danach automatisch.\n\n(Nein = nur dieses Mal so starten)", true) {
		return false
	}
	if err := os.MkdirAll(InstallOrdner(), 0o755); err != nil {
		Meldung("Ladegeräte-Prüfung", "Installation nicht möglich:\n"+err.Error(), false)
		return false
	}
	if err := dateiKopieren(exe, ziel); err != nil {
		Meldung("Ladegeräte-Prüfung", "Installation nicht möglich:\n"+err.Error(), false)
		return false
	}
	os.WriteFile(versionDatei, []byte(Version), 0o644)
	_ = Verknuepfungen(ziel)
	return NeuStarten(ziel, "--warten") == nil
}
