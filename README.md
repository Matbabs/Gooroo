<p align="center">
  <img src="docs/assets/banner.svg" alt="Gooroo: React-style web UIs in pure Go, compiled to WebAssembly" width="880">
</p>

<p align="center">
  <b>A frontend framework in Go: components, hooks and two-way binding, compiled to WebAssembly. No JavaScript to write.</b>
</p>

<p align="center">
  <a href="https://github.com/Matbabs/Gooroo/actions/workflows/ci.yml"><img src="https://github.com/Matbabs/Gooroo/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://pkg.go.dev/github.com/Matbabs/Gooroo"><img src="https://pkg.go.dev/badge/github.com/Matbabs/Gooroo.svg" alt="Go Reference"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/Matbabs/Gooroo" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license"></a>
</p>

<p align="center">
  <a href="https://matbabs.github.io/Gooroo/"><b>Live demo</b></a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#quickstart">Quickstart</a> ·
  <a href="#api-tour">API tour</a> ·
  <a href="#design-choices-and-limits">Design choices and limits</a>
</p>

<p align="center">
  <img src="docs/assets/demo.gif" alt="The example app: typing updates the store on every keystroke; clicking the button commits the state" width="640">
</p>

<p align="center"><sub>The <a href="example/">example app</a> running in Chrome. The store follows every keystroke. The state changes only on click.</sub></p>

## Why Gooroo

- **Framework design from first principles.** A component model, a render loop and React-style hooks (`UseState`, `UseEffect`, `UseMemo`, `UseCallback`) in ~600 lines of Go, with no virtual-DOM library underneath.
- **Go's type system on the frontend.** Components are plain functions returning `DomComponent`. Children and attributes compose through variadic arguments. Text helpers are generic (`P[T string | int | ...]`).
- **Go concurrency as the scheduler.** A buffered channel serialises re-renders triggered from JavaScript event callbacks.
- **Safe by construction.** All text and attribute values are HTML-escaped before they reach `innerHTML`. A regression test checks it.
- **Measured trade-offs.** Same app built with the standard Go compiler and with TinyGo, sizes below.

## How it works

```mermaid
flowchart LR
    subgraph Go["Go (WebAssembly)"]
        R["o.Render(ctx)"] -->|wait| C{{"state chan"}}
        C --> X["clear body<br/>release old callbacks"]
        X --> F["ctx(): components run,<br/>hooks read the store"]
        F --> H["DomComponent tree<br/>→ escaped HTML string"]
        H --> B["bind listeners<br/>restore focus"]
        B -->|loop| R
    end
    subgraph Browser
        D["DOM"]
        E["keyup / change / click"]
    end
    H -->|innerHTML| D
    B -->|addEventListener| D
    E -->|js.FuncOf callback| S["setState / OnChange<br/>updates store"]
    S -->|"state <- true"| C
```

1. **Components are closures.** `o.Div(o.ClassName("box"), o.P("hi"))` builds a `func() string`. Attribute helpers return a marked fragment (`@@class='box'`) that the parent tag lifts into its opening tag. Everything else becomes children.
2. **Hooks are keyed by call site.** `UseState` uses `runtime.Caller` to key its slot in a global store as `file.go#line`, so the same call returns the same value on every render. This is how React's "rules of hooks" map onto Go.
3. **Bindings ride on a generated class.** `OnClick` / `OnChange` register a `js.FuncOf` under the same call-site key and tag the element with it as a CSS class. After each render the loop finds each element, attaches its listeners, writes back input values and restores focus.
4. **Every state change re-renders the whole tree.** A `setState` call pushes onto a channel of capacity 1. The loop clears the body, releases the previous callbacks, re-runs the context and re-binds.

```mermaid
sequenceDiagram
    participant U as User
    participant JS as Browser event
    participant G as Gooroo (Go)
    U->>JS: types "A"
    JS->>G: keyup callback
    G->>G: *value = target.value, mark store slot changed
    G->>G: state <- true
    G->>JS: clear body, innerHTML = new tree
    G->>JS: re-attach listeners, focus() the input
    G->>G: UseEffect runs if its deps changed
```

## Results

Bundle size of the [example app](example/), measured on this repo:

| Compiler | `main.wasm` | gzip -9 |
|---|---:|---:|
| Go 1.27.5 (`build_from_go.sh`) | 2.75 MB | 786 KB |
| TinyGo 0.30.0 (`build_from_tinygo.sh`) | 224 KB | 90 KB |

TinyGo cuts the download about 9×. The standard toolchain builds faster and supports the whole language.

