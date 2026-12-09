"use strict";
const $ = s => document.querySelector(s);
const TOKEN = (location.hash.match(/t=([a-f0-9]+)/) || [])[1] || "";
const HEUTE = () => { const d = new Date(); return d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0") + "-" + String(d.getDate()).padStart(2, "0"); };
let info = {einst: {}}, aktuell = {id: "", werte: {}, kreuze: {}, geraete: []}, geaendert = false;

async function api(pfad, body, query) {
  const r = await fetch("/api/" + pfad + (query || ""), {method: body === undefined ? "GET" : "POST", headers: {"X-Token": TOKEN, "Content-Type": "application/json"}, body: body === undefined ? undefined : JSON.stringify(body)});
  return r.json();
}
function meld(t, art) { const m = $("#meldung"); m.textContent = t; m.className = art || ""; }

// Felder wie im Formular „Prüfung elektr. Geräte“ der Service-Mappe (Zellen und Kästchen der Excel-Vorlage)
const T = (z, l, d) => ({t: "text", z, l, d}), K = (n, l, d) => ({t: "kreuz", n, l, d: !!d});
const ABSCHNITTE = [
  {titel: "Auftrag", felder: [T("A3", "Kunden-Nr."), T("H3", "Prüfprotokoll-Nr."), {t: "datum", z: "O3", l: "Datum", d: HEUTE}, T("A5", "Auftraggeber"), T("H5", "Auftrag-Nr.")]},
  {titel: "Gerät", felder: [T("G10", "Fahrgestellnummer (Gerät)"), T("U10", "Servicetechniker", () => info.einst.name || ""), T("D11", "Prüflingsnr."), T("L11", "Geräteart", () => "Ladegerät"),
    T("T11", "Hersteller"), T("F12", "Typenbezeichnung"), T("L12", "Fabr. Nr."), T("T12", "Baujahr"), T("E13", "Schutzklasse", () => "1"),
    T("J13", "Nennleistung (A)"), T("Q13", "Nennspannung (V)"), T("W13", "Nennstrom (A)")]},
  {titel: "Prüfung", kreuze: [K("Check Box 1", "DIN VDE 0701-0702", 1), K("Check Box 2", "DGUV V3"), K("Check Box 5", "Erstprüfung"), K("Check Box 6", "Wiederholungsprüfung", 1),
    K("Check Box 7", "Änderung"), K("Check Box 8", "Instandsetzung"), K("Check Box 9", "E-Check")]},
  {titel: "Beschreibung", felder: [{t: "flaeche", z: "B21", l: "Fehlerbeschreibung"}, {t: "flaeche", z: "O21", l: "Bemerkung"}, {t: "flaeche", z: "B26", l: "Durchgeführte Reparaturarbeiten"}]},
  {titel: "Besichtigung", kreuze: [["Check Box 10", "Kennzeichnungen, die der Sicherheit dienen"], ["Check Box 11", "Anschlussleitungen u. Stecker"],
    ["Check Box 12", "Zugentlastung, Knickschutz u. Leitungsführung"], ["Check Box 13", "Unzulässige Eingriffe o. Änderungen"],
    ["Check Box 14", "Kühlöffnungen u. Luftfilter"], ["Check Box 15", "Sicherheitsbeeinträchtigende Verschmutzung o. Korrosion"],
    ["Check Box 16", "Gehäuse, Schutzabdeckungen"], ["Check Box 17", "Zustand der Isolierungen"],
    ["Check Box 18", "Anzeichen von Überlastung o. unsachgemäßem Gebrauch"], ["Check Box 19", "Zugängliche Sicherungshalter u. Sicherungseinsätze"],
    ["Check Box 20", "Befestigungen der Leitungen u. anderer Teile"]].map(([n, l]) => K(n, l, 1))},
  {titel: "Messung", felder: [T("A42", "Messpunkt"), T("E42", "Schutzleiterwiderstand (Ω)"), T("I42", "Isolationswiderstand (MΩ)"), T("M42", "Schutzleiterstrom (mA)"),
    T("P42", "Schutzleiterstrom Zange (mA)"), T("S42", "Netzspannung (V)"), T("V42", "Funktionsprüfung Strom (A)"), T("Y42", "Leistung (kW/kVA)")]},
  {titel: "Verwendete Messgeräte (werden für dich gespeichert)", geraete: true},
  {titel: "Ergebnis", kreuze: [K("Check Box 22", "Sicherheits- und Funktionsprüfung mängelfrei", 1), K("Check Box 23", "Aufschriften vorhanden bzw. vervollständigt", 1),
    K("Check Box 24", "Nennwerte stimmen mit den Herstellerdaten überein", 1), K("Check Box 25", "Gerät kann nicht mehr instandgesetzt werden"),
    K("Check Box 26", "Erhebliche sicherheitstechnische Mängel"), K("Check Box 27", "Brandgefahr"), K("Check Box 28", "Gefahr durch elektrischen Schlag"),
    K("Check Box 29", "Mechanische Gefahr"), K("Check Box 30", "Prüfergebnis mängelfrei", 1), K("Check Box 33", "Prüfplakette angebracht", 1),
    K("Check Box 31", "Entspricht der BetrSichV", 1), K("Check Box 32", "Entspricht nicht der BetrSichV")]},
];
const GERAETE_SPALTEN = ["Fabrikat", "Typ", "Nr.", "Kalibrierung"];

function el(tag, attr, ...kind) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attr || {})) { if (k === "class") e.className = v; else e[k] = v; }
  e.append(...kind); return e;
}
let autoT = 0;
// Jede Eingabe wird kurz danach automatisch gespeichert – bei Absturz oder Fehler geht nichts verloren
function aendern() {
  geaendert = true; meld("");
  clearTimeout(autoT);
  autoT = setTimeout(async () => { const r = await api("speichern", aktuell).catch(() => null); if (r && r.ok) { aktuell.id = r.id; geaendert = false; meld("Automatisch gespeichert."); } else meld("Automatisches Speichern fehlgeschlagen!", "fehler"); }, 1200);
}

