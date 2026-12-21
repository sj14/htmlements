package main

// Curated subset of https://html.spec.whatwg.org/multipage/indices.html#attributes-3.
// Each field is a Go name followed by its kind (default string). Attribute
// names default to lowercase. Keep URL fields explicit for scheme checks.
var groups = []group{
	{"HTML Head Body Header Footer Main Nav Section Article Aside Address", ""},
	{"H1 H2 H3 H4 H5 H6 Div P Span Strong Em B I U S Small Sub Sup Mark Code Pre Kbd Samp Var Abbr Cite Bdi Bdo Ruby Rt Rp Wbr Br Hr", ""},
	{"Ul Dl Dt Dd Figure Figcaption Summary Legend Picture Datalist Noscript", ""},
	{"Li", "Value:*int"},
	{"Title", ""},
	{"Details", "Open:bool"},
	{"Ol", "Start:*int Reversed:bool Type"},
	{"Blockquote Q", "Cite:url"},
	{"Time", "DateTime"},
	{"A", "Href:url Target Rel Download:*string Hreflang Type"},
	{"Area", "Href:url Target Rel Download:*string Alt:*string Coords Shape"},
	{"Link", "Rel Href:url As Type Media CrossOrigin:*string"},
	{"Meta", "Charset Name Content"},
	{"Script", "Src:url Type Async:bool Defer:bool CrossOrigin:*string Integrity"},
	{"Img", "Src:imageurl Alt:always Width:*uint Height:*uint Loading Decoding CrossOrigin:*string"},
	{"Form", "Method:FormMethod Action:url Name Enctype Autocomplete NoValidate:bool Target"},
	{"Button", "Type:ButtonType Name Value:*string Disabled:bool Form FormAction:url FormMethod:FormMethod FormNoValidate:bool"},
	{"Input", "Type:InputType Name Value:*string Placeholder Autocapitalize Autocomplete InputMode Pattern:*string Required:bool MinLength:*uint MaxLength:*uint Min Max Step Checked:bool Disabled:bool ReadOnly:bool Multiple:bool Accept List Form Size:*uint Src:url Alt"},
	{"Select", "Name Required:bool Disabled:bool Multiple:bool Size:*uint Form Autocomplete"},
	{"Optgroup", "Label Disabled:bool"},
	{"Option", "Value:*string Label Selected:bool Disabled:bool"},
	{"Textarea", "Name Placeholder Rows:*uint Cols:*uint MinLength:*uint MaxLength:*uint ReadOnly:bool Required:bool Disabled:bool Autocomplete Form"},
	{"Output", "For Form Name"},
	{"Label", "For"},
	{"Fieldset", "Name Disabled:bool Form"},
	{"Table Thead Tbody Tfoot Tr Caption", ""},
	{"Td", "ColSpan:*uint RowSpan:*uint Headers"},
	{"Th", "ColSpan:*uint RowSpan:*uint Headers Scope Abbr"},
	{"Col Colgroup", "Span:*uint"},
	{"Progress", "Value Max"},
	{"Canvas", "Width:*uint Height:*uint"},
	{"Video", "Src:url Poster:url CrossOrigin:*string Controls:bool Autoplay:bool Loop:bool Muted:bool Width:*uint Height:*uint"},
	{"Audio", "Src:url CrossOrigin:*string Controls:bool Autoplay:bool Loop:bool Muted:bool"},
	{"Source", "Src:url Type Media"},
}

const voidTags = "area br col hr img input link meta source wbr"

// SVG attribute names are case-sensitive. Shared presentation attributes
// live here so the HTML and SVG generators use the same escaping rules.
const presentation = " Fill:paint Stroke:paint StrokeWidth StrokeLinecap StrokeLinejoin StrokeDasharray StrokeOpacity FillOpacity FillRule Opacity PointerEvents Transform"

var svgGroups = []group{
	{"SVG", "Xmlns ViewBox Width Height PreserveAspectRatio"},
	{"G", ""},
	{"Path", "D"},
	{"Circle", "CX CY R"},
	{"Line", "X1 Y1 X2 Y2"},
	{"Rect", "X Y Width Height RX RY"},
	{"Text", "X Y FontSize FontFamily FontWeight TextAnchor DominantBaseline"},
	{"Image", "Href:imageurl X Y Width Height PreserveAspectRatio"},
}

var svgAttrs = map[string]string{
	"ViewBox": "viewBox", "PreserveAspectRatio": "preserveAspectRatio",
	"StrokeWidth": "stroke-width", "StrokeLinecap": "stroke-linecap",
	"StrokeLinejoin": "stroke-linejoin", "StrokeDasharray": "stroke-dasharray",
	"StrokeOpacity": "stroke-opacity", "FillOpacity": "fill-opacity",
	"FillRule": "fill-rule", "PointerEvents": "pointer-events",
	"FontSize": "font-size", "FontFamily": "font-family", "FontWeight": "font-weight",
	"TextAnchor": "text-anchor", "DominantBaseline": "dominant-baseline",
}

var enums = []struct{ Type, Prefix, Values string }{
	{"FormMethod", "Method", "Get Post Dialog"},
	{"ButtonType", "Button", "Submit Button Reset"},
	{"InputType", "Input", "Text Email Password Submit Checkbox Radio Hidden Number Range Search URL Tel Date Time File Color Button Reset Image Month Week DatetimeLocal"},
}
