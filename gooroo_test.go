// Node (render tests): GOOS=js GOARCH=wasm go test ./...
// Browser (DOM tests too): same command with wasmbrowsertest installed as go_js_wasm_exec, see .github/workflows/ci.yml

package gooroo

import (
	"fmt"
	"strings"
	"syscall/js"
	"testing"

	"github.com/Matbabs/Gooroo/dom"
)

type test struct {
	name     string
	function func(t *testing.T)
}

var head js.Value
var body js.Value

var tests = []test{
	{
		"Css",
		func(t *testing.T) {
			path := "./master.css"
			Css(path)
			children := head.Get(dom.JS_CHILDREN)
			last := children.Index(children.Length() - 1)
			if !strings.Contains(last.Get(dom.JS_HREF).String(), "master.css") {
				t.Error("master.css not exist in href")
			}
		},
	},
	{
		"Html void",
		func(t *testing.T) {
			before := body.Get(dom.JS_CHILDREN).Length()
			Html()
			if body.Get(dom.JS_CHILDREN).Length() != before {
				t.Error("Html() without components must not add anything to the body")
			}
		},
	},
	{
		"Html children",
		func(t *testing.T) {
			title := "Test title !"
			paragraph := "Paragraph test"
			Html(
				Div(
					H1(title),
					P(paragraph),
				),
			)
			children := body.Get(dom.JS_CHILDREN)
			div := children.Index(children.Length() - 1).Get(dom.JS_CHILDREN).Index(0)
			h1 := div.Get(dom.JS_CHILDREN).Get("0").Get(dom.JS_INNER_HTML)
			p := div.Get(dom.JS_CHILDREN).Get("1").Get(dom.JS_INNER_HTML)
			if title != h1.String() || paragraph != p.String() {
				t.Error("Innerhtml does not contain expected value")
			}
		},
	},
	{
		"sanitizeHtml",
		func(t *testing.T) {
			str := "<script>TEST</script>"
			sanitizeHtml(&str)
			if strings.Contains(str, "<script>") {
				t.Error("The tag <script> is present")
			}
		},
	},
	{
		"binding on a hidden element",
		func(t *testing.T) {
			// OnClick is evaluated even when o.If hides its element: setBindings must skip it, not panic
			Html(Div(If(false, Button("hidden", OnClick(func(js.Value) {})))))
			setBindings()
			unsetBindings()
		},
	},
	{
		"clearContext",
		func(t *testing.T) {
			clearContext()
			if document.Get(dom.HTML_BODY).Get(dom.JS_INNER_HTML).String() != "" {
				t.Error("Innerhtml is not equal to void")
			}
		},
	},
}

func Test_All(t *testing.T) {

	if document.IsUndefined() {
		t.Skip("Not a browser environment. Skipping.")
	}

	head = document.Get(dom.HTML_HEAD)
	body = document.Get(dom.HTML_BODY)

	for _, test := range tests {
		fmt.Println(fmt.Sprintf("Test: %s", test.name))
		t.Run(test.name, test.function)
	}

}

// Rendering to HTML is pure Go: these run under Node, without a DOM.
func Test_Render(t *testing.T) {
	cases := []struct {
		name string
		got  DomComponent
		want string
	}{
		{"nesting", Div(H1("Title"), P("text")), "<div><h1>Title</h1><p>text</p></div>"},
		{"attributes", Div(ClassName("box"), Id("main")), "<div class='box' id='main'></div>"},
		{"text is escaped", P("<img src=x onerror=alert(1)>"), "<p>&lt;img src=x onerror=alert(1)&gt;</p>"},
		{"attribute quote is escaped", Div(Style("x' onmouseover='alert(1)")), "<div style='x&#39; onmouseover=&#39;alert(1)'></div>"},
		{"if", Div(If(true, P("yes")), If(false, P("no"))), "<div><p>yes</p></div>"},
		{"for", Ul(For([]string{"a", "b"}, func(i int) DomComponent { return Li(Span([]string{"a", "b"}[i])) })), "<ul><li><span>a</span></li><li><span>b</span></li></ul>"},
		{"i is closed", Div(I(ClassName("icon")), Span("x")), "<div><i class='icon'></i><span>x</span></div>"},
		{"grid layout", Div(GridLayout(3, 0, "20px")), "<div style='display: grid;grid-template-columns: repeat(3, 1fr);grid-template-rows: repeat(0, 1fr);gap: 20px'></div>"},
	}
	for _, c := range cases {
		if got := c.got(); got != c.want {
			t.Errorf("%s:\n got  %s\n want %s", c.name, got, c.want)
		}
	}
}

// ClassName and a binding on one element must end up in a single class attribute.
func Test_ClassAndBindingMerge(t *testing.T) {
	html := Button("ok", ClassName("btn"), OnClick(func(js.Value) {}))()
	if strings.Count(html, "class=") != 1 || !strings.Contains(html, "btn'") {
		t.Errorf("expected one merged class attribute, got %s", html)
	}
	unsetBindings()
}