function neuesProtokoll(daten) {
  aktuell = daten || {id: "", werte: {}, kreuze: {}, geraete: []};
  if (!daten) {
    for (const a of ABSCHNITTE) {
      for (const f of a.felder || []) if (f.d) aktuell.werte[f.z] = f.d();
      for (const k of a.kreuze || []) aktuell.kreuze[k.n] = k.d;
    }
    aktuell.geraete = (info.einst.messgeraete || []).map(z => z.slice());
  }
  while ((aktuell.geraete || (aktuell.geraete = [])).length < 3) aktuell.geraete.push(["", "", "", ""]);
  zeichnen(); geaendert = false; $("#verlaufBox").hidden = true; $("#formular").hidden = false; $("#leiste").hidden = false;
}

function zeichnen() {
  const f = $("#formular"); f.innerHTML = "";
  for (const a of ABSCHNITTE) {
    const fs = el("fieldset", {}, el("legend", {}, a.titel));
    if (a.felder) {
      const r = el("div", {class: "raster"});
      for (const x of a.felder) {
        const inp = x.t === "flaeche" ? el("textarea") : el("input", {type: x.t === "datum" ? "date" : "text"});
        inp.value = aktuell.werte[x.z] || "";
        inp.oninput = () => { aktuell.werte[x.z] = inp.value; aendern(); };
        r.append(el("label", {class: x.t === "flaeche" ? "breit" : ""}, x.l, inp));
      }
      fs.append(r);
    }
    if (a.kreuze) {
      const r = el("div", {class: "kreuze"});
      for (const k of a.kreuze) {
        const cb = el("input", {type: "checkbox"}); cb.checked = !!aktuell.kreuze[k.n];
        cb.onchange = () => { aktuell.kreuze[k.n] = cb.checked; aendern(); };
        r.append(el("label", {}, cb, k.l));
      }
      fs.append(r);
    }
    if (a.geraete) {
      const t = el("table"); t.append(el("tr", {}, ...GERAETE_SPALTEN.map(s => el("th", {}, s))));
      aktuell.geraete.slice(0, 3).forEach((z, i) => {
        const tr = el("tr");
        for (let j = 0; j < 4; j++) {
          const inp = el("input", {type: "text"}); inp.value = z[j] || "";
          inp.oninput = () => { aktuell.geraete[i][j] = inp.value; aendern(); };
          tr.append(el("td", {}, inp));
        }
        t.append(tr);
      });
      fs.append(t);
    }
    f.append(fs);
  }
}

async function speichern(still) {
  clearTimeout(autoT);
  const r = await api("speichern", aktuell);
  if (!r.ok) { meld(r.error || "Speichern nicht möglich.", "fehler"); return false; }
  aktuell.id = r.id; geaendert = false;
  // Messgeräte für das nächste Protokoll merken
  info.einst.messgeraete = aktuell.geraete.filter(z => z.some(v => (v || "").trim()));
  await api("einstellungen", info.einst);
  if (!still) meld("Gespeichert.", "ok");
  return true;
}

