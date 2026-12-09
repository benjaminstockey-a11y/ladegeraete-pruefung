package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var zelleRe = regexp.MustCompile(`^[A-Z]{1,3}[0-9]{1,4}$`)
var kreuzRe = regexp.MustCompile(`^Check Box [0-9]{1,3}$`)

// Messgeräte-Tabelle des Formulars: Zeilen 51–53, Spalten H (Fabrikat), N (Typ), R (Nr.), Y (Kalibrierung)
var geraeteSpalten = []string{"H", "N", "R", "Y"}
var geraeteZeilen = []int{51, 52, 53}

// Übergabe an die Service-Mappe: eine Datei je Protokoll in %APPDATA%\Ladegeraete-Pruefung\uebergabe.
// Die Schlüssel sind dieselben wie in der Service-Mappe (Zelle -> Text, „#Check Box n“ -> an/aus),
// so lässt sich der Entwurf dort 1:1 ins Formular „Prüfung elektr. Geräte“ übernehmen.
type Uebergabe struct {
	Format   string         `json:"format"` // „LPE1“
	Formular string         `json:"formular"`
	ID       string         `json:"id"`
	Titel    string         `json:"titel"`
	Zeit     int64          `json:"zeit"`
	Von      string         `json:"von"`
	Werte    map[string]any `json:"werte"`
}

func UebergabeOrdner() string { return filepath.Join(DatenOrdner(), "uebergabe") }

func uebergabeBauen(p *Protokoll, von string) (*Uebergabe, error) {
	werte := map[string]any{}
	for k, v := range p.Werte {
		if !zelleRe.MatchString(k) {
			return nil, errors.New("Ungültige Zelle: " + k)
		}
		if strings.TrimSpace(v) != "" {
			werte[k] = strings.TrimSpace(v)
		}
	}
	for i, zeile := range p.Geraete {
		if i >= len(geraeteZeilen) {
			break
		}
		for j, v := range zeile {
			if j < len(geraeteSpalten) && strings.TrimSpace(v) != "" {
				werte[geraeteSpalten[j]+itoa(geraeteZeilen[i])] = strings.TrimSpace(v)
			}
		}
	}
	for k, v := range p.Kreuze {
		if !kreuzRe.MatchString(k) {
			return nil, errors.New("Ungültiges Kästchen: " + k)
		}
		werte["#"+k] = v
	}
	return &Uebergabe{Format: "LPE1", Formular: "pruefung", ID: p.ID, Titel: ProtokollTitel(p), Zeit: time.Now().UnixMilli(), Von: von, Werte: werte}, nil
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// Schreibt den Entwurf; dasselbe Protokoll ersetzt seine frühere Übergabe.
func Uebergeben(p *Protokoll, von string) (string, error) {
	u, err := uebergabeBauen(p, von)
	if err != nil {
		return "", err
	}
	if p.ID == "" {
		return "", errors.New("Protokoll ist noch nicht gespeichert.")
	}
	if err := os.MkdirAll(UebergabeOrdner(), 0o755); err != nil {
		return "", err
	}
	b, _ := json.MarshalIndent(u, "", " ")
	pfad := filepath.Join(UebergabeOrdner(), p.ID+".json")
	tmp := pfad + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, pfad); err != nil {
		return "", err
	}
	// Kontrolle: Datei wieder einlesen – nur dann gilt die Übergabe als geklappt
	var kontrolle Uebergabe
	if g, err := os.ReadFile(pfad); err != nil || json.Unmarshal(g, &kontrolle) != nil || kontrolle.ID != p.ID || len(kontrolle.Werte) != len(u.Werte) {
		return "", errors.New("Die Übergabe-Datei konnte nicht sicher geschrieben werden.")
	}
	return pfad, nil
}
