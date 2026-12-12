package novaluemutation

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// checker holds what reporting a package needs.
type checker struct {
	Pass  *analysis.Pass
	Roles structroles.Result
}

// owner returns the value type whose storage e is part of, the innermost
// when there are several: e is a field selected, or an array element
// indexed, from a value, through any parentheses, embedded fields and
// pointer dereference, or from storage that is itself part of one. It
// reports false for any other expression, such as a whole variable or an
// element of a slice or map.
func (c checker) owner(e ast.Expr) (types.Type, bool) {
	var operand ast.Expr
	switch x := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		sel, ok := c.Pass.TypesInfo.Selections[x]
		if !ok || sel.Kind() != types.FieldVal {
			return nil, false
		}
		if path := c.walk(c.Pass.TypesInfo.TypeOf(x.X), sel.Index()); path.Found {
			return path.Owner, true
		}
		operand = x.X
	case *ast.IndexExpr:
		if _, ok := underDeref(c.Pass.TypesInfo.TypeOf(x.X)).(*types.Array); !ok {
			return nil, false
		}
		if t := deref(c.Pass.TypesInfo.TypeOf(x.X)); c.Roles.IsValueType(t) {
			return t, true
		}
		operand = x.X
	default:
		return nil, false
	}
	t, ok := c.owner(operand)
	if !ok {
		return nil, false
	}
	return t, true
}

// path is what walking a selection's implicit path finds.
type path struct {
	// Owner is the innermost value type an operand of the path has.
	Owner types.Type
	// Found is whether an operand of the path has a value type.
	Found bool
	// End is the type the path ends at.
	End types.Type
	// Names are the names of the fields the path selects.
	Names []string
}

// walk follows the field indexes from a value of type t, through pointers,
// and returns the innermost value type among the operands each field is
// selected from, and the type and field names the path ends at.
func (c checker) walk(t types.Type, indexes []int) path {
	p := path{Owner: nil, Found: false, End: t, Names: nil}
	for _, i := range indexes {
		d := deref(p.End)
		if d == nil {
			return p
		}
		if c.Roles.IsValueType(d) {
			p.Owner, p.Found = d, true
		}
		st, ok := d.Underlying().(*types.Struct)
		if !ok || i >= st.NumFields() {
			return p
		}
		p.End = st.Field(i).Type()
		p.Names = append(p.Names, st.Field(i).Name())
	}
	return p
}

// deref returns what t points to when it is a pointer, otherwise t.
func deref(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

// underDeref returns the underlying type of what t points to when it is a
// pointer, otherwise of t, or nil.
func underDeref(t types.Type) types.Type {
	if d := deref(t); d != nil {
		return d.Underlying()
	}
	return nil
}

// typeName names t qualified by its package's name, as model.Config.
func typeName(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}
