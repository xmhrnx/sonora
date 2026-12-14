package keys

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
)

// goxCalls parses individual tr calls because go/parser cannot parse markup.
// The scanner skips comments and treats quoted strings as single tokens.
// Track each opening parenthesis so nested calls are visited independently.
func goxCalls(path string, visit func(*ast.CallExpr)) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	file := token.NewFileSet().AddFile(path, -1, len(src))
	var s scanner.Scanner
	// Giode validates the markup, which can contain non-Go characters.
	s.Init(file, src, func(token.Position, string) {}, 0)
	var start token.Pos
	var stack []token.Pos
	for {
		pos, tok, lit := s.Scan()
		switch tok {
		case token.EOF:
			return nil
		case token.IDENT:
			if lit == "tr" {
				start = pos
			}
		case token.LPAREN:
			stack = append(stack, start)
			start = token.NoPos
		case token.RPAREN:
			if len(stack) == 0 {
				continue
			}
			i := len(stack) - 1
			from := stack[i]
			stack = stack[:i]
			if from.IsValid() {
				expr, err := parser.ParseExpr(string(src[file.Offset(from) : file.Offset(pos)+1]))
				if call, ok := expr.(*ast.CallExpr); ok && err == nil {
					visit(call)
				}
			}
		}
	}
}
