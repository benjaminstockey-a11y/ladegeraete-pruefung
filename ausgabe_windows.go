//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Das Prüfprotokoll wird im Hintergrund in das Blatt „Prüfung elektr. Geräte“ der Excel-Vorlage
// „Allgemeine Vorlagen“ eingetragen (Excel, Makros aus) – genau wie in der Service-Mappe.
//
//go:embed vorlagen/Allgemeine-Vorlagen.xlsm
var vorlage []byte

const ausgabeSkript = `$ErrorActionPreference = 'Stop'
$cfg = Get-Content -LiteralPath $env:LP_CFG -Raw -Encoding UTF8 | ConvertFrom-Json
$xl = $null
try {
  $xl = New-Object -ComObject Excel.Application
  $xl.Visible = $false
  $xl.DisplayAlerts = $false
  $xl.EnableEvents = $false
  try { $xl.AutomationSecurity = 3 } catch {}
  $wb = $xl.Workbooks.Open($env:LP_IN, 0, $false)
  try {
    $ws = $wb.Worksheets.Item([string]$cfg.blatt)
    foreach ($p in $cfg.werte.PSObject.Properties) {
      $c = $ws.Range($p.Name)
      $v = [string]$p.Value
      if ($v -match '^\d{4}-\d{2}-\d{2}$') { $c.Value2 = [double]([datetime]::ParseExact($v, 'yyyy-MM-dd', $null)).ToOADate() }
      else { $c.NumberFormat = '@'; $c.Value2 = $v }
    }
    foreach ($p in $cfg.kreuze.PSObject.Properties) {
      try { $ws.CheckBoxes([string]$p.Name).Value = $(if ($p.Value) { 1 } else { -4146 }) } catch {}
    }
    # Knöpfe der Vorlage nicht mit ausgeben
    foreach ($s in @($wb.Worksheets)) {
      foreach ($sh in @($s.Shapes)) {
        $typ = -1; try { $typ = $sh.FormControlType } catch {}
        if ($typ -eq 0 -or $sh.Name -like 'TS_QR*') { $sh.Delete() }
      }
    }
    try { [void]$ws.Cells.FormatConditions.Delete() } catch {}
    $ws.Activate()
    $ws.Range('A1').Select()
    if ($cfg.pdf) { $ws.ExportAsFixedFormat(0, $env:LP_PDF) }
    if ($cfg.drucken) { [void]$ws.PrintOut() }
    if ($cfg.xlsx) {
      foreach ($n in @('Geräteliste', 'Typenschild-Text')) {
        try { $s = $wb.Worksheets.Item($n); if ($s.Name -ne $ws.Name -and $wb.Worksheets.Count -gt 1) { $s.Visible = -1; [void]$s.Delete() } } catch {}
      }
      $ws.Activate()
      $wb.SaveAs($env:LP_XLSX, 51)
    }
  } finally { $wb.Close($false) }
} finally {
  if ($xl) { $xl.Quit(); [void][System.Runtime.InteropServices.Marshal]::ReleaseComObject($xl) }
}`

func Ausgeben(a *AusgabeAnfrage) (AusgabeErgebnis, error) {
	var erg AusgabeErgebnis
	werte, kreuze, err := zellenWerte(&a.Protokoll)
	if err != nil {
		return erg, err
	}
	dir, err := os.MkdirTemp("", "ladegeraete-")
	if err != nil {
		return erg, errors.New("Temporärer Ordner nicht verfügbar.")
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "vorlage.xlsm")
	if err := os.WriteFile(in, vorlage, 0o600); err != nil {
		return erg, errors.New("Die Vorlage konnte nicht bereitgelegt werden.")
	}
	cfg, _ := json.Marshal(map[string]any{"blatt": blattName, "werte": werte, "kreuze": kreuze, "pdf": a.PDF, "xlsx": a.XLSX, "drucken": a.Drucken})
	cfgPfad := filepath.Join(dir, "auftrag.json")
	os.WriteFile(cfgPfad, cfg, 0o600)
	xlsx, pdf := filepath.Join(dir, "protokoll.xlsx"), filepath.Join(dir, "protokoll.pdf")
	cmd := versteckt(exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", ausgabeSkript))
	cmd.Env = append(os.Environ(), "LP_IN="+in, "LP_CFG="+cfgPfad, "LP_XLSX="+xlsx, "LP_PDF="+pdf)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		return erg, errors.New("PowerShell konnte nicht gestartet werden.")
	}
	fertig := make(chan error, 1)
	go func() { fertig <- cmd.Wait() }()
	select {
	case <-fertig:
	case <-time.After(2 * time.Minute):
		_ = cmd.Process.Kill()
		return erg, errors.New("Excel hat zu lange gebraucht. Ist ein Excel-Fenster mit einer Rückfrage offen?")
	}
	fehlt := func(pfad string) bool { b, err := os.ReadFile(pfad); return err != nil || len(b) == 0 }
	if (a.PDF && fehlt(pdf)) || (a.XLSX && fehlt(xlsx)) {
		s := out.String()
		switch {
		case strings.Contains(s, "80040154") || strings.Contains(strings.ToLower(s), "class not registered") || strings.Contains(s, "Klasse nicht registriert"):
			return erg, errors.New("Dafür muss Microsoft Excel auf diesem Computer installiert sein.")
		}
		return erg, errors.New("Excel konnte das Protokoll nicht erstellen.")
	}
	if a.PDF {
		ziel, err := ausgabePfad(&a.Protokoll, ".pdf")
		if err != nil {
			return erg, err
		}
		if err := dateiKopieren(pdf, ziel); err != nil {
			return erg, err
		}
		erg.PDF = ziel
	}
	if a.XLSX {
		ziel, err := ausgabePfad(&a.Protokoll, ".xlsx")
		if err != nil {
			return erg, err
		}
		if err := dateiKopieren(xlsx, ziel); err != nil {
			return erg, err
		}
		erg.XLSX = ziel
	}
	return erg, nil
}
