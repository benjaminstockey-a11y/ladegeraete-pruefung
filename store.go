package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Ein gespeichertes Prüfprotokoll: Eingaben des Formulars, Zelle -> Text, Kreuz -> an/aus
type Protokoll struct {
	ID         string            `json:"id"`
	Titel      string            `json:"titel"`
	Zeit       int64             `json:"zeit"`                 // zuletzt geändert (ms)
	Uebergeben int64             `json:"uebergeben,omitempty"` // zuletzt an die Service-Mappe übergeben (ms)
	Werte      map[string]string `json:"werte"`
	Kreuze     map[string]bool   `json:"kreuze"`
	// Zeilen der Messgeräte-Tabelle: [[Fabrikat, Typ, Nr., Kalibrierung], …]
	Geraete [][]string `json:"geraete,omitempty"`
}

type Einstellungen struct {
	Name          string     `json:"name"`                  // Servicetechniker
	Messgeraete   [][]string `json:"messgeraete,omitempty"` // zuletzt verwendete Messgeräte
	Testversionen bool       `json:"testversionen,omitempty"`
}

type Speicher struct {
	mu    sync.Mutex
	Basis string
}

var idRe = regexp.MustCompile(`^[a-f0-9]{16}$`)

func SpeicherOeffnen(basis string) (*Speicher, error) {
	s := &Speicher{Basis: basis}
	if err := os.MkdirAll(s.ProtokollOrdner(), 0o755); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Speicher) ProtokollOrdner() string { return filepath.Join(s.Basis, "protokolle") }

func NeueID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Speicher) Speichern(p *Protokoll) error {
	if p.ID == "" {
		p.ID = NeueID()
	}
	if !idRe.MatchString(p.ID) {
		return errors.New("ungültige ID")
	}
	p.Zeit = time.Now().UnixMilli()
	p.Titel = ProtokollTitel(p)
	if p.Uebergeben == 0 {
		if alt, err := s.Laden(p.ID); err == nil {
			p.Uebergeben = alt.Uebergeben // Eingaben ändern nichts daran, wann zuletzt übergeben wurde
		}
	}
	b, err := json.MarshalIndent(p, "", " ")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tmp := filepath.Join(s.ProtokollOrdner(), p.ID+".tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.ProtokollOrdner(), p.ID+".json"))
}

func (s *Speicher) Laden(id string) (*Protokoll, error) {
	if !idRe.MatchString(id) {
		return nil, errors.New("ungültige ID")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(filepath.Join(s.ProtokollOrdner(), id+".json"))
	if err != nil {
		return nil, err
	}
	var p Protokoll
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Speicher) Loeschen(id string) error {
	if !idRe.MatchString(id) {
		return errors.New("ungültige ID")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.Remove(filepath.Join(s.ProtokollOrdner(), id+".json"))
}

func (s *Speicher) Liste() []Protokoll {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Protokoll
	files, _ := filepath.Glob(filepath.Join(s.ProtokollOrdner(), "*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var p Protokoll
		if json.Unmarshal(b, &p) == nil && idRe.MatchString(p.ID) {
			p.Werte, p.Kreuze, p.Geraete = nil, nil, nil
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Zeit > out[j].Zeit })
	return out
}

func (s *Speicher) EinstLaden() Einstellungen {
	var e Einstellungen
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, err := os.ReadFile(filepath.Join(s.Basis, "einstellungen.json")); err == nil {
		_ = json.Unmarshal(b, &e)
	}
	return e
}

func (s *Speicher) EinstSpeichern(e Einstellungen) error {
	b, _ := json.MarshalIndent(e, "", " ")
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.WriteFile(filepath.Join(s.Basis, "einstellungen.json"), b, 0o644)
}

// Titel in der Liste: Auftraggeber · Hersteller Typ · Fabr.-Nr. · Datum
func ProtokollTitel(p *Protokoll) string {
	w := p.Werte
	t := []string{}
	for _, z := range []string{"A5", "T11", "F12", "L12"} {
		if v := strings.TrimSpace(w[z]); v != "" {
			t = append(t, v)
		}
	}
	titel := strings.Join(t, " · ")
	if titel == "" {
		titel = "Prüfprotokoll"
	}
	if d := w["O3"]; d != "" {
		titel += " · " + d
	}
	return titel
}

func (s *Speicher) UebergabeVermerken(id string) {
	if p, err := s.Laden(id); err == nil {
		p.Uebergeben = time.Now().UnixMilli()
		if p.Zeit > p.Uebergeben {
			p.Uebergeben = p.Zeit
		}
		b, _ := json.MarshalIndent(p, "", " ")
		s.mu.Lock()
		_ = os.WriteFile(filepath.Join(s.ProtokollOrdner(), id+".json"), b, 0o644)
		s.mu.Unlock()
	}
}
