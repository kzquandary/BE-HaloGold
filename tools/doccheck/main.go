package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// finding describes one declaration that is missing a GoDoc-style comment.
type finding struct {
	File string
	Line int
	Kind string
	Name string
}

// main runs the documentation audit and exits non-zero when a declaration lacks
// a comment or a package lacks package-level documentation.
func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	findings, declarations, err := inspect(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(findings) > 0 {
		for _, item := range findings {
			fmt.Fprintf(os.Stderr, "%s:%d: missing comment for %s %s\n", item.File, item.Line, item.Kind, item.Name)
		}
		fmt.Fprintf(os.Stderr, "documentation check failed: %d finding(s)\n", len(findings))
		os.Exit(1)
	}
	fmt.Printf("Go documentation check passed: %d declarations documented.\n", declarations)
}

// inspect parses every project Go file and checks functions, methods, types,
// named constants, named variables, interface methods, and package documentation.
func inspect(root string) ([]finding, int, error) {
	fileSet := token.NewFileSet()
	var findings []finding
	declarations := 0
	packagesWithDocs := map[string]bool{}
	packagesSeen := map[string]bool{}

	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "vendor" || name == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		directory := filepath.Dir(path)
		packageKey := directory + ":" + file.Name.Name
		packagesSeen[packageKey] = true
		if file.Doc != nil {
			packagesWithDocs[packageKey] = true
		}

		for _, declaration := range file.Decls {
			switch typed := declaration.(type) {
			case *ast.FuncDecl:
				declarations++
				if typed.Doc == nil {
					findings = append(findings, newFinding(fileSet, path, typed.Pos(), "function", typed.Name.Name))
				}
			case *ast.GenDecl:
				for _, spec := range typed.Specs {
					switch item := spec.(type) {
					case *ast.TypeSpec:
						declarations++
						if typed.Doc == nil && item.Doc == nil {
							findings = append(findings, newFinding(fileSet, path, item.Pos(), "type", item.Name.Name))
						}
						if interfaceType, ok := item.Type.(*ast.InterfaceType); ok {
							for _, method := range interfaceType.Methods.List {
								if len(method.Names) == 0 {
									continue
								}
								declarations++
								if method.Doc == nil {
									findings = append(findings, newFinding(fileSet, path, method.Pos(), "interface method", method.Names[0].Name))
								}
							}
						}
					case *ast.ValueSpec:
						for _, name := range item.Names {
							if name.Name == "_" {
								continue
							}
							declarations++
							if typed.Doc == nil && item.Doc == nil {
								findings = append(findings, newFinding(fileSet, path, item.Pos(), typed.Tok.String(), name.Name))
							}
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	for packageKey := range packagesSeen {
		if !packagesWithDocs[packageKey] {
			parts := strings.SplitN(packageKey, ":", 2)
			findings = append(findings, finding{File: parts[0], Line: 1, Kind: "package", Name: parts[1]})
		}
	}
	return findings, declarations, nil
}

// newFinding converts an AST position into a human-readable audit finding.
func newFinding(fileSet *token.FileSet, path string, position token.Pos, kind, name string) finding {
	location := fileSet.Position(position)
	return finding{File: path, Line: location.Line, Kind: kind, Name: name}
}
