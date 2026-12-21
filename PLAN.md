# htmlements – Projektplan

> Type-safe HTML in pure Go. No template language. No build step.

`htmlements` ist eine eigenständige Go-Bibliothek. Anwendungen schreiben
HTML in gewöhnlichem Go und bauen es mit `go build`. Gegenüber gomponents liegt
der Schwerpunkt auf elementspezifischen Attributen, sicherem Umgang mit dynamischen
Werten und dem Rendern großer Listen direkt aus Iteratoren.

## Übergabe – 21. Dezember 2026

**v0.4 und die anschließende API-Überarbeitung sind umgesetzt. Nächster
Meilenstein: v0.5, die erste echte Migration in darts-o-mat.** Die Nummern
bezeichnen Arbeitsstände, keine vorausgesetzten veröffentlichten Go-Tags.

- `/home/simon/repos/personal/htmlements`: `main`, letzter Code-Commit
  `1d2fd2f`. Eigene abgeschlossene Änderungen hier selbständig committen.
- `/home/simon/repos/personal/darts-o-mat`: `migration/htmlements`, bei
  Übergabe auf `670748f` wie `main`. **Hier nichts committen**, bis der Nutzer
  es ausdrücklich erlaubt. In keinem Repository ohne Auftrag pushen.
- Beide Arbeitsbäume waren vor dieser Dokumentationsänderung sauber.
  Noch keine Anwendung migriert. Der frühere Overlay-Test war temporär und
  verwendete eine ältere API. [README.md](README.md) und die Beispiele sind
  für die heutige API maßgeblich.

**Leitplanken:** Lesbarkeit und idiomatisches Go haben Vorrang vor bequemer
Migration. darts-o-mat ist der Praxistest, nicht die Spezifikation der Bibliothek.
Übergangsadapter gehören in die Anwendung. Die visuelle Struktur der Seite
zusammenhalten und primär wiederverwendbare Bestandteile auslagern. Keine
Dot-Imports. Konvention: `m` für `htmlements`, `h` für `html`, `svg` und `htmx`
unter ihrem Paketnamen. Vor v1.0 sind begründete API-Änderungen möglich.

### v0.5 – zuerst die Freundeseite

1. In darts-o-mat `AGENTS.md` und `internal/server/AGENTS.md` lesen. Branch und
   Arbeitsbaum beider Repositories prüfen. Vor der Änderung den Ausgangszustand
   mit `go test ./internal/server/frontend/...` und einer Browseransicht sichern.
2. Unter `internal/server/frontend/view/` zuerst `friends.templ`, `home.templ`,
   `layout.templ` und `ui.templ` lesen. [examples/friends/friends.go](examples/friends/friends.go)
   zeigt die gewünschte Struktur, verwendet aber Beispieldaten und englische
   Texte. Echte Service-Typen, Übersetzungen, Layout, Klassen und Routen erhalten.
3. Die lokale Bibliothek für die Entwicklung einbinden, keine maschinenspezifischen
   Pfade in dauerhafte Projektkonfiguration übernehmen. `Friends` nach Go portieren.
   `friendItem` wird auch von der Startseite aufgerufen. Beide Aufrufer prüfen.
   Generiertes `friends_templ.go` nicht von Hand bearbeiten; beim Ablösen der
   Vorlage auf veraltete generierte Deklarationen achten.
4. `m.WithContext` für `T(ctx)` und bei Bedarf `templ.WithChildren` für bestehende
   Layout-Slots verwenden. `h.Div{Ext: htmx.Attrs{...}}` ist die aktuelle API.
   Keine alten `.Text(...)`-Methoden, `HX`-Felder oder öffentlichen `Children`.
5. Generierung und Frontend-Tests laut Projektanleitung ausführen. Im Browser
   leere und gefüllte Listen, Anfragen, Aktionen, Präsenz, Meldungen, Abstände,
   Übersetzungen und die 30-Sekunden-Aktualisierung von `#friend-list` prüfen.
   Auch die Startseite prüfen. Diff zur Lesbarkeitsbewertung vorlegen, bevor
   weitere Seiten umgestellt werden. Änderungen in darts-o-mat uncommitted lassen.

### Danach

- **v0.5:** Nach Bewertung des Piloten gemeinsame UI, Layout und einfachere
  Serveransichten schrittweise migrieren. Aufwand anhand des Piloten neu schätzen.
