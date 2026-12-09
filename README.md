# Ladegeräte-Prüfung

Windows-Programm für das Prüfprotokoll „Prüfung elektr. Geräte“ (Ladegeräte): Formular ausfüllen,
als PDF oder Excel speichern oder drucken. Die Felder entsprechen dem Formular in der Service-Mappe;
ausgefüllt wird das Blatt „Prüfung elektr. Geräte“ der Vorlage „Allgemeine Vorlagen“ (Microsoft Excel nötig).

## Aufbau
- Go (nur Standardbibliothek), Oberfläche als Web-Seite (`web/`) im Edge-App-Fenster
- `ausgabe_windows.go` – Excel im Hintergrund (PowerShell/COM), Vorlage `vorlagen/Allgemeine-Vorlagen.xlsm`
- `store.go` – Protokolle und Einstellungen in `%APPDATA%\Ladegeraete-Pruefung`; fertige Dateien in `Dokumente\Ladegeräte-Prüfung\<Auftraggeber>`
- `update.go` – Auto-Update über GitHub-Releases

## Bauen
    go test ./...
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui -X main.Version=1.0.0" -o Ladegeraete-Pruefung.exe .

## Update veröffentlichen
Neue Versionsnummer in `VERSION`, auf `main` pushen. GitHub Actions baut die .exe und legt das Release `vX.Y.Z` an.
Mit Bindestrich (`1.0.1-test1`) ist es eine Testversion (nur Rechner mit „Testversionen erhalten“).

## Entwickeln unter Linux
    LP_DATEN=/tmp/lp LP_AUSGABE=/tmp/lpa LP_KEIN_FENSTER=1 go run .
