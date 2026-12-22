# htmlements – Projektplan

> Type-safe HTML in pure Go. No template language. No build step.

`htmlements` ist eine eigenständige Go-Bibliothek. Anwendungen schreiben
HTML in gewöhnlichem Go und bauen es mit `go build`. Gegenüber gomponents liegt
der Schwerpunkt auf elementspezifischen Attributen, sicherem Umgang mit dynamischen
Werten und dem Rendern großer Listen direkt aus Iteratoren.

## Übergabe – 21. Dezember 2026

**Server und Kamera-UI vollständig auf htmlements migriert.** Die Nummern
bezeichnen Arbeitsstände, keine vorausgesetzten veröffentlichten Go-Tags.

- `htmlements`: `main`. Eigene abgeschlossene
  Änderungen hier selbständig committen. [README.md](README.md) und Beispiele
  zeigen die aktuelle API.
- `../darts-o-mat`: `migration/htmlements`, Pilot mit ausdrücklicher Freigabe
  als `a7d3ec2` committed. Weitere Commits dort nur nach ausdrücklichem Auftrag.
  In keinem Repository ohne Auftrag pushen.

**Leitplanken:** Lesbarkeit und idiomatisches Go haben Vorrang vor bequemer
Migration. darts-o-mat ist der Praxistest, nicht die Spezifikation der Bibliothek.
Übergangsadapter gehören in die Anwendung. Die visuelle Struktur der Seite
zusammenhalten und primär wiederverwendbare Bestandteile auslagern. Keine
Dot-Imports. Konvention: `m` für `htmlements`, `h` für `html`, `svg` und `htmx`
unter ihrem Paketnamen. Vor v1.0 sind begründete API-Änderungen möglich.

### v0.5 – Ergebnis des Piloten

`internal/server/frontend/view/friends.go` rendert die Freundeseite und
`friendItem` auch für `home.templ`. `withChildren` füllt die Slots von Layout
und Panels über `templ.WithChildren`. Der Wechsel von 101 Zeilen Vorlage auf
125 Zeilen Go einschließlich Adapter war gut lesbar. Vier Chromium-Vergleiche
waren pixelgleich (leer, gefüllt, Deutsch, Startseite). Beim Präsenzwechsel
ersetzte HTMX nach 30 Sekunden nur `#friend-list`; die Eingabe blieb erhalten.

`go.mod` referenziert für v0.5b `07e0181`. Für lokale Entwicklung in darts-o-mat bei
Bedarf `go work init . ../htmlements ./tools` ausführen. `./tools` ist für
Tailwind nötig. `go.work` und `go.work.sum` lokal lassen. Vor einem Commit
auch mit `GOWORK=off` gegen die festgelegte Modulversion testen. Der Abruf
des privaten Moduls benötigt Zugriff auf das Repository und eine passende
`GOPRIVATE`-Einstellung.

### v0.5a – Bibliothek nach dem Architektur-Review

Die Architektur beibehalten. Die folgenden Arbeitspakete in dieser Reihenfolge
angehen (Schätzungen in Personentagen, zusammen 6,5–14):

1. **Praxisbenchmarks (0,5–1), erledigt.** `BenchmarkPage` in `benchmarks/`
   vergleicht eine Bücherliste mit 0, 10 und 100 Einträgen in vier Renderern.
   Aufbau und Rendering getrennt und gemeinsam messen, siehe README.
2. **Rendering und Allokationen (1–3), erste Runde abgeschlossen.** Der
   Attributpuffer enthält den ganzen öffnenden Tag. HTML und SVG kopieren
   Kinder in einen exakt dimensionierten Slice. Die direkte Feldsyntax
   trotz der Kosten großer Structs beibehalten. Nach der UI-Migration erneut
   profilieren, bevor die öffentliche API zur Optimierung geändert wird.
3. **HTML-Semantik (1–2), erledigt.** Bei der Migration für die Farbauswahl
   `Value: new("")` verwenden (ohne `value` sendet ein Radio-Input `on`),
   für Font-Preloads `CrossOrigin: new("")`. Weitere `*string`-Felder siehe
   README. `Label.Form`, `Area.Type` und `Area.Hreflang` entfernt. Chromium
   bestätigte Formularwerte, leeres `pattern`, `download`, `crossorigin`
   und führende Zeilenumbrüche in `textarea` und `pre`.
