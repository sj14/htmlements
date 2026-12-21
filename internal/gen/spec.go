package main

// Curated subset of https://html.spec.whatwg.org/multipage/indices.html#attributes-3.
// Each field is a Go name followed by its kind (default string). Attribute
// names default to lowercase. Keep URL fields explicit for scheme checks.
var groups = []group{
	{"HTML Head Body Header Footer Main Nav Section Article Aside Address Search Hgroup", ""},
	{"H1 H2 H3 H4 H5 H6 Div P Span Strong Em B I U S Small Sub Sup Mark Code Pre Kbd Samp Var Abbr Cite Bdi Bdo Ruby Rt Rp Wbr Br Hr", ""},
	{"Ul Dl Dt Dd Figure Figcaption Summary Legend Picture Datalist Noscript Dfn Menu Template SelectedContent", ""},
	{"Li", "Value:*int"},
	{"Title", ""},
	{"Details", "Open:bool Name"},
	{"Dialog", "Open:bool"},
	{"Map Slot", "Name"},
	{"Ins Del", "Cite:url DateTime"},
	{"Ol", "Start:*int Reversed:bool Type"},
	{"Blockquote Q", "Cite:url"},
	{"Time", "DateTime"},
	{"A", "Href:url Target Rel Download:*string Hreflang Type ReferrerPolicy"},
	{"Area", "Href:url Target Rel Download:*string Alt:*string Coords Shape ReferrerPolicy"},
	{"Link", "Rel Href:url As Type Media CrossOrigin:*string ReferrerPolicy Integrity FetchPriority Disabled:bool Hreflang Sizes"},
	{"Meta", "Charset Name Content Media"},
	{"Script", "Src:url Type Async:bool Defer:bool CrossOrigin:*string Integrity ReferrerPolicy FetchPriority NoModule:bool"},
	{"Img", "Src:imageurl Alt:always Width:*uint Height:*uint Loading Decoding CrossOrigin:*string ReferrerPolicy FetchPriority IsMap:bool"},
	{"Form", "Method:FormMethod Action:url Name Enctype Autocomplete NoValidate:bool Target Rel"},
	{"Button", "Type:ButtonType Name Value:*string Disabled:bool " + formOverrides},
	{"Input", "Type:InputType Name Value:*string Placeholder Autocapitalize Autocomplete InputMode Pattern:*string Required:bool MinLength:*uint MaxLength:*uint Min Max Step Checked:bool Disabled:bool ReadOnly:bool Multiple:bool Accept List Size:*uint Src:url Alt Width:*uint Height:*uint DirName " + formOverrides},
	{"Select", "Name Required:bool Disabled:bool Multiple:bool Size:*uint Form Autocomplete"},
	{"Optgroup", "Label Disabled:bool"},
	{"Option", "Value:*string Label Selected:bool Disabled:bool"},
	{"Textarea", "Name Placeholder Rows:*uint Cols:*uint MinLength:*uint MaxLength:*uint ReadOnly:bool Required:bool Disabled:bool Autocomplete Form DirName Wrap"},
	{"Output", "For Form Name"},
	{"Label", "For"},
	{"Fieldset", "Name Disabled:bool Form"},
	{"Table Thead Tbody Tfoot Tr Caption", ""},
	{"Td", "ColSpan:*uint RowSpan:*uint Headers"},
	{"Th", "ColSpan:*uint RowSpan:*uint Headers Scope Abbr"},
	{"Col Colgroup", "Span:*uint"},
	{"Progress", "Value Max"},
	{"Meter", "Value Min Max Low High Optimum"},
	{"Canvas", "Width:*uint Height:*uint"},
	{"Video", "Src:url Poster:url CrossOrigin:*string Controls:bool Autoplay:bool Loop:bool Muted:bool Width:*uint Height:*uint Preload:*string Loading PlaysInline:bool"},
	{"Audio", "Src:url CrossOrigin:*string Controls:bool Autoplay:bool Loop:bool Muted:bool Preload:*string Loading"},
	{"Source", "Src:url Type Media Width:*uint Height:*uint"},
	{"Track", "Src:url Kind SrcLang Label Default:bool"},
}

const formOverrides = "Form FormAction:url FormMethod:FormMethod FormNoValidate:bool FormEnctype FormTarget"

const voidTags = "area br col hr img input link meta source track wbr"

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

type enum struct{ Type, Prefix, Values string }

var enums = []enum{
	{"FormMethod", "Method", "Get Post Dialog"},
	{"ButtonType", "Button", "Submit Button Reset"},
	{"InputType", "Input", "Text Email Password Submit Checkbox Radio Hidden Number Range Search URL Tel Date Time File Color Button Reset Image Month Week DatetimeLocal"},
}
