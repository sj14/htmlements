package html

import (
	"maps"
	"slices"

	"github.com/sj14/htmlements"
)

// Extra supplies plain HTML attributes not yet covered by element fields.
// Use fixed, lowercase names and only text-valued or boolean attributes.
// Values are escaped. Use "" for a present boolean and omit it for false.
// Extra cannot determine the semantics of unknown attributes.
type Extra map[string]string

func (attrs Extra) WriteAttributes(w htmlements.AttributeWriter) error {
	for _, name := range slices.Sorted(maps.Keys(attrs)) {
		w.HTML(name, attrs[name])
	}
	return nil
}