async function uebergeben(protokoll) {
  const knopf = $("#uebergeben"); knopf.disabled = true;
  try {
    if (!protokoll) { if (!await speichern(true)) return; }
    const r = await api("uebergeben", protokoll || aktuell);
    if (r.ok && !protokoll) aktuell.uebergeben = Date.now();
    meld(r.ok ? "Übergeben. In der Service-Mappe: Formulare → Prüfung elektr. Geräte → „Aus Ladegeräte-Prüfung holen“." : (r.error || "Übergabe nicht möglich. Das Protokoll ist gespeichert."), r.ok ? "ok" : "fehler");
  } catch (e) { meld("Keine Verbindung zum Programm.", "fehler"); }
  finally { knopf.disabled = false; }
}

async function verlauf() {
  if (geaendert) await speichern(true);
  const box = $("#verlaufBox"); box.innerHTML = "";
  const r = await api("liste");
  box.append(el("h2", {}, "Verlauf"));
  const l = el("div", {class: "liste"});
  for (const p of r.liste || []) {
    const auf = el("button", {}, "Öffnen"), weg = el("button", {}, "Löschen"), ueb = el("button", {}, "Übergeben");
    ueb.onclick = async () => { const x = await api("laden", undefined, "?id=" + p.id); if (x.ok) { await uebergeben(x.protokoll); $("#verlaufBox").hidden = true; $("#formular").hidden = false; $("#leiste").hidden = false; neuesProtokoll(x.protokoll); } };
    auf.onclick = async () => { const x = await api("laden", undefined, "?id=" + p.id); if (x.ok) neuesProtokoll(x.protokoll); };
    weg.onclick = async () => { if (confirm("Dieses Protokoll löschen?")) { await api("loeschen", {}, "?id=" + p.id); verlauf(); } };
    l.append(el("div", {class: "eintrag"}, el("span", {}, p.titel || "Prüfprotokoll"), el("span", {class: "hint"}, new Date(p.zeit).toLocaleString("de-DE") + " · " + (p.uebergeben && p.uebergeben >= p.zeit ? "✔ übergeben" : "noch nicht übergeben")), auf, ueb, weg));
  }
  if (!(r.liste || []).length) l.append(el("p", {class: "hint"}, "Noch keine Protokolle gespeichert."));
  box.append(l); box.hidden = false; $("#formular").hidden = true; $("#leiste").hidden = true;
}

function updateAnzeige(u) {
  const b = $("#update"); if (!u || !u.verfuegbar) { b.hidden = true; return; }
  b.hidden = false; b.innerHTML = "";
  const k = el("button", {class: "haupt"}, "Jetzt aktualisieren");
  k.onclick = async () => { k.disabled = true; const r = await api("update-installieren", {}); if (!r.ok) { alert(r.error); k.disabled = false; } };
  b.append(el("span", {}, "Neue Version " + u.version + (u.test ? " (Test)" : "") + " verfügbar."), k);
}

async function start() {
  info = await api("info");
  $("#version").textContent = "Version " + info.version;
  updateAnzeige(info.update);
  setInterval(() => api("ping", {}).catch(() => {}), 4000); api("ping", {});
  neuesProtokoll();
  // Letzten, noch nicht übergebenen Stand der letzten 24 Stunden wiederherstellen
  try {
    const l = (await api("liste")).liste || [];
    const n = l[0];
    if (n && Date.now() - n.zeit < 864e5 && !(n.uebergeben && n.uebergeben >= n.zeit)) {
      const x = await api("laden", undefined, "?id=" + n.id);
      if (x.ok) { neuesProtokoll(x.protokoll); meld("Letzter Stand wiederhergestellt: " + (n.titel || "Prüfprotokoll"), "ok"); }
    }
  } catch (e) {}
  if (!info.einst.name) { $("#einstName").value = info.benutzer; $("#einstDlg").showModal(); }
}
$("#neu").onclick = async () => { if (geaendert) await speichern(true); neuesProtokoll(); };
$("#verlauf").onclick = verlauf;
$("#speichern").onclick = () => speichern(false);
$("#uebergeben").onclick = () => uebergeben();
$("#einst").onclick = () => { $("#einstName").value = info.einst.name || ""; $("#einstTest").checked = !!info.einst.testversionen; $("#einstInfo").textContent = "Version " + info.version; $("#einstDlg").showModal(); };
$("#einstZu").onclick = () => $("#einstDlg").close();
$("#einstOk").onclick = async () => {
  info.einst.name = $("#einstName").value.trim(); info.einst.testversionen = $("#einstTest").checked;
  await api("einstellungen", info.einst); $("#einstDlg").close();
  if (!aktuell.werte.U10) { aktuell.werte.U10 = info.einst.name; zeichnen(); }
};
$("#updPruefen").onclick = async () => { const r = await api("update-pruefen", {}); updateAnzeige(r.update); $("#einstInfo").textContent = r.update && r.update.verfuegbar ? "Neue Version " + r.update.version : (r.update && r.update.fehler) || "Du hast die neueste Version."; };
start();
