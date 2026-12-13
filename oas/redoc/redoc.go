package redoc

import (
	_ "embed"
	"html/template"
	"io"
)

// Redoc standalone browser bundle, version 3.3.0.
// Source: https://registry.npmjs.org/redoc/-/redoc-3.3.0.tgz (bundles/redoc.standalone.js)
//
//go:embed standalone.js
var standaloneJS []byte

var page = template.Must(template.New("redoc").Parse(`<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>API Reference</title>
</head>
<body>
	<redoc spec-url="{{.SpecURL}}"></redoc>
	<script type="module" src="{{.ScriptURL}}"></script>
</body>
</html>
`))

type pageData struct {
	ScriptURL string
	SpecURL   string
}

// WritePage writes the Redoc API reference page.
func WritePage(w io.Writer, scriptURL, specURL string) error {
	return page.Execute(w, pageData{ScriptURL: scriptURL, SpecURL: specURL})
}

// WriteScript writes the embedded Redoc standalone bundle.
func WriteScript(w io.Writer) (int, error) {
	return w.Write(standaloneJS)
}
