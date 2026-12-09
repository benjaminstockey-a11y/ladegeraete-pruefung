package main

import "testing"

func TestSpeicherUndZellen(t *testing.T) {
	sp, err := SpeicherOeffnen(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &Protokoll{Werte: map[string]string{"A5": "Muster GmbH", "O3": "2026-12-09", "L12": "123"}, Kreuze: map[string]bool{"Check Box 1": true},
		Geraete: [][]string{{"Fluke", "6500", "42", "2027-01-01"}}}
	if err := sp.Speichern(p); err != nil {
		t.Fatal(err)
	}
	g, err := sp.Laden(p.ID)
	if err != nil || g.Werte["A5"] != "Muster GmbH" || g.Titel != "Muster GmbH · 123 · 2026-12-09" {
		t.Fatalf("geladen: %+v %v", g, err)
	}
	if l := sp.Liste(); len(l) != 1 || l[0].Werte != nil {
		t.Fatalf("liste: %+v", l)
	}
	u, err := uebergabeBauen(g, "Max")
	if err != nil || u.Werte["H51"] != "Fluke" || u.Werte["Y51"] != "2027-01-01" || u.Werte["#Check Box 1"] != true || u.Format != "LPE1" {
		t.Fatalf("übergabe: %+v %v", u, err)
	}
	if _, err := uebergabeBauen(&Protokoll{Werte: map[string]string{"A1;x": "1"}}, ""); err == nil {
		t.Fatal("ungültige Zelle muss abgelehnt werden")
	}
	if _, err := sp.Laden("../../x"); err == nil {
		t.Fatal("ungültige ID muss abgelehnt werden")
	}
	g.Werte["A5"] = "Neu"
	sp.UebergabeVermerken(p.ID)
	g2, _ := sp.Laden(p.ID)
	g2.Uebergeben = 0
	_ = sp.Speichern(g2)
	if g3, _ := sp.Laden(p.ID); g3.Uebergeben == 0 {
		t.Fatal("Übergabe-Zeitpunkt muss beim Speichern erhalten bleiben")
	}
	if err := sp.Loeschen(p.ID); err != nil {
		t.Fatal(err)
	}
}

func TestVersionen(t *testing.T) {
	if !neuer("1.0.1", "1.0.0") || neuer("1.0.0", "1.0.0") || !neuer("v1.2.0", "1.1.9") {
		t.Fatal("Versionsvergleich")
	}
}