Tests: render tests run under Node in CI, with no browser (`Test_Render`, `Test_ClassAndBindingMerge`). The DOM tests (`Test_All`) skip there and pass in Chrome.

## Quickstart

Requirements: Go ≥ 1.21, Python 3 (or any static file server).

```bash
git clone https://github.com/Matbabs/Gooroo && cd Gooroo
./example/build_from_go.sh                 # copies wasm_exec.js, builds example/main.wasm
python3 -m http.server -d example 8080     # open http://localhost:8080
```

Run the tests (Go ships a Node-based runner for `js/wasm`):

```bash
export PATH="$(go env GOROOT)/lib/wasm:$PATH"
GOOS=js GOARCH=wasm go test ./...
```

Use it in your own module:

```bash
go get github.com/Matbabs/Gooroo
```

```go
package main

import o "github.com/Matbabs/Gooroo"

func main() {
	o.Render(func() {
		o.Html(o.Div(o.H1("Hello from Go")))
	})
}
```

For hot reload during development, `example/.air.toml` rebuilds on save with [air](https://github.com/air-verse/air).

## API tour

### Components and props

```go
func App() o.DomComponent {
	o.Css("master.css") // appended to <head> once

	return o.Div(o.ClassName("page"),
		o.H1("Hello World"),
		o.Ul(
			o.Li(o.Span("Item 1")),
			o.Li(o.Span("Item 2")),
		),
		Card("a prop"), // your own component: any func returning o.DomComponent
	)
}

func Card(text string) o.DomComponent {
	return o.Div(o.Style("padding: 16px"), o.P(text))
}
```

Tags: `Div P Span H1–H4 A Ul Li Table Tr Th Td Form Input TextArea Select Option Button Img I Br Hr`.
Attributes: `ClassName Style Href Src Value Id Type Placeholder Title`.
Layout: `FlexLayout(flow, justify, align, gap)` and `GridLayout(columns, rows, gap)`.

### Conditions and loops

```go
animals := []string{"Cat", "Dog", "Bird"}

o.Div(
	o.If(loggedIn, o.P("Welcome back")),
	o.For(animals, func(i int) o.DomComponent { return o.P(animals[i]) }),
)
```

### Events and two-way binding

```go
name, setName := o.UseState("Paul")

o.Div(
	o.Input(o.OnChange(name)),                 // *name follows the input on every keystroke
	o.Button("Save", o.OnClick(func(e js.Value) {
		setName(*name)                         // commit: re-render and fire effects on name
	})),
	o.P((*name).(string)),
)
```

`OnChange(ptr, callbacks...)` writes the input value into a `UseState` pointer and re-renders. `OnClick(callbacks...)` passes the raw JS event.

### Hooks

```go
a, setA := o.UseState("A")

o.UseEffect(func() { fmt.Println("every render") })
o.UseEffect(func() { fmt.Println("a changed") }, a)

double := o.UseMemo(func() any { return expensive(*a) }, a)            // recomputed when a changes
log := o.UseCallback(func(x ...any) any { return fmt.Sprint(x...) }, a) // *log is stable until a changes
```

## Project structure

```text
gooroo.go              public API: render loop, hooks, tags, attributes, bindings
gooroo_test.go         render tests (Node) + DOM tests (browser)
dom/dom.go             HTML / CSS / JS name constants
utils/utils.go         generic map and string helpers
example/               demo app (deployed to GitHub Pages by CI)
  components/App.go      form with UseState, UseEffect, two-way binding
  build_from_go.sh       standard Go build
  build_from_tinygo.sh   TinyGo build (~9× smaller)
.github/workflows/     CI: vet, tests, example build, Pages deploy
```

## Design choices and limits

Gooroo explores how far plain Go can go as a frontend framework. These limits follow from its design:

- **Full re-render, no diffing.** Each state change replaces `body.innerHTML` and re-attaches listeners. This is simple and predictable, and fine for forms and dashboards. A long list typed into on every keystroke would call for a keyed diff.
- **Hooks and bindings are keyed by `file:line`.** That needs no hook ordering rules, but a hook or `OnClick` called in a loop shares one slot across iterations. In a `For`, only the first element gets the handler. Two components with the same file name and line in different packages collide.
- **One app per page.** The store, the bindings and the render channel are package-level globals.
- **Binary size.** The standard Go runtime weighs ~2.7 MB. Use TinyGo for production-size bundles.
- **Text is text.** `P("<b>hi</b>")` shows the tags literally. There is no raw-HTML escape hatch, on purpose.

## License

[MIT](LICENSE) © Matisse Babonneau
