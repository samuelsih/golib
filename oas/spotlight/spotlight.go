package spotlight

import (
	_ "embed"
	"html/template"
	"io"
)

// Stoplight Elements web-components bundle and styles, version 9.0.30.
// Source: https://registry.npmjs.org/@stoplight/elements/-/elements-9.0.30.tgz
//
//go:embed web-components.min.js
var webComponentsJS []byte

//go:embed styles.min.css
var stylesCSS []byte

var page = template.Must(template.New("spotlight").Parse(`<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>API Reference</title>
	<link rel="stylesheet" href="{{.StyleURL}}">
	<style>
		html,
		body {
			height: 100%;
			margin: 0;
		}

		elements-api {
			display: block;
			height: 100vh;
		}
	</style>
</head>
<body>
	<elements-api apiDescriptionUrl="{{.SpecURL}}" router="hash" layout="sidebar"></elements-api>
	<script src="{{.ScriptURL}}"></script>
</body>
</html>
`))

type pageData struct {
	ScriptURL string
	StyleURL  string
	SpecURL   string
}

// WritePage writes the Stoplight Elements API reference page.
func WritePage(w io.Writer, scriptURL, styleURL, specURL string) error {
	return page.Execute(w, pageData{ScriptURL: scriptURL, StyleURL: styleURL, SpecURL: specURL})
}

// WriteScript writes the embedded Stoplight Elements web-components bundle.
func WriteScript(w io.Writer) (int, error) {
	return w.Write(webComponentsJS)
}

// WriteStyles writes the embedded Stoplight Elements stylesheet.
func WriteStyles(w io.Writer) (int, error) {
	return w.Write(stylesCSS)
}
