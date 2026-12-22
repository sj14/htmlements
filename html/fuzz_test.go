package html_test

import (
	"errors"
	"html"
	"regexp"
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func renderChecked(t *testing.T, node m.Component, allowed error) (string, bool) {
	t.Helper()
	var out strings.Builder
	if err := node.Render(t.Context(), &out); err != nil {
		if !errors.Is(err, allowed) || out.Len() != 0 {
			t.Fatalf("rendered %q with error %v", out.String(), err)
		}
		return "", false
	}
	return out.String(), true
}

func FuzzText(f *testing.F) {
	f.Add("</title></textarea></noscript><b>&")
	f.Add("\r\nfirst line")
	f.Add(`"'&lt;`)
	f.Fuzz(func(t *testing.T, value string) {
		text := html.EscapeString(value)
		textarea := text
		if strings.HasPrefix(value, "\r") || strings.HasPrefix(value, "\n") {
			textarea = "\n" + text
		}
		got, _ := renderChecked(t, m.Fragment(
			h.Title{Text: value}, h.Textarea{Text: value}, h.Noscript{Text: value},
		), nil)
		want := "<title>" + text + "</title><textarea>" + textarea + "</textarea><noscript>" + text + "</noscript>"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func FuzzAttributes(f *testing.F) {
	f.Add("sound-id", `"'<&>`)
	f.Add("hx-post", "/")
	f.Add("href", "")
	f.Add(`bad name`, "x")
	namePattern := regexp.MustCompile(`^[a-z0-9-]+$`)
	f.Fuzz(func(t *testing.T, name, value string) {
		escaped := html.EscapeString(value)
		got, _ := renderChecked(t, h.Input{Value: &value}, nil)
		if got != `<input value="`+escaped+`">` {
			t.Fatalf("unexpected input: %q", got)
		}
		for _, tc := range []struct {
			node h.Div
			attr string
			err  error
		}{
			{h.Div{Data: h.Data{name: value}}, "data-" + name, h.ErrDataName},
			{h.Div{Ext: h.Extra{name: value}}, name, m.ErrAttributeName},
		} {
			got, ok := renderChecked(t, tc.node, tc.err)
			if !ok {
				continue
			}
			if !namePattern.MatchString(name) || strings.HasPrefix(tc.attr, "data-hx-") ||
				strings.HasPrefix(tc.attr, "data-sse-") || strings.HasPrefix(tc.attr, "on") ||
				got != `<div `+tc.attr+`="`+escaped+`"></div>` {
				t.Fatalf("unexpected attribute: %q", got)
			}
		}
	})
}

func FuzzURL(f *testing.F) {
	for _, s := range []string{"#", "#board", "/games/1/darts/123", "/a%zz", "/a?b=1&c=2", "HTTPS://example.org", "//example.org", "mailto:a", "\tcustom:x", "a\nb:c"} {
		f.Add(s)
	}
	scheme := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	strip := strings.NewReplacer("\t", "", "\n", "", "\r", "")
	f.Fuzz(func(t *testing.T, value string) {
		link, ok := renderChecked(t, h.A{Href: value}, h.ErrUnsafeURL)
		button, extOK := renderChecked(t, h.Button{Ext: htmx.Attrs{Post: value}}, h.ErrUnsafeURL)
		if ok != extOK {
			t.Fatal("HTML and HTMX disagree on URL acceptance")
		}
		if !ok || value == "" {
			return
		}
		// Browser URL parsing strips leading C0 controls and spaces, then
		// removes ASCII tabs and newlines before recognizing a scheme.
		normalized := strip.Replace(strings.TrimLeftFunc(value, func(r rune) bool { return r <= ' ' }))
		switch strings.ToLower(scheme.FindString(normalized)) {
		case "", "http:", "https:":
		default:
			t.Fatalf("unexpected scheme in %q", value)
		}
		escaped := html.EscapeString(value)
		if link != `<a href="`+escaped+`"></a>` || button != `<button hx-post="`+escaped+`"></button>` {
			t.Fatalf("unexpected URL output: %q, %q", link, button)
		}
	})
}

func FuzzStyle(f *testing.F) {
	f.Add("--size", "1.5rem")
	f.Add("--delay", "-100ms")
	f.Add("--x", "1;color:red")
	f.Add("bad name", "0")
	declaration := regexp.MustCompile(`^<div style="--[a-zA-Z_][a-zA-Z0-9_-]*:-?[0-9.]+[a-z%]*"></div>$`)
	f.Fuzz(func(t *testing.T, name, value string) {
		style := &h.Style{Vars: map[string]string{name: value}}
		got, ok := renderChecked(t, h.Div{Style: style}, h.ErrInvalidStyle)
		if ok && !(value == "" && got == "<div></div>") && !declaration.MatchString(got) {
			t.Fatalf("unexpected CSS declaration: %q", got)
		}
	})
}
