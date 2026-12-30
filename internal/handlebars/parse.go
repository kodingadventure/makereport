package handlebars

import (
	"fmt"
	"strings"

	"github.com/aymerick/raymond"
	"github.com/aymerick/raymond/ast"
	"github.com/aymerick/raymond/lexer"
	"github.com/aymerick/raymond/parser"
)

// maxNesting is how deep subexpressions and blocks may nest in one template.
// raymond parses them recursively, and a Go stack overflow is a fatal error
// that no recover can stop, so deeper templates must never reach its parser.
const maxNesting = 200

// Parse is raymond.Parse for templates from untrusted callers: it returns an
// error for a template that nests too deep or makes the parser panic.
func Parse(source string) (tpl *raymond.Template, err error) {
	defer recoverPanic(&err)
	if err := checkNesting(source); err != nil {
		return nil, err
	}
	return raymond.Parse(source)
}

// ParseAST is Parse for callers that walk the syntax tree.
func ParseAST(source string) (program *ast.Program, err error) {
	defer recoverPanic(&err)
	if err := checkNesting(source); err != nil {
		return nil, err
	}
	return parser.Parse(source)
}

func checkNesting(source string) error {
	// Every level needs a "(" or a "{{", so most templates skip the scan.
	if strings.Count(source, "(")+strings.Count(source, "{{") <= maxNesting {
		return nil
	}

	// blocks holds the levels each open block adds: one, plus one for each of
	// its {{else if}} branches, which raymond nests inside each other.
	var blocks []int
	blockDepth, exprDepth, deepest, line := 0, 0, 0, 0

	// Read to the end even after the limit: the lexer runs in a goroutine that
	// only stops when all its tokens are taken.
	lex := lexer.Scan(source)
	for {
		tok := lex.NextToken()
		switch tok.Kind {
		case lexer.TokenOpenBlock, lexer.TokenOpenInverse:
			blocks = append(blocks, 1)
			blockDepth++
		case lexer.TokenOpenInverseChain:
			if len(blocks) > 0 {
				blocks[len(blocks)-1]++
				blockDepth++
			}
		case lexer.TokenOpenEndBlock:
			if len(blocks) > 0 {
				blockDepth -= blocks[len(blocks)-1]
				blocks = blocks[:len(blocks)-1]
			}
		case lexer.TokenOpenSexpr:
			exprDepth++
		case lexer.TokenCloseSexpr:
			exprDepth--
		case lexer.TokenClose, lexer.TokenCloseUnescaped, lexer.TokenCloseRawBlock:
			exprDepth = 0
		}
		if depth := blockDepth + exprDepth; depth > deepest {
			deepest = depth
			if line == 0 && depth > maxNesting {
				line = tok.Line
			}
		}
		if tok.Kind == lexer.TokenEOF || tok.Kind == lexer.TokenError {
			break
		}
	}
	if deepest > maxNesting {
		return fmt.Errorf("line %d: blocks and subexpressions nest deeper than %d levels", line, maxNesting)
	}
	return nil
}
