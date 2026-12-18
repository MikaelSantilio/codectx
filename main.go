package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"log"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: go run main.go <path/to/your/go/project>")
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, os.Args[1], nil, 0)
	if err != nil {
		log.Fatal(err)
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		pos := fset.Position(fn.Pos())
		fmt.Printf("%s:%d\t%s\n", pos.Filename, pos.Line, fn.Name.Name)
	}
}