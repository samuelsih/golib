package parser

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func TestSourceFindStructAtLine(t *testing.T) {
	source := `package sample

type Before struct {
	ID string ` + "`query:\"id\"`" + `
}

//go:generate websrvparser
type BindRequest struct {
	Target string ` + "`path:\"target\"`" + `
}

type After struct{}
`

	path := writeSourceFile(t, source)
	src, err := LoadSource(path)
	assert.NoError(t, err)

	line := strings.Count(source[:strings.Index(source, "//go:generate")], "\n") + 1

	file, spec, err := src.FindStructAtLine(line)
	assert.NoError(t, err)
	assert.NotNil(t, file)
	assert.Equal(t, spec.Name.Name, "BindRequest")

	_, ok := spec.Type.(*ast.StructType)
	assert.True(t, ok)
}

func TestSourceFindStructAtLineNotFound(t *testing.T) {
	source := `package sample

//go:generate websrvparser
type BindRequest struct {
	Target string ` + "`path:\"target\"`" + `
}

// no request struct after this line
`

	path := writeSourceFile(t, source)
	src, err := LoadSource(path)
	assert.NoError(t, err)

	// Use the trailing comment line. The only struct ends before it.
	line := strings.Count(source[:strings.Index(source, "// no request struct")], "\n") + 1

	file, spec, err := src.FindStructAtLine(line)
	assert.NotNil(t, err)
	assert.Nil(t, file)
	assert.Nil(t, spec)
}

func TestSourceTypeInfo(t *testing.T) {
	dir := t.TempDir()

	typesSource := `package sample

type ID string
`
	requestSource := `package sample

//go:generate websrvparser
type Request struct {
	ID ID ` + "`query:\"id\"`" + `
	Name string ` + "`query:\"name\"`" + `
}
`

	err := os.WriteFile(filepath.Join(dir, "types.go"), []byte(typesSource), 0o600)
	assert.NoError(t, err)

	requestPath := filepath.Join(dir, "request.go")
	err = os.WriteFile(requestPath, []byte(requestSource), 0o600)
	assert.NoError(t, err)

	src, err := LoadSource(requestPath)
	assert.NoError(t, err)

	line := strings.Count(requestSource[:strings.Index(requestSource, "//go:generate")], "\n") + 1

	file, spec, err := src.FindStructAtLine(line)
	assert.NoError(t, err)

	info, pkg := src.TypeInfo(file)
	assert.NotNil(t, info)
	assert.NotNil(t, pkg)
	assert.Equal(t, pkg.Name(), "sample")

	structType := spec.Type.(*ast.StructType)
	idType := info.TypeOf(structType.Fields.List[0].Type)

	assert.NotNil(t, idType)
	assert.Equal(t, types.TypeString(idType, Qualifier(pkg)), "ID")
}

func writeSourceFile(t *testing.T, source string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "request.go")
	err := os.WriteFile(path, []byte(source), 0o600)
	assert.NoError(t, err)

	return path
}
