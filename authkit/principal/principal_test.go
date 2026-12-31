package principal_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// typeCheck compiles, in memory, a program that passes value where a platform role is expected.
func typeCheck(t *testing.T, value string) error {
	t.Helper()
	source := `package main

import "github.com/Chezrush/AREA/authkit/principal"

// TeamRole stands for the roles of a team (ADR 0020), which are a type of their own.
type TeamRole string

const TeamOwner TeamRole = "owner"

func main() { principal.Principal{}.Has(` + value + `) }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	_, err = config.Check("main", fset, []*ast.File{file}, nil)
	return err
}

func TestATeamRoleIsNotAPlatformRole(t *testing.T) {
	if err := typeCheck(t, "principal.Owner"); err != nil {
		t.Fatalf("the platform owner does not compile: %v", err)
	}
	err := typeCheck(t, "TeamOwner")
	if err == nil || !strings.Contains(err.Error(), "cannot use TeamOwner") {
		t.Fatalf("a team owner passed as a platform role: %v, want a type error", err)
	}
}