4. **Sicherheit (erster Durchlauf abgeschlossen).** `CHROMIUM=chromium go test
   ./html -run TestBrowserParsing` prüft Links mit HTTPS-Basis und Text in
   `title`, `textarea` und `noscript` (auch mit deaktiviertem Scripting).
   `FuzzText`, `FuzzAttributes` (inkl. `Data` und `Extra`), `FuzzURL` (HTML
   und HTMX) und `FuzzStyle` (CSS-Variablen) jeweils einzeln ausführen,
   z. B. `go test ./html -fuzz '^FuzzURL$' -fuzztime 30s`. Erweiterungen
   wählen Attributnamen und die passende Wertprüfung selbst. Kein `RawHTML`.
5. **Generator und Katalog (abgeglichen).** 107 von 113 HTML-Elementen im
   WHATWG-Index, Ausnahmen siehe README. Die kompakte Feldliste bleibt:
   Die meisten Einträge brauchen nur einen Namen, und der Generator wandelt
   sie bereits in strukturierte Go-Daten um. Er prüft Feldarten und die
   URL-Behandlung für die unterstützten URL-Attribute. Attribute wie
   `srcset` erfordern eigene Regeln. Seltene Textattribute wie `commandfor`
   und `accept-charset` bleiben über `h.Extra` verfügbar.
6. **Dokumentation und Beispiele (abgeschlossen).** README und Go-Dokumentation
   zeigen normale Go-Verzweigungen, eigene Komponenten und Request-Context.
   `go test -v -run '^Example' .` prüft die HTML-Ausgabe der drei Beispiele
   in `example_test.go`. Gepuffertes HTTP-Rendering nur bei konkretem Bedarf ergänzen.

