package scalar

import (
	_ "embed"
	"html/template"
	"io"
)

// Scalar standalone browser bundle, version 1.87.1.
// Source: https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.87.1/dist/browser/standalone.js
//
//go:embed standalone.js
var standaloneJS []byte

var page = template.Must(template.New("scalar").Parse(`<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>API Reference</title>
</head>
<body>
	<div id="app"></div>
	<script src="{{.ScriptURL}}"></script>
	<script>
		Scalar.createApiReference('#app', {
			url: {{.SpecURL}},
		})
	</script>
</body>
</html>
`))

type pageData struct {
	ScriptURL string
	SpecURL   string
}

// WritePage writes the Scalar API reference page.
func WritePage(w io.Writer, scriptURL, specURL string) error {
	return page.Execute(w, pageData{ScriptURL: scriptURL, SpecURL: specURL})
}

// WriteScript writes the embedded Scalar standalone bundle.
func WriteScript(w io.Writer) (int, error) {
	return w.Write(standaloneJS)
}
