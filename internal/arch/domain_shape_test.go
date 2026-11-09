package arch

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	rowSuffix    = "Row"
	sqlPackage   = "sql"
	modelPackage = "model"
	modelDir     = "internal/model/"
)

func eachBackendFile(t *testing.T, visit func(file *ast.File, fset *token.FileSet, rel string)) {
	t.Helper()

	root, err := filepath.Abs(repoRoot)
	require.NoError(t, err)

	fset := token.NewFileSet()

	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if _, skip := skippedDirs[entry.Name()]; skip {
				return fs.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}

		file, parseErr := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if parseErr != nil {
			return parseErr
		}

		if ast.IsGenerated(file) {
			return nil
		}

		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}

		visit(file, fset, filepath.ToSlash(rel))

		return nil
	})
	require.NoError(t, walkErr)
}

func eachSignature(file *ast.File, visit func(name string, pos token.Pos, results *ast.FieldList)) {
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			visit(typed.Name.Name, typed.Pos(), typed.Type.Results)
		case *ast.InterfaceType:
			for _, method := range typed.Methods.List {
				signature, ok := method.Type.(*ast.FuncType)
				if ok && len(method.Names) == 1 {
					visit(method.Names[0].Name, method.Pos(), signature.Results)
				}
			}
		}

		return true
	})
}

func typeName(expr ast.Expr) (string, string) {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return typeName(typed.X)
	case *ast.ArrayType:
		return typeName(typed.Elt)
	case *ast.MapType:
		return typeName(typed.Value)
	case *ast.Ident:
		return "", typed.Name
	case *ast.SelectorExpr:
		pkg, _ := typed.X.(*ast.Ident)
		if pkg == nil {
			return "", typed.Sel.Name
		}

		return pkg.Name, typed.Sel.Name
	}

	return "", ""
}

func isSingleEntity(expr ast.Expr) bool {
	star, ok := expr.(*ast.StarExpr)
	if ok {
		expr = star.X
	}

	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	pkg, _ := selector.X.(*ast.Ident)

	return pkg != nil && pkg.Name == modelPackage
}

func TestTheDomainModelHasNoRowTypes(t *testing.T) {
	// given
	var offenders []string

	// when
	eachBackendFile(t, func(file *ast.File, fset *token.FileSet, rel string) {
		if !strings.HasPrefix(rel, modelDir) {
			return
		}

		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.TypeSpec)
			if ok && strings.HasSuffix(spec.Name.Name, rowSuffix) {
				offenders = append(offenders, fmt.Sprintf("%s:%d: %s", rel, fset.Position(spec.Pos()).Line, spec.Name.Name))
			}

			return true
		})
	})

	// then
	assert.Empty(t, offenders, "rows belong to the DAO; name these for what they are and shape them by meaning:\n%s", strings.Join(offenders, "\n"))
}

func TestNothingExportedReturnsARow(t *testing.T) {
	// given
	var offenders []string

	// when
	eachBackendFile(t, func(file *ast.File, fset *token.FileSet, rel string) {
		eachSignature(file, func(name string, pos token.Pos, results *ast.FieldList) {
			if !ast.IsExported(name) || results == nil {
				return
			}

			for _, result := range results.List {
				pkg, returned := typeName(result.Type)
				if pkg != sqlPackage && strings.HasSuffix(returned, rowSuffix) {
					offenders = append(offenders, fmt.Sprintf("%s:%d: %s returns %s", rel, fset.Position(pos).Line, name, returned))
				}
			}
		})
	})

	// then
	assert.Empty(t, offenders, "a repository never returns a row, and a service never sees one:\n%s", strings.Join(offenders, "\n"))
}

func TestNoFunctionHandsBackTwoEntitiesToStitch(t *testing.T) {
	// given
	var offenders []string

	// when
	eachBackendFile(t, func(file *ast.File, fset *token.FileSet, rel string) {
		eachSignature(file, func(name string, pos token.Pos, results *ast.FieldList) {
			if results == nil {
				return
			}

			entities := 0
			for _, result := range results.List {
				if isSingleEntity(result.Type) {
					entities += max(1, len(result.Names))
				}
			}

			if entities > 1 {
				offenders = append(offenders, fmt.Sprintf("%s:%d: %s", rel, fset.Position(pos).Line, name))
			}
		})
	})

	// then
	assert.Empty(t, offenders, "loading one thing returns it whole; do not hand callers two entities to stitch together:\n%s", strings.Join(offenders, "\n"))
}
