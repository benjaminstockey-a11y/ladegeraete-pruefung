package main

import (
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
)

func BenutzerName() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		n := u.Username
		if i := strings.LastIndex(n, `\`); i >= 0 {
			n = n[i+1:]
		}
		return n
	}
	if n := os.Getenv("USERNAME"); n != "" {
		return n
	}
	return "benutzer"
}

// Ordner für Programmdaten (Protokolle, Einstellungen)
func DatenOrdner() string {
	if d := os.Getenv("LP_DATEN"); d != "" {
		return d
	}
	if a := os.Getenv("APPDATA"); a != "" {
		return filepath.Join(a, "Ladegeraete-Pruefung")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".ladegeraete-pruefung")
}

var dateiUnzulaessig = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]+`)

func DateiName(s string) string {
	s = strings.TrimSpace(dateiUnzulaessig.ReplaceAllString(s, "_"))
	s = strings.Trim(s, ". _")
	if len(s) > 80 {
		s = s[:80]
	}
	if s == "" {
		s = "Prüfprotokoll"
	}
	return s
}

func dateiKopieren(von, nach string) error {
	b, err := os.ReadFile(von)
	if err != nil {
		return err
	}
	return os.WriteFile(nach, b, 0o644)
}
