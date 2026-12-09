//go:build !windows

package main

import "errors"

func Ausgeben(a *AusgabeAnfrage) (AusgabeErgebnis, error) {
	return AusgabeErgebnis{}, errors.New("Das Erstellen von PDF und Excel geht nur unter Windows mit Microsoft Excel.")
}
