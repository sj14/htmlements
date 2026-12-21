# htmlements – Projektplan

> Type-safe HTML in pure Go. No template language. No build step.

`htmlements` ist als eigenständige Go-Bibliothek geplant. Anwendungen schreiben
HTML in gewöhnlichem Go und bauen es mit `go build`. Gegenüber gomponents liegt
der Schwerpunkt auf elementspezifischen Attributen, sicherem Umgang mit dynamischen
Werten und dem Rendern großer Listen direkt aus Iteratoren.

## Erster Meilenstein: Prototyp in 3–5 Personentagen

1. `Component`, `ComponentFunc` und das Schreiben in einen `io.Writer` implementieren.
   Fehler an den Aufrufer weitergeben und bei abgebrochenem Context aufhören.
2. `Div`, `H2`, `A`, `Input`, `Text` und die zugehörigen Attributtypen zunächst
   von Hand schreiben. Text und Attribute escapen, Linkziele prüfen.
3. Eine Profilkarte, ein Formular und eine lange Benutzerliste als Beispiele
   bauen. `For` für Slices und `Each` für `iter.Seq` ausprobieren.
4. Die Beispiele mit `gopls` bearbeiten und gegen gleichwertige Implementierungen
   in gomponents und templ messen.
5. Vor dem Bau des Generators entscheiden, welche API sich im Alltag bewährt.

Der Prototyp soll zeigen, dass ungültige Attribute beim Kompilieren auffallen,
Komponenten gut kombinierbar bleiben und die erste Listenzeile ausgegeben wird,
bevor der Iterator die nächste liefert. Bei einem Schreibfehler soll die
Iteration sofort enden.

## API-Entwurf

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

### Entscheidungen vor dem Generator

- **Attribute:** `Div{Href: ...}` soll nicht kompilieren. Globale Attribute
  wie `Class` sollen direkt im Struct-Literal verfügbar sein. Eingebettete
  Structs erlauben das für ihre Felder nicht.
- **Werte:** Eigene Typen für `InputType` und `ButtonType` verhindern Verwechslungen.
  Benannte String-Typen allein schließen ungültige Literale nicht aus.
- **Nullwerte:** Für `MinLength` ist `0` ein gültiger Wert. Eine Darstellung
  wählen, die `0` und „nicht gesetzt“ unterscheidet. Boolesche HTML-Attribute
  bei `false` weglassen.
- **Erweiterungen:** Einen kontrollierten Weg für `data-*`, `aria-*` und HTMX
  vorsehen. Regeln für Attributnamen, doppelte Attribute und Escaping festlegen.
- **Iteratoren:** Wiederholtes Rendern bei einmal lesbaren Quellen dokumentieren
  und eine Strategie für Fehler aus der Datenquelle festlegen.

## Architektur

```text
htmlements/
├── component.go          # Component, ComponentFunc
├── render.go             # HTTP-Integration
├── control.go            # For, Each, Fragment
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

Mit `go test -bench=. -benchmem` Laufzeit, Bytes und Allokationen pro Vorgang
erfassen. Aufbau und Rendering zusammen sowie getrennt messen. Vergleich:
`html/template`, templ, gomponents und direktes Schreiben in einen `io.Writer`
bei gleichwertiger Ausgabe und vergleichbarem Escaping.

Szenarien: statische Seite, 100 Komponenten, tiefe Verschachtelung, große Texte
mit Sonderzeichen, Tabelle mit 10.000 Zeilen und Iterator mit 100.000 Einträgen.
Beim Iterator zusätzlich Zeit bis zur ersten Ausgabe und maximalen Speicherbedarf
messen. Die Performance von templ ist ein Vergleichsziel, keine Zusage.

## Releases und Aufwand

Grobe kumulative Schätzung für eine erfahrene Go-Entwicklungskraft in Vollzeit.
Nach dem Prototyp anhand der Messungen und offenen API-Fragen aktualisieren.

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
