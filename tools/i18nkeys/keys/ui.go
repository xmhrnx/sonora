package keys

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
)

// goKeys collects literal translation keys from Go controllers and GOX views.
func goKeys(dir, root string, add func(text, where string, plural bool)) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := filepath.Ext(path)
		if (ext != ".go" && ext != ".gox") || strings.HasSuffix(path, "_test"+ext) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		collect := func(call *ast.CallExpr) {
			if text, plural, ok := translation(call); ok {
				add(text, rel, plural)
			}
		}
		if ext == ".gox" {
			return goxCalls(path, collect)
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				collect(call)
			}
			return true
		})
		return nil
	})
}

func translation(call *ast.CallExpr) (text string, plural, ok bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false, false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "tr" {
		return "", false, false
	}
	arg := 0
	switch sel.Sel.Name {
	case "T", "N", "Msg":
	case "Bind":
		arg = 1
	default:
		return "", false, false
	}
	if len(call.Args) <= arg {
		return "", false, false
	}
	text, ok = literal(call.Args[arg])
	return text, sel.Sel.Name == "N", ok
}