- **v0.6:** Spielansicht und Kamera-UI, einschließlich SVG, HTMX/SSE, Heatmap,
  Kalibrierung und externen Event-Listenern. Erst nach vollständiger Migration
  templ aus Build, Modulen und Dokumentation entfernen.
- **v1.0:** API stabilisieren, Sicherheitsprüfung, Dokumentation und Release.

### Prüfungen in htmlements

Die Bibliothek verwendet Go 1.27 und nur die Standardbibliothek. Nach Änderungen
am Generator zuerst `go generate ./html ./svg` ausführen und beide generierten
Dateien mitprüfen. Zuletzt erfolgreich: `go test -race ./...`, `go vet ./...`,
SVG-Fuzzing, reproduzierbare Generierung und der Chromium-Test des Board-Beispiels.
Dieser Browsertest deckt nicht die echte darts-o-mat-Anwendung ab.

```sh
go test -race ./...
go vet ./...
go test ./examples/board -bench=. -benchmem
go -C benchmarks test -bench=List -benchmem
```

## Aktuelle API

Das zentrale Interface im Paket `htmlements`:

```go
type Component interface {
    Render(context.Context, io.Writer) error
}
```

Im Unterpaket `html` ist jedes Element ein direkt renderbares Struct.
`Text` wird escaped vor den Kindern ausgegeben. `.With(...)` ergänzt Kinder
auf einer Kopie mit eigenem Slice. Leere Elemente wie `input` haben keine
Inhaltsfelder. Im Beispiel steht `h` für `htmlements/html`.

```go
func UserCard(user User) h.Div {
    return h.Div{Class: "card"}.With(
        h.H2{Text: user.Name},
        h.A{Href: user.URL, Text: "Profil"},
    )
}

func EmailField() htmlements.Component {
    return h.Input{
        Type:     h.InputEmail,
        Name:     "email",
        Required: true,
    }
}

func Users(users iter.Seq[User]) htmlements.Component {
    return h.Div{}.With(htmlements.Each(users, UserCard))
}
```

`For` und `Each` rufen die Renderfunktion pro Eintrag erst während `Render`
auf. Bibliothek und Benchmarks setzen Go 1.27 voraus. Für komplexe Verzweigungen genügt
gewöhnliches Go. Bei einem `If`-Helfer beachten, dass Go Argumente sofort auswertet.

### Festgelegtes Typsystem: Stufen 1 und 2

Elementspezifische Structs bestimmen, welche Attribute erlaubt sind (Stufe 1).
Eigene Go-Typen unterscheiden Attributwerte (Stufe 2). Für Kinder bleibt
`Component` die gemeinsame Schnittstelle. So können eigene Komponenten,
`For`, `Each` und Fragmente überall gleich verwendet werden.

Die Eltern-Kind-Struktur prüft der Compiler bewusst nicht (Stufe 3).
`h.Ul{}.With(h.Div{})` bleibt damit kompilierbar. Dafür muss etwa `UserItem` keinen
speziellen `ListItem`-Rückgabetyp offenlegen.

### Entscheidungen zum Generator

- **Attribute:** `Div{Href: ...}` soll nicht kompilieren. Globale Attribute
  wie `Class` sollen direkt im Struct-Literal verfügbar sein. Eingebettete
  Structs erlauben das für ihre Felder nicht.
- **Werte:** Eigene Typen für `InputType` und `ButtonType` verhindern Verwechslungen.
  Benannte String-Typen allein schließen ungültige Literale nicht aus.
- **Nullwerte:** `MinLength: new(uint(0))` unterscheidet `0` von „nicht gesetzt“.
  Boolesche HTML-Attribute bei `false` weglassen.
- **Erweiterungen:** `Ext` nimmt `m.Attributes` entgegen. `m.Attrs` kombiniert
  mehrere Erweiterungen. Der Writer prüft Namen, Duplikate und URL-Felder.
- **Iteratoren:** `EachErr` reicht Quellfehler weiter. Einmal lesbare Quellen
  machen die Komponente einmalig renderbar. Konkrete Rückgabetypen wie `h.Li`
  vermeiden bei `For` und `Each` Interface-Kopien pro Eintrag.

## Architektur

