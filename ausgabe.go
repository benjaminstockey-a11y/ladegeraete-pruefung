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

const blattName = "Prüfung elektr. Geräte"

// Messgeräte-Tabelle der Vorlage: Zeilen 51–53, Spalten H (Fabrikat), N (Typ), R (Nr.), Y (Kalibrierung)
var geraeteSpalten = []string{"H", "N", "R", "Y"}
var geraeteZeilen = []int{51, 52, 53}

type AusgabeAnfrage struct {
	Protokoll
	PDF     bool `json:"pdf"`
	XLSX    bool `json:"xlsx"`
	Drucken bool `json:"drucken"`
}

type AusgabeErgebnis struct {
	PDF  string `json:"pdf,omitempty"`
	XLSX string `json:"xlsx,omitempty"`
}

// Werte + Messgeräte zu einer Zellenliste zusammenführen
func zellenWerte(p *Protokoll) (map[string]string, map[string]bool, error) {
	werte := map[string]string{}
	for k, v := range p.Werte {
		if !zelleRe.MatchString(k) {
			return nil, nil, errors.New("Ungültige Zelle: " + k)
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
	kreuze := map[string]bool{}
	for k, v := range p.Kreuze {
		if !kreuzRe.MatchString(k) {
			return nil, nil, errors.New("Ungültiges Kästchen: " + k)
		}
		kreuze[k] = v
	}
	return werte, kreuze, nil
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// Dateiname ohne Endung: „Auftraggeber Fabr.-Nr. Datum“
func ausgabeName(p *Protokoll) string {
	t := []string{}
	for _, z := range []string{"A5", "L12", "O3"} {
		if v := strings.TrimSpace(p.Werte[z]); v != "" {
			t = append(t, v)
		}
	}
	if len(t) == 0 {
		t = append(t, time.Now().Format("2006-01-02 15-04"))
	}
	return DateiName("Prüfprotokoll " + strings.Join(t, " "))
}

// Zielpfad ohne Überschreiben fremder Dateien: gleicher Name wird ersetzt (neu erstellt = aktualisiert)
func ausgabePfad(p *Protokoll, endung string) (string, error) {
	ordner := AusgabeOrdner()
	if k := strings.TrimSpace(p.Werte["A5"]); k != "" {
		ordner = filepath.Join(ordner, DateiName(k))
	}
	if err := os.MkdirAll(ordner, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(ordner, ausgabeName(p)+endung), nil
}
