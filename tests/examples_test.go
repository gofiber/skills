// Package tests type-checks the Go examples of the skills against the Fiber release in go.mod.
package tests

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	_ "github.com/gofiber/fiber/v3" // the release the examples are checked against
)

const fiberPath = "github.com/gofiber/fiber/v3"

var (
	goBlock  = regexp.MustCompile("(?s)```go\n(.*?)```")
	goImport = regexp.MustCompile(`(?m)^import .*$`)
	// A snippet may leave out what the reader has to supply, such as a handler or a variable it does not use.
	incomplete = regexp.MustCompile(`^undefined: \w+$|^declared and not used: |^missing return$`)

	stdlib = map[string]string{
		"bytes": "bytes", "context": "context", "errors": "errors", "http": "net/http", "httptest": "net/http/httptest",
		"log": "log", "strings": "strings", "time": "time",
	}
)

func TestExamples(t *testing.T) {
	files, err := filepath.Glob("../plugins/*/skills/*/SKILL.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no skills found: %v", err)
	}
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		out, err := exec.Command("go", "list", "-export", "-f", "{{.Export}}", path).Output()
		if err != nil {
			return nil, err
		}
		return os.Open(strings.TrimSpace(string(out)))
	})

	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, block := range goBlock.FindAllSubmatchIndex(text, -1) {
			line := 1 + strings.Count(string(text[:block[2]]), "\n")
			name := fmt.Sprintf("%s:%d", filepath.Base(filepath.Dir(file)), line)
			t.Run(name, func(t *testing.T) {
				for _, msg := range check(fset, imp, name, string(text[block[2]:block[3]])) {
					t.Error(msg)
				}
			})
		}
	}
}

// check returns what is wrong with a block, which is a whole file, declarations or statements of a handler.
func check(fset *token.FileSet, imp types.Importer, name, code string) []string {
	if !strings.HasPrefix(code, "package ") {
		head := "package example\n" + strings.Join(goImport.FindAllString(code, -1), "\n") + "\n"
		code = goImport.ReplaceAllString(code, "")
		if _, err := parser.ParseFile(fset, name, head+code, 0); err != nil {
			code = "func _(app *fiber.App, c fiber.Ctx) error {\n" + code + "\n}"
		}
		code = head + code
	}
	file, err := parser.ParseFile(fset, name, code, 0)
	if err != nil {
		return []string{err.Error()}
	}
	addImports(file)

	var problems []string
	conf := types.Config{Importer: imp, Error: func(err error) {
		if msg := err.(types.Error).Msg; !incomplete.MatchString(msg) {
			problems = append(problems, msg)
		}
	}}
	_, _ = conf.Check(name, fset, []*ast.File{file}, nil)
	return problems
}

// addImports declares the packages a snippet uses without importing them.
func addImports(file *ast.File) {
	seen := map[string]bool{}
	for _, spec := range file.Imports {
		seen[strings.Trim(spec.Path.Value, `"`)] = true
	}
	for _, id := range file.Unresolved {
		path := stdlib[id.Name]
		if id.Name == "fiber" {
			path = fiberPath
		} else if path == "" {
			path = fiberPath + "/middleware/" + id.Name
			if _, err := build.Import(path, ".", build.FindOnly); err != nil {
				continue
			}
		}
		if !seen[path] {
			seen[path] = true
			spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: fmt.Sprintf("%q", path)}}
			file.Decls = append([]ast.Decl{&ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{spec}}}, file.Decls...)
		}
	}
}
