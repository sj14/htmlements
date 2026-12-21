package markup

// An unexported type accepts untyped string constants but prevents accidental
// assignment of ordinary string variables to executable attributes.
type handler string

// Events contains trusted inline JavaScript. Keep dynamic values in Data
// and read them through this.dataset. Empty handlers are omitted.
type Events struct {
	Click, DblClick                     handler
	Change, Input, Submit, Reset        handler
	Focus, Blur                         handler
	KeyDown, KeyUp                      handler
	PointerDown, PointerUp, PointerMove handler
	Load, Error                         handler
}

func (b *Builder) Events(on *Events) {
	if on == nil {
		return
	}
	b.Add("onclick", string(on.Click))
	b.Add("ondblclick", string(on.DblClick))
	b.Add("onchange", string(on.Change))
	b.Add("oninput", string(on.Input))
	b.Add("onsubmit", string(on.Submit))
	b.Add("onreset", string(on.Reset))
	b.Add("onfocus", string(on.Focus))
	b.Add("onblur", string(on.Blur))
	b.Add("onkeydown", string(on.KeyDown))
	b.Add("onkeyup", string(on.KeyUp))
	b.Add("onpointerdown", string(on.PointerDown))
	b.Add("onpointerup", string(on.PointerUp))
	b.Add("onpointermove", string(on.PointerMove))
	b.Add("onload", string(on.Load))
	b.Add("onerror", string(on.Error))
}
