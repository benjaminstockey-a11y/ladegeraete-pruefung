# Ladegeräte-Prüfung

Programm, um das Prüfprotokoll „Prüfung elektr. Geräte“ schon am Ladegerät so weit wie möglich auszufüllen.
Mit „An Service-Mappe übergeben“ wird der Entwurf bereitgelegt; in der Service-Mappe holt man ihn unter
Formulare → Prüfung elektr. Geräte → „Aus Ladegeräte-Prüfung holen“ und arbeitet dort weiter (Auftrag, Unterschrift, PDF, Mail).
Die Felder und Schlüssel (Zelle, „#Check Box n“) sind dieselben wie in der Service-Mappe.

## Aufbau
- Go (nur Standardbibliothek), Oberfläche als Web-Seite (`web/`) im Edge-App-Fenster
- `ausgabe.go` – Übergabe-Datei (Format „LPE1“) in `%APPDATA%\Ladegeraete-Pruefung\uebergabe`
- `store.go` – Protokolle und Einstellungen in `%APPDATA%\Ladegeraete-Pruefung`
- `update.go` – Auto-Update über GitHub-Releases

## Bauen
    go test ./...
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui -X main.Version=1.0.0" -o Ladegeraete-Pruefung.exe .

## Update veröffentlichen
Neue Versionsnummer in `VERSION`, auf `main` pushen. GitHub Actions baut die .exe und legt das Release `vX.Y.Z` an.
Mit Bindestrich (`1.0.1-test1`) ist es eine Testversion (nur Rechner mit „Testversionen erhalten“).

## Entwickeln unter Linux
    LP_DATEN=/tmp/lp LP_AUSGABE=/tmp/lpa LP_KEIN_FENSTER=1 go run .