```text
htmlements/
├── component.go          # Komponenten, Iteratoren, Fragment, PreRender
├── attributes.go         # Öffentliche Erweiterungsschnittstelle
├── render.go             # HTTP-Integration
├── html/                 # HTML-Elemente und Text
├── svg/                  # Inline-SVG
├── htmx/                 # Optionale HTMX- und SSE-Attribute
├── internal/
│   ├── markup/           # Gemeinsames Rendering und Attributprüfung
│   └── gen/              # Generator und versionierter Katalog (spec.go)
├── benchmarks/
└── examples/
```

Direkt in den Writer rendern, ohne Reflection im Rendering-Pfad oder einen
vollständigen DOM als Voraussetzung. Möglichst nur die Standardbibliothek
zur Laufzeit verwenden. Das Kernpaket kennt das HTML-Unterpaket nicht.

Der interne Generator erzeugt Go-Typen, Konstanten, Dokumentation und
Rendering-Methoden. Generierte Dateien einchecken. Die CI prüft, dass erneutes
Generieren aus den versionierten Metadaten keine Änderungen ergibt.

Als Quellen [WHATWG HTML](https://html.spec.whatwg.org/),
[Webref](https://github.com/w3c/webref),
[MDN Browser Compatibility Data](https://github.com/mdn/browser-compat-data)
und [VS Code Custom Data](https://github.com/microsoft/vscode-custom-data)
auf Lizenz, Abdeckung und Typinformationen prüfen. Manuelle Ergänzungen
nachvollziehbar in `internal/gen/spec.go` pflegen.

## Stand v0.2 und Praxistest mit darts-o-mat

Der interne Generator erzeugt 94 Element-Structs aus einem von Hand gepflegten
Katalog. Abgedeckt sind die 45 HTML-Elementtypen aus den untersuchten Views,
nicht sämtliche Attribute oder SVG. Der Anwendungscode braucht keinen Generator.

Bestandsaufnahme: 13 `.templ`-Dateien mit 171 Komponenten, rund 3.850 Zeilen
Server-Views und 900 Zeilen Kamera-UI. `game.templ` allein hat 1.348 Zeilen.
Tailwind berücksichtigt in beiden Verzeichnissen bereits Go-Dateien.

Ein temporärer Go-Overlay-Test hat die Freundeseite mit htmlements und dem
vorhandenen templ-Layout, den Übersetzungen und gemeinsamen UI-Komponenten
gerendert. Bei leerer und gefüllter Liste stimmten die geparsten HTML-Bäume
nach Sortierung der Attribute und Entfernung reiner Leerraumknoten überein.
Leerzeichen zwischen Inline-Elementen beim Browservergleich ausdrücklich prüfen.

## Stand v0.3

`WithContext` löst Übersetzungen beim Rendern auf, `Fragment` gruppiert
Geschwister ohne Wrapper. Beide wurden zusammen mit `Classes` im Overlay
der Freundeseite geprüft. `ClassIf` deckt bedingte Tailwind-Klassen ab.
`Render` streamt mit HTTP-Status und Request-Context, `EachErr` reicht
Quellfehler aus Iteratoren weiter. `Style` erlaubt geprüfte Farbwerte,
Animationszeiten und numerische CSS-Variablen für Kamera, Spieluhr und Text.

## Stand v0.4

Das Paket `svg` stellt acht SVG-Structs bereit. Die Anwendung kodiert das PNG
für die Heatmap. `PreRender` bereitet die statischen Trefferflächen einmal
beim Start vor. Die Treffer und die Beschriftung bleiben dynamisch.
HTML und SVG halten ihre Kinder privat. Das Feld `Ext` erlaubt eigene
Framework-Pakete über `Attributes` und `AttributeWriter`. Auch HTMX und SSE
verwenden ausschließlich diese öffentliche Schnittstelle.

Das interaktive Beispiel liegt in
`examples/board`. In Chromium mit den HTMX- und SSE-Skripten von darts-o-mat
geprüft: Triple 20, Bullseye, Austausch des Boards, Live-Score 60 → 110,
beide Treffer in der PNG-Heatmap und Reset. Für nachfolgende Klicks das
Ende der HTMX-Settling-Phase abwarten. Die Heatmap zeigt Feldpositionen.

Als Nächstes die Freundeseite samt gemeinsamer Nutzung von `friendItem`
portieren. Vor der Migration von Einstellungen und Kamera-UI native
Formularbestätigungen, automatische Übermittlung und Klickkoordinaten als
externe Event-Listener mit `data-*` testen. `hx-confirm` greift nur bei HTMX.

### Empfohlene Migration (Schätzung in Personentagen ab v0.2)

| Schritt | Aufwand |
|---|---:|
| Freundeseite einschließlich Home-Nutzung von `friendItem`, Integrationstests und Browservergleich | 1–2 |
| Gemeinsame UI, Layout, dynamische Klassen, Formulare und übrige Server-Views außer Spiel | 5–8 |
| Bibliothek: SVG, typisierte CSS-Werte, PNG-Heatmap und sichere Alternativen für Inline-Events | 3–6 |
| Spielansicht: Board, HTMX, SSE, Teilupdates und Timing | 4–7 |
| Kamera-UI einschließlich Kalibrierung und Klickkoordinaten | 2–4 |
| Browser-Regression, Build und Entfernen von templ | 2–3 |
| **Gesamt** | **17–30** |

Die `Render`-Signaturen sind identisch. Für die Übergangszeit können beide
Bibliotheken Komponenten der jeweils anderen rendern. Für templ-Slots ist
`templ.WithChildren` nötig; Übersetzungen über `T(ctx)` beim Rendern auflösen.
Vor der Portierung von `game.templ` einen repräsentativen Spielzug inklusive
SVG-Trefferfläche, `hx-vals` und SSE-Update im Browser nachweisen. Den Aufwand
nach dieser Probe und der ersten echten Seite neu schätzen.

## Sicherheit und Tests

- Text und Attributwerte kontextgerecht escapen. Bei URLs zusätzlich erlaubte
  Schemata und das Verhalten bei abgelehnten Werten definieren.
- Für JavaScript, CSS und Event-Handler vor der Freigabe sichere APIs festlegen.
  Bis dahin keine beliebigen dynamischen Strings in diesen Kontexten zulassen.
- Ausgabe, Sonderzeichen, URL-Grenzfälle, Schreibfehler und Context-Abbruch
  testen. Escaping und URL-Prüfung mit Fuzzing untersuchen.
- Bei HTTP-Streaming dokumentieren, wie Fehler nach dem ersten geschriebenen
  Byte behandelt werden.

## Benchmarks

Lokale Einzelmessungen nach `1d2fd2f`, keine Zielwerte: Board ohne Heatmap
live ca. 291 µs und 124 KB, mit vorbereiteter Oberfläche ca. 3,85 µs und 2 KB,
mit dynamischer Heatmap ca. 2,15 ms und 1,35 MB. `PreRender` nur für Inhalte
verwenden, die alle Requests teilen dürfen. Bei 10.000 Überschriften mit
konkretem Rückgabetyp ca. 160 KB, mit Interface-Rückgabe ca. 2,72 MB.

Mit `go test -bench=. -benchmem` Laufzeit, Bytes und Allokationen pro Vorgang
erfassen. Aufbau und Rendering zusammen sowie getrennt messen. Vergleich:
`html/template`, templ, gomponents und direktes Schreiben in einen `io.Writer`
bei gleichwertiger Ausgabe und vergleichbarem Escaping.

Szenarien: statische Seite, 100 Komponenten, tiefe Verschachtelung, große Texte
mit Sonderzeichen, Tabelle mit 10.000 Zeilen und Iterator mit 100.000 Einträgen.
Beim Iterator zusätzlich Zeit bis zur ersten Ausgabe und maximalen Speicherbedarf
messen. Die Performance von templ ist ein Vergleichsziel, keine Zusage.

## Ursprüngliche Aufwandsschätzung für die Bibliothek

Grobe kumulative Schätzung für eine erfahrene Go-Entwicklungskraft in Vollzeit,
keine Restaufwandsschätzung für die Migration.

| Version | Ergebnis | Personentage gesamt |
|---|---|---:|
| v0.1 | Prototyp, Beispiele, erste Messungen | 3–5 |
| v0.2 | Generator, typisierte Attribute, breite HTML-Abdeckung | 8–15 |
| v0.3 | Escaping, Context, Iteratoren und HTTP-Integration ausgebaut | 15–25 |
| v0.4 | SVG und interaktives Dartboard, Benchmarks und Fuzzing | 22–35 |
| v1.0 | Stabile API, Dokumentation, Sicherheitsprüfung, CI und Releases | 28–52 |

Außerhalb von v1.0 liegen eigene CSS- und JavaScript-Sprachen, clientseitige
Reaktivität, virtueller DOM, Komponenten-State, Hot Reload, Router und eigene
Editor-Werkzeuge. SVG und Alpine.js bei der Erweiterbarkeit berücksichtigen.
