package fieldenforcer

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "fieldenforcer",
	Doc:  "enforces that all struct fields are explicitly set when annotated with // fieldenforcer:enable",
	Run:  run,
}

func run(pass *analysis.Pass) (interface{}, error) {
	for _, file := range pass.Files {
		checkFile(pass, file)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, file *ast.File) {
	enabledLines := make(map[int]bool)
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			if isEnableComment(c.Text) {
				enabledLines[pass.Fset.Position(c.Pos()).Line] = true
			}
		}
	}

	if len(enabledLines) == 0 {
		return
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			line := pass.Fset.Position(node.Pos()).Line
			if enabledLines[line-1] {
				for _, rhs := range node.Rhs {
					checkExpr(pass, rhs)
				}
			}
		case *ast.GenDecl:
			if node.Tok == token.VAR {
				line := pass.Fset.Position(node.Pos()).Line
				if enabledLines[line-1] {
					for _, spec := range node.Specs {
						if vs, ok := spec.(*ast.ValueSpec); ok {
							for _, val := range vs.Values {
								checkExpr(pass, val)
							}
						}
					}
				}
			}
		}
		return true
	})
}

func isEnableComment(text string) bool {
	normalized := strings.TrimPrefix(strings.TrimSpace(text), "//")
	return strings.TrimSpace(normalized) == "fieldenforcer:enable"
}

func checkExpr(pass *analysis.Pass, expr ast.Expr) {
	// Handle &User{...}
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		checkExpr(pass, unary.X)
		return
	}

	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return
	}

	tv, ok := pass.TypesInfo.Types[lit]
	if !ok {
		return
	}

	structType, ok := tv.Type.Underlying().(*types.Struct)
	if !ok {
		return
	}

	setFields := make(map[string]bool)
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if ident, ok := kv.Key.(*ast.Ident); ok {
				setFields[ident.Name] = true
			}
		}
	}

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		if !setFields[field.Name()] {
			pass.Reportf(lit.Pos(), "struct literal missing field %q", field.Name())
		}
	}
}
