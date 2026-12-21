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

Das Unterpaket `html` bietet Funktionen für einfache Elemente, Attribut-Structs
mit `With` für konfigurierte Elemente und Structs ohne `With` für leere Elemente
wie `input`. Im Beispiel steht `h` für `htmlements/html`.

```go
func UserCard(user User) htmlements.Component {
    return h.DivAttrs{Class: "card"}.With(
        h.H2(h.Text(user.Name)),
        h.AAttrs{Href: user.URL}.With(h.Text("Profil")),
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
    return h.Div(htmlements.Each(users, UserCard))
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
`Ul(Div(...))` bleibt damit kompilierbar. Dafür muss etwa `UserItem` keinen
speziellen `ListItem`-Rückgabetyp offenlegen.

### Entscheidungen vor dem Generator

- **Attribute:** `DivAttrs{Href: ...}` soll nicht kompilieren. Globale Attribute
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
├── html/                 # Text, Elemente, Attributtypen, Konstanten
├── internal/
│   ├── escape/           # kontextabhängige Ausgabe
│   └── gen/              # Generator für Bibliotheksentwickler
├── spec/                 # normalisierte HTML-Metadaten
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
nachvollziehbar in `spec/` pflegen.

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
| v0.4 | Benchmarks, Optimierung, Fuzzing, API-Überarbeitung | 22–35 |
| v1.0 | Stabile API, Dokumentation, Sicherheitsprüfung, CI und Releases | 28–52 |

Außerhalb von v1.0 liegen eigene CSS- und JavaScript-Sprachen, clientseitige
Reaktivität, virtueller DOM, Komponenten-State, Hot Reload, Router und eigene
Editor-Werkzeuge. SVG und Alpine.js bei der Erweiterbarkeit berücksichtigen.
