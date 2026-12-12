// Package novaluemutation reports code that changes a value, or could: an
// assignment inside one, an address of its storage, and a pointer to a type
// that holds one.
//
// Values, value types and the types that hold a value are those the
// structroles library classifies: a project value struct, or a project
// named type whose underlying type is basic or an array of value-safe
// elements, and the unnamed arrays, slices, maps, chans and structs that
// hold one.
//
// It reports:
//   - an assignment (=, an operator assignment, ++, --, a range clause that
//     assigns) whose target is reached from a value by field selection or
//     array indexing, through any parentheses, embedded fields or pointer
//     dereference, and an assignment through a pointer to a value, *p = v.
//     It reports these in the type's own package and parse function, and on
//     copies, too. Assigning a whole variable, or replacing an element of a
//     slice or a field of a shell, is allowed;
//   - taking the address of storage inside a value, &v.Port, slicing an
//     array that is, or is inside, a value, and calling a method with a
//     pointer receiver on storage inside a value, which takes its address;
//   - a pointer to a type that holds a value, wherever it is made or named:
//     a pointer type written anywhere (*Config in a field, parameter,
//     result, variable, conversion, type argument or method receiver), &x
//     where x holds a value, new(T), and a call whose result is such a
//     pointer only because the callee was instantiated with a value
//     (Ptr(cfg), atomic.Pointer[Config].Load()).
//
// A pointer is reported once, where it is written or made, and not at each
// later use of a variable of its type. A pointer-receiver method on a value
// type is reported at its receiver, not at each call.
//
// The standard library's own packages have no project types, so nothing in
// them is reported.
package novaluemutation

import (
	"errors"
	"flag"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// NewAnalyzer returns the analyzer. structrolesAnalyzer is the analyzer structroles.NewAnalyzer returns.
// A program that runs this analyzer beside others built on struct-roles
// passes each of them the same one, since only one analyzer in a program
// may register struct-roles' fact type.
func NewAnalyzer(structrolesAnalyzer *analysis.Analyzer) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "novaluemutation",
		Doc:              `reports code that changes a value or could: an assignment inside one, an address of its storage, and a pointer to a type that holds one`,
		Requires:         []*analysis.Analyzer{inspect.Analyzer, structrolesAnalyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("novaluemutation", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
			if !ok {
				return nil, errors.New("novaluemutation: no inspector result")
			}
			res, ok := pass.ResultOf[structrolesAnalyzer].(structroles.Result)
			if !ok {
				return nil, errors.New("novaluemutation: no structroles result")
			}
			c := checker{Pass: pass, Roles: res}
			for cur := range in.Root().Preorder(nodeTypes()...) {
				c.visit(cur)
			}
			return nil, nil
		},
	}
}

func nodeTypes() []ast.Node {
	return []ast.Node{
		(*ast.AssignStmt)(nil),
		(*ast.IncDecStmt)(nil),
		(*ast.RangeStmt)(nil),
		(*ast.UnaryExpr)(nil),
		(*ast.SliceExpr)(nil),
		(*ast.SelectorExpr)(nil),
		(*ast.StarExpr)(nil),
		(*ast.CallExpr)(nil),
	}
}

// visit reports what the node at cur does to a value.
func (c checker) visit(cur inspector.Cursor) {
	switch n := cur.Node().(type) {
	case *ast.AssignStmt:
		if n.Tok != token.DEFINE {
			for _, lhs := range n.Lhs {
				c.checkAssigned(lhs)
			}
		}
	case *ast.IncDecStmt:
		c.checkAssigned(n.X)
	case *ast.RangeStmt:
		if n.Tok == token.ASSIGN {
			c.checkAssigned(n.Key)
			c.checkAssigned(n.Value)
		}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			c.checkAddress(n.X)
		}
	case *ast.SliceExpr:
		c.checkSlice(n)
	case *ast.SelectorExpr:
		c.checkMethodSelection(n)
	case *ast.StarExpr:
		c.checkPointerType(cur, n)
	case *ast.CallExpr:
		c.checkCall(n)
	}
}
