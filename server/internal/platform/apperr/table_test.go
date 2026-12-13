package apperr

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

// A constant without a line in the table would silently answer 500.
func TestEveryDeclaredCodeIsInTheTable(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "apperr.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	declared := 0
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if ident, ok := spec.Type.(*ast.Ident); !ok || ident.Name != "Code" {
			return true
		}
		for _, value := range spec.Values {
			literal, ok := value.(*ast.BasicLit)
			if !ok {
				t.Fatalf("code %s is not a string literal", spec.Names[0])
			}
			code, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			declared++
			if _, listed := table[Code(code)]; !listed {
				t.Errorf("%s has no line in the table", code)
			}
		}
		return true
	})
	if declared == 0 || declared != len(table) {
		t.Fatalf("%d codes declared, %d lines in the table", declared, len(table))
	}
}
