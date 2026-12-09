package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"sync"
	"time"
)

//go:embed web
var webDateien embed.FS

type App struct {
	sp          *Speicher
	token       string
	pingMu      sync.Mutex
	letzterPing time.Time
	ende        sync.Once
}

func NeueApp(sp *Speicher) *App {
	b := make([]byte, 16)
	rand.Read(b)
	return &App{sp: sp, token: hex.EncodeToString(b)}
}

func schreibe(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func fehler(w http.ResponseWriter, msg string) {
	schreibe(w, map[string]any{"ok": false, "error": msg})
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webDateien, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	api := func(pfad string, h func(http.ResponseWriter, *http.Request)) {
		mux.HandleFunc(pfad, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Token") != a.token {
				http.Error(w, "nicht erlaubt", http.StatusForbidden)
				return
			}
			h(w, r)
		})
	}
	api("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		a.pingMu.Lock()
		a.letzterPing = time.Now()
		a.pingMu.Unlock()
		schreibe(w, map[string]any{"ok": true})
	})
	api("/api/info", func(w http.ResponseWriter, r *http.Request) {
		e := a.sp.EinstLaden()
		schreibe(w, map[string]any{"ok": true, "version": Version, "einst": e, "benutzer": BenutzerName(), "update": AktuellesUpdate(), "ausgabe": AusgabeOrdner()})
	})
	api("/api/einstellungen", func(w http.ResponseWriter, r *http.Request) {
		var e Einstellungen
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&e) != nil {
			fehler(w, "Ungültige Anfrage.")
			return
		}
		if err := a.sp.EinstSpeichern(e); err != nil {
			fehler(w, err.Error())
			return
		}
		schreibe(w, map[string]any{"ok": true})
	})
	api("/api/liste", func(w http.ResponseWriter, r *http.Request) {
		schreibe(w, map[string]any{"ok": true, "liste": a.sp.Liste()})
	})
	api("/api/laden", func(w http.ResponseWriter, r *http.Request) {
		p, err := a.sp.Laden(r.URL.Query().Get("id"))
		if err != nil {
			fehler(w, "Protokoll nicht gefunden.")
			return
		}
		schreibe(w, map[string]any{"ok": true, "protokoll": p})
	})
	api("/api/speichern", func(w http.ResponseWriter, r *http.Request) {
		var p Protokoll
		if json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&p) != nil {
			fehler(w, "Ungültige Anfrage.")
			return
		}
		if err := a.sp.Speichern(&p); err != nil {
			fehler(w, err.Error())
			return
		}
		schreibe(w, map[string]any{"ok": true, "id": p.ID, "titel": p.Titel})
	})
	api("/api/loeschen", func(w http.ResponseWriter, r *http.Request) {
		if err := a.sp.Loeschen(r.URL.Query().Get("id")); err != nil {
			fehler(w, err.Error())
			return
		}
		schreibe(w, map[string]any{"ok": true})
	})
	api("/api/ausgabe", func(w http.ResponseWriter, r *http.Request) {
		var an AusgabeAnfrage
		if json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&an) != nil {
			fehler(w, "Ungültige Anfrage.")
			return
		}
		if !an.PDF && !an.XLSX && !an.Drucken {
			fehler(w, "Bitte PDF, Excel oder Drucken wählen.")
			return
		}
		erg, err := Ausgeben(&an)
		if err != nil {
			fehler(w, err.Error())
			return
		}
		if erg.PDF != "" && r.URL.Query().Get("oeffnen") == "1" {
			_ = Oeffnen(erg.PDF)
		}
		schreibe(w, map[string]any{"ok": true, "pdf": erg.PDF, "xlsx": erg.XLSX})
	})
	api("/api/zeigen", func(w http.ResponseWriter, r *http.Request) {
		var d struct{ Pfad string }
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&d) != nil || !imAusgabeOrdner(d.Pfad) {
			fehler(w, "Ungültiger Pfad.")
			return
		}
		_ = OrdnerZeigen(d.Pfad)
		schreibe(w, map[string]any{"ok": true})
	})
	api("/api/update-pruefen", func(w http.ResponseWriter, r *http.Request) {
		schreibe(w, map[string]any{"ok": true, "update": UpdatePruefen(a.sp.EinstLaden().Testversionen)})
	})
	api("/api/update-installieren", func(w http.ResponseWriter, r *http.Request) {
		if err := UpdateInstallieren(); err != nil {
			fehler(w, err.Error())
			return
		}
		schreibe(w, map[string]any{"ok": true})
		go func() { time.Sleep(600 * time.Millisecond); a.Beenden(true) }()
	})
	return mux
}
