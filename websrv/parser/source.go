package parser

import (
	"fmt"
	"go/ast"
	"go/importer"
	goparser "go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/samuelsih/golib/slicex"
)

// Source is a parsed Go package used for annotated struct discovery.
type Source struct {
	fset    *token.FileSet
	files   []*ast.File
	paths   map[*ast.File]string
	primary string
}

// LoadSource parses the Go files in path.
func LoadSource(path string) (Source, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Source{}, fmt.Errorf("websrv/parser: stat %q: %w", path, err)
	}

	dir := path
	primary := ""

	if !info.IsDir() {
		path = filepath.Clean(path)
		dir = filepath.Dir(path)
		primary = path
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return Source{}, fmt.Errorf("websrv/parser: read directory %q: %w", dir, err)
	}

	entries = slicex.Filter(entries, func(entry os.DirEntry) bool {
		return !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go")
	})

	names := slicex.Transform(entries, func(entry os.DirEntry) string {
		return filepath.Join(dir, entry.Name())
	})

	sort.Strings(names)

	if len(names) == 0 {
		return Source{}, fmt.Errorf("websrv/parser: no Go files in %q", dir)
	}

	src := Source{
		fset:    token.NewFileSet(),
		paths:   make(map[*ast.File]string, len(names)),
		primary: primary,
	}

	for _, name := range names {
		file, err := goparser.ParseFile(src.fset, name, nil, goparser.ParseComments)
		if err != nil {
			return Source{}, fmt.Errorf("websrv/parser: parse %q: %w", name, err)
		}

		src.files = append(src.files, file)
		src.paths[file] = name
	}

	return src, nil
}

// FindStructAtLine returns the first struct declared at or after line.
func (s Source) FindStructAtLine(line int) (*ast.File, *ast.TypeSpec, error) {
	for _, file := range s.files {
		if s.primary != "" && s.paths[file] != s.primary {
			continue
		}

		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}

			if s.fset.Position(gen.End()).Line < line {
				continue
			}

			for _, item := range gen.Specs {
				spec, ok := item.(*ast.TypeSpec)
				if !ok {
					continue
				}

				if _, ok := spec.Type.(*ast.StructType); !ok {
					continue
				}

				return file, spec, nil
			}
		}
	}

	return nil, nil, fmt.Errorf("websrv/parser: annotated struct not found after line %d", line)
}

// TypeInfo type-checks the package that contains file.
func (s Source) TypeInfo(file *ast.File) (*types.Info, *types.Package) {
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}

	files := slicex.Filter(s.files, func(candidate *ast.File) bool {
		return candidate.Name.Name == file.Name.Name
	})

	config := types.Config{
		Importer: importer.Default(),
		Error:    func(error) {},
	}

	pkg, _ := config.Check(file.Name.Name, s.fset, files, info)

	return info, pkg
}
