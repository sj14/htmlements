package html_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	h "github.com/sj14/htmlements/html"
)

func TestBrowserParsing(t *testing.T) {
	browser := os.Getenv("CHROMIUM")
	if browser == "" {
		t.Skip("set CHROMIUM to the browser executable")
	}
	const text = "\nA & B </title></textarea></noscript><b>"
	var page strings.Builder
	page.WriteString(`<!doctype html><meta charset="utf-8"><base href="https://example.org/">`)
	title, _ := renderChecked(t, h.Title{Text: text}, nil)
	page.WriteString(title)
	page.WriteString("<body>")
	body, _ := renderChecked(t, h.Div{}.With(h.Textarea{Text: text}, h.Noscript{Text: text}), nil)
	page.WriteString(body)
	form, _ := renderChecked(t, h.Form{
		Data: h.Data{"message": `A & "B"`},
		On:   &h.Events{Submit: `return this.dataset.message !== 'A & "B"'`},
	}, nil)
	page.WriteString(form)
	for _, href := range []string{"/a?x=1&y=2", "#top", "../relative", "//example.net", "HTTP://example.org", "https://example.org/a b"} {
		link, _ := renderChecked(t, h.A{Href: href}, nil)
		page.WriteString(link)
	}
	// DOMParser parses HTML with scripting disabled, unlike the live page.
	want, err := json.Marshal(text)
	if err != nil {
		t.Fatal(err)
	}
	page.WriteString(`<script>
	const expected = ` + string(want) + `;
	const fallback = new DOMParser().parseFromString(document.querySelector("div").outerHTML, "text/html");
	const links = [...document.links];
	const checks = {
		canceled: !document.forms[0].dispatchEvent(new Event("submit", {cancelable: true})),
		title: document.querySelector("title").textContent === expected,
		textarea: document.querySelector("textarea").value === expected,
		noscript: document.querySelector("noscript").textContent.includes("&lt;b&gt;"),
		fallback: fallback.querySelector("noscript").textContent === expected,
		links: links.length === 6 && links.every(a => ["http:", "https:"].includes(a.protocol)),
		query: links[0].search === "?x=1&y=2"
	};
	document.body.textContent = JSON.stringify(checks);
	if (Object.values(checks).every(Boolean)) document.body.id = "passed";
	</script>`)
	dir := t.TempDir()
	path := filepath.Join(dir, "page.html")
	if err := os.WriteFile(path, []byte(page.String()), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser, "--headless", "--user-data-dir="+dir, "--dump-dom", path)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), `<body id="passed">`) {
		t.Fatalf("browser check: %v\n%s", err, out)
	}
}
