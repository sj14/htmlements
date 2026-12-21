package html

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"strings"

	"github.com/sj14/htmlements"
)

// Limit paint to solid colors. In particular, do not accept CSS url() references.
func (b *attributes) paint(name, value string) {
	if value == "" {
		return
	}
	if !hexColor.MatchString(value) && !colorKeyword(value) {
		b.err = ErrInvalidStyle
		return
	}
	b.value(name, value)
}

func colorKeyword(value string) bool {
	for _, c := range value {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			return false
		}
	}
	return true
}

// PNG embeds pixels as a PNG in an SVG image, replacing Href. Only the
// encoder can produce the data URL; ordinary hrefs retain their URL checks.
func (a Image) PNG(src image.Image) htmlements.Component {
	if src == nil {
		return renderError{errors.New("html: missing PNG image")}
	}
	a.Href = ""
	open, err := a.opening()
	if err != nil {
		return renderError{err}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, src); err != nil {
		return renderError{err}
	}
	prefix := strings.TrimSuffix(string(open), ">") + ` href="data:image/png;base64,`
	return text(prefix + base64.StdEncoding.EncodeToString(data.Bytes()) + `"></image>`)
}