**Kontrollfluss:** Für Alternativen ein normales `if/else` verwenden, das vor
`.With(...)` eine `m.Component` auswählt, oder früh aus einer wiederverwendbaren
Komponente zurückkehren. Nur der gewählte Zweig wird aufgebaut. Kein `IfElse`
oder `Switch`. Einen [lazy Builder für optionale Kinder](#iffn) erst anhand
echter Aufrufer bewerten. `m.If` bleibt für einfache optionale Kinder, `For` und
`Each` für Streaming. Komponenten wie `panel` können nach der Migration direkt
`h.Section` zurückgeben und dessen `.With(...)` nutzen.

### Danach

- **v0.5b:** `layout.go` und `ui.go` verwenden htmlements.
  Die Übergangsadapter in `templ_slots.go` sind entfernt. `forms.js` übernimmt
  Sprachwechsel und Bestätigungen auch nach HTMX-Swaps.
- **v0.5c:** Authentifizierung, Einstellungen, Startseite mit Spielstart und
  Trainingsvorschau sowie Boardverwaltung als `314a21c` migriert. Der Checkbox-Adapter
  ist entfernt. In 14 Vergleichsfällen stimmten Elemente, Attributwerte und
  Texte bis auf Leerraum überein. `admin.go` und `pages.go` ersetzen `pages.templ`;
  `statTile` und `statRow` liegen in `ui.go`. 14 weitere HTML-Vergleiche
  für Admin, Impressum und Datenschutz (Deutsch und Englisch) stimmten
  nach Normalisierung überein (`e530ff6`). Offene Spiele, Statistik, Sitzplätze
  und Turniere sind ebenfalls migriert.
- **v0.6:** Spielansicht einschließlich SVG, HTMX/SSE und Heatmap migriert.
  48 HTML-Vergleiche der letzten fünf Views (DE/EN): nach Normalisierung nur
  ausgelassene leere `class`- und `title`-Attribute. `BenchmarkTargetGames`
  (Rendern, 1 CPU, 100 ms): 2 Runden ca. 0,7–0,8 statt 0,2 ms, 100 Runden
  ca. 9,6–11,6 statt 3 ms. Vor Optimierungen mit längeren Läufen profilieren.
  Kamera-UI als `20b6899` migriert, templ aus Build und Modulen entfernt.
  24 Kamera-HTML-Ausgaben nach Normalisierung verglichen.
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
go -C benchmarks test -bench=. -benchmem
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

- **Attribute:** Häufige und sicherheitsrelevante Attribute typisiert abbilden.
  Für seltene oder neue Text- und boolesche HTML-Attribute gibt es `h.Extra`
  über `Ext` (siehe README). Kein ungeprüftes HTML. Das optionale `htmx`-Paket
  bleibt für HTMX und SSE mit URL-Prüfung und typisierten Swap-Konstanten.
  `Div{Href: ...}` soll nicht kompilieren. Globale Attribute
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

Der interne Generator erzeugte in v0.2 94 Element-Structs aus einem von Hand gepflegten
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

`On` akzeptiert in HTML und SVG statische Handler über `Events`. In darts-o-mat
bleiben die wiederkehrenden Handler in `forms.js`: `data-confirm` für native
POST-Formulare und `data-submit-on-change` für Sprache, Farbe und Sichtbarkeit.
`hx-confirm` greift nur bei HTMX. `calibration.js` rechnet Klickkoordinaten
auf die Originalgröße um. In Chromium mit halbiertem Bild geprüft.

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

### Spielhistorie nach der Migration – 21. Dezember 2026

Gegenstück in darts-o-mat: `docs/projects/2026-12-rendering-performance.md`.
`BenchmarkTargetGames` rendert das ganze Board mit Keypad nach `io.Discard`,
ohne Replay. Median aus drei Läufen, eine CPU, 500 ms je Lauf, `GOWORK=off`.
Diese Messung ersetzt die kurze Zeitschätzung unter v0.6.

| Around the Clock | templ (`e530ff6`) | htmlements (`20b6899`) | temporäres View-Experiment |
|---|---:|---:|---:|
| 2 Runden | 210 µs | 389 µs | 375 µs |
| 100 Runden | 2,97 ms | 5,49 ms | 4,75 ms |
| 100 Runden, MB/op | 1,00 | 2,51 | 1,94 |
| 100 Runden, Allokationen/op | 14.783 | 20.657 | 17.246 |

Bei 100 Runden entfielen im CPU-Profil rund 85 % auf `Tbody.Render`,
32 % auf `A.Render` und 38 % auf `runtime.mallocgc` (kumulativ, überlappend).
Das Overlay reichte Kontext und Texte direkt an Zeilen und Dart-Links weiter,
baute kurze Dartlisten in einer Schleife und übersprang unnötige Leg-Trenner.
Das ist ein gemeinsames Ergebnis mehrerer Änderungen, kein Nachweis für `IfFn`.

### Arbeitsplan für beide Projekte – 22. Dezember 2026

1. **Views vereinfachen – erledigt.** Gemeinsame Historie (`86ecbee`),
   weniger Kontext-Wrapper und Platzhalter (`c42e497`). Layouts, Checkboxen
   und freie Dartplätze nehmen Kinder direkt entgegen. Reine Texte verwenden
   `Text`. Spielansicht nach Board, Historie, Eingabe, Spielern und Statistik
   getrennt, Kamera nach Übersicht, Kalibrierung, Einstellungen, Ereignissen
   und Diagnose. 48 Server-Ausgaben bytegleich, 24 Kamera-Antworten nach
   Normalisierung von Uhrzeit und temporären Pfaden gleich.
2. **Neu messen – erledigt.** Beide Disziplinen von `BenchmarkTargetGames`
   und `BenchmarkFriends` gemessen. 56 DE/EN-Ausgaben bytegleich, darunter
   drei Legs über zwei Sets, Bearbeitungsrechte, HTMX und Escaping.
3. **Bibliothek isoliert optimieren.** Einfache Tags, Dart-Link mit `href="#"`
   und HTMX-Attributen sowie ganze Tabellenzeilen messen, Aufbau und Rendering
   getrennt und zusammen. Jeweils einzeln prüfen: Pufferwachstum in `Builder.Value`, `url.Parse`
   für häufige einfache URLs sowie Duplikatprüfung und zweiter Puffer in
   `Builder.Open` bei Extensions. Escaping, URL-Prüfung, Fehlerverhalten und
   Erkennung doppelter Attribute auch über Extension-Grenzen beibehalten.
   [IfFn](#iffn) als Prototyp bewerten. Nur reproduzierbare Verbesserungen
   mit gleichwertiger Ausgabe übernehmen und die Bibliothekstests wiederholen.
4. **Dart-Suche und templ-Vergleich – erledigt.** Ein Index pro Historie
   spart bei 100 Runden nur 2–3 % für 18,5 KB zusätzlich. Daher verworfen.
   `c9114dd` mit `428bd9a` gegenüber templ `e530ff6`: bei 100 Runden in
   beiden Disziplinen rund 14 % mehr Zeit, 39 % mehr Bytes, 21 % weniger
   Allokationen. Bei zwei Runden 61–63 % mehr Zeit. Messreihe und Profile
   im Projektplan von darts-o-mat. Die Inline-Pagination dort begrenzt die
   Historie auf 25 Besuche. `BenchmarkTargetGames` vergleicht weiterhin die
   volle Historie (`render`) und misst die Live-Ansicht separat (`paged`).

#### Profil nach der View-Bereinigung – 22. Dezember 2026

`20b6899` → `c9114dd` in darts-o-mat, jeweils htmlements `07e0181`,
Go 1.27.4, `GOWORK=off`, 1 CPU, 500 ms, Median aus fünf Messpaaren mit
wechselnder Reihenfolge. Die absoluten Zeiten schwankten stark; nur innerhalb
dieser Serie vergleichen. Alle Messwerte stehen im Projektplan in darts-o-mat.

| Rendern | vorher → nachher | B/op | Allokationen/op |
|---|---:|---:|---:|
| Around the Clock, 100 Runden | 8,58 → 7,25 ms | 2.513.040 → 1.842.777 | 20.657 → 17.157 |
| Segmenttraining, 100 Runden | 8,64 → 7,17 ms | 2.510.213 → 1.840.259 | 20.609 → 17.121 |
| 100 Freunde | 1,44 → 1,43 ms | 424.095 → 420.143 | 4.171 → 3.971 |

Separates 4-s-Profil, Around the Clock, 100 Runden, 600 editierbare Darts:

- CPU kumulativ, überlappend: `gameHistory` 34 %, `Tbody.Render` 56 %,
  `A.opening` 41 %, `Builder.Value` 32 %, `htmx.Attrs.WriteAttributes` 20 %,
  `mayEditDart` 3,8 %. Der Zeilenaufbau liegt jetzt vor `Tbody.Render`.
- `alloc_space` direkt: `strings.Builder.WriteString` 26 %, `dartLink` 19 %
  (etwa hälftig `h.A` und `htmx.Attrs`), `net/url.parse` 10 %,
  `Builder.record` 6,6 %. Diese Anteile sind keine Einsparprognose.
- Nächster Benchmark: editierbarer Dart-Link mit Klasse, Titel, `href="#"`,
  `hx-get`, `hx-target`, `hx-swap` und Text. Gegenproben ohne HTMX und als
  nicht editierbarer `span`. Pufferwachstum zuerst untersuchen.

#### Attribut-Builder – 22. Dezember 2026

`BenchmarkAttributes` im Modul `benchmarks` trennt Aufbau, Rendern und
beides zusammen. Beim Rendern eines editierbaren Links kostete der alte
Builder 1.208 B und 12 Allokationen. Nur mehr Platz in beiden Puffern zu
reservieren erhöhte den Bedarf auf 1.248 B (8 Allokationen). Stattdessen:

1. Gemeinsamer Puffer für Element und Erweiterung mit 96 B Reserve:
   880 B, 7 Allokationen.
2. Dazu die ersten acht Attributnamen direkt speichern: 752 B, 5 Allokationen.
3. Einfache lokale Pfade und Fragmente ohne `url.Parse` prüfen: 464 B,
   3 Allokationen. Alle anderen URLs durchlaufen die bisherige Prüfung.

Median aus fünf wechselnden Messpaaren gegen `9106789`, 1 CPU, 125 ms:
Link 3.030 → 1.488 ns, Zeile 10.100 → 6.310 ns, einfacher Span 333 → 365 ns
(weiter 80 B, eine Allokation). In darts-o-mat `c9114dd` mit 350 ms je Fall
und voller Historie: 100 Runden Around the Clock 4,69 → 3,76 ms,
Segmenttraining 4,88 → 4,10 ms. Kurze Spiele zeigen kein einheitliches
Zeitverhalten. Alle 56 HTML-Ausgaben blieben bytegleich.

#### IfFn

**Vorerst normales `if` bevorzugen.** Bei `m.If(ok, build())` führt Go
`build()` immer aus. Nur das Rendern entfällt bei `false`. Ein möglicher
`IfFn(show bool, build func() Component) Component` würde den Builder bei
`false` nie und bei `true` genau einmal beim Aufbau aufrufen. Das ist
bedingter Aufbau, keine erneute Auswertung bei jedem `Render`. Die Closure
selbst wird trotzdem erzeugt; sie kann große Werte einfangen.

Bei teuren, oft ausgeblendeten Teilbäumen kann das gegenüber `m.If` Arbeit
sparen. Ein normales `if` spart dieselbe Arbeit ohne Callback. Wenn `build`
nur `WithContext` zurückgibt, entfällt bei `false` ohnehin schon dessen
Renderarbeit. Bei der langen sichtbaren Spielhistorie ist kein Gewinn durch
`IfFn` zu erwarten.

Erst bei wiederkehrenden, lesbareren Inline-Aufrufern einen Prototyp testen:
`if`, `m.If` und `IfFn` mit sichtbarem und verborgenem Kind, einfacher
Komponente, aufwendig aufgebauter Liste und `WithContext` vergleichen.
Aufrufanzahl, identisches HTML, ns/op, B/op und Allokationen prüfen. Nur
aufnehmen, wenn der Helper reale Views vereinfacht und gegenüber `if` keinen
nennenswerten Mehraufwand verursacht.

### v0.5b – Freundeseite mit Go-Layout

`GOWORK=off go test -run '^$' -bench '^BenchmarkFriends$' -cpu=1 -benchtime=250ms -count=3 ./internal/server/frontend/view`
in darts-o-mat. Median, gleiche Daten vor und nach der Umstellung inklusive
Bibliotheksupdate (`1d2fd2f` → `07e0181`), auf `io.Discard`. Das Layout
kostet bei kurzen Listen mehr, bei 100 Freunden überwiegen die Einsparungen
pro Eintrag. Der Vergleich isoliert die Layoutkosten nicht.

| Freunde | vorher → nachher | B/op | Allokationen/op |
|---:|---:|---:|---:|
| 0 | 47 → 88 µs | 17.699 → 36.546 | 267 → 367 |
| 10 | 159 → 174 µs | 64.915 → 75.284 | 838 → 747 |
| 100 | 1.179 → 855 µs | 489.087 → 423.880 | 5.969 → 4.168 |

### v0.5 – Ausgangsmessung der echten Freundeseite

Temporäres Go-Overlay, zwei kurze Läufe pro Fall, gerundet. Aufbau und Rendern
inklusive Layout nach `io.Discard`, ohne HTTP und Datenbank. Vergleich von
`670748f` (templ) mit `a7d3ec2` (htmlements mit templ-Layout und UI). Die
Werte messen die Integration, nicht isoliert die beiden Bibliotheken.

| Freunde | templ | Pilot | templ KB/op | Pilot KB/op |
|---:|---:|---:|---:|---:|
| 0 | 25 µs | 41 µs | 11 | 18 |
| 10 | 77 µs | 158 µs | 28 | 65 |
| 100 | 498 µs | 1.110 µs | 189 | 492 |

Bei 100 Freunden entfielen im `alloc_space`-Profil 32 % auf
`strings.Builder.WriteString`, 24 % auf `friendItem`, 11 % auf
`markup.Builder.Open` und 8 % auf den Aufbau der Aktionsformulare.
Das sind Allokationsstellen, keine Zuordnung der gesamten Kosten zu Ursachen.

### Bibliotheksbenchmarks

`BenchmarkElementCopy` (linux/amd64, Go 1.27.4): Ein als `m.Component`
gespeichertes `h.Div` ohne ARIA belegt bei der Konvertierung mit `Aria *Aria`
192 B (vorher 256 B), die Kopie eines
bestehenden Interface-Werts benötigt keine weitere Allokation.
`BenchmarkWith` isoliert die Kinder-Slices mit bereits konvertierten Kindern.
Gegenüber `6729aeb` (Median je sechs Läufe, `-cpu=1 -benchtime=200ms`):
ein Kind 104 → 106 ns, zwei Kinder 150 → 115 ns, ein weiteres Kind an ein
vorhandenes anhängen 154 → 116 ns. Bücherliste mit 100 Einträgen insgesamt
401 → 381 µs, unverändert 198.872 B und 1.908 Allokationen. Zeitwerte nur
innerhalb derselben Messreihe vergleichen.

`BenchmarkPage/books=100/htmlements/combined` vor (`1b2a663`) und nach
der Tag-Optimierung: 2.715 → 1.908 Allokationen, 217.648 → 198.872 B/op,
Median aus drei lokalen 350-ms-Läufen 466 → 340 µs. Beim Pilot mit 100
Freunden sank der Aufwand im temporären Overlay von rund 6.070 auf 4.858
Allokationen und von 492 auf 439 KB/op. Keine festen Zeitziele daraus ableiten.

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
