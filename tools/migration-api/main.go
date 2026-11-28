// Command migration-api records the exported source-level declarations of a Go tree.
// It uses only the standard library and does not resolve dependencies or run init functions.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Entry struct {
	Package   string `json:"package"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Signature string `json:"signature"`
	Alias     bool   `json:"alias,omitempty"`
}

func rendered(fset *token.FileSet, n any) string {
	var b strings.Builder
	if err := printer.Fprint(&b, fset, n); err != nil {
		panic(err)
	}
	return b.String()
}
func main() {
	root := flag.String("root", ".", "module root")
	tags := flag.String("tags", "", "comma-separated optional build tags (for example badassitron_m2)")
	flag.Parse()
	ctx := build.Default
	if *tags != "" {
		ctx.BuildTags = strings.Split(*tags, ",")
	}
	dirs := []string{"dec128", "dec128/errors", "dec128/uint128", "dec256", "dec256/uint256", "dec512", "dec512/uint512", "optimus", "withdec128", "withfloat64", "rounding", "decimalerrors"}
	var entries []Entry
	for _, dir := range dirs {
		fset := token.NewFileSet()
		packageDir := filepath.Join(*root, dir)
		files, err := os.ReadDir(packageDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, file := range files {
			name := file.Name()
			if file.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			matches, err := ctx.MatchFile(packageDir, name)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if !matches {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(packageDir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if !d.Name.IsExported() {
						continue
					}
					name := d.Name.Name
					if d.Recv != nil {
						name = rendered(fset, d.Recv.List[0].Type) + "." + name
					}
					entries = append(entries, Entry{dir, "func", name, rendered(fset, d.Type), false})
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							if s.Name.IsExported() {
								entries = append(entries, Entry{dir, "type", s.Name.Name, rendered(fset, s.Type), s.Assign.IsValid()})
							}
						case *ast.ValueSpec:
							for i, n := range s.Names {
								if n.IsExported() {
									sig := ""
									if s.Type != nil {
										sig = rendered(fset, s.Type)
									}
									if len(s.Values) > i {
										sig += " = " + rendered(fset, s.Values[i])
									}
									entries = append(entries, Entry{dir, d.Tok.String(), n.Name, strings.TrimSpace(sig), false})
								}
							}
						}
					}
				}
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Name < b.Name
	})
	if err := json.NewEncoder(os.Stdout).Encode(entries); err != nil {
		panic(err)
	}
}
