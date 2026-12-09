//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Meldung(titel, text string, frage bool) bool { fmt.Println(titel+":", text); return false }
func EinzelInstanz() bool                         { return true }
func FensterOeffnen(url, daten string) (<-chan struct{}, error) {
	return nil, nil
}
func Oeffnen(p string) error                      { return exec.Command("xdg-open", p).Start() }
func OrdnerZeigen(p string) error                 { return exec.Command("xdg-open", filepath.Dir(p)).Start() }
func InstallOrdner() string                       { h, _ := os.UserHomeDir(); return filepath.Join(h, ".local", "lp") }
func Verknuepfungen(exe string) error             { return nil }
func NeuStarten(exe string, args ...string) error { return exec.Command(exe, args...).Start() }
func SymbolAktualisieren()                        {}
