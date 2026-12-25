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
	switch x := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		if t, ok := c.fieldOwner(x); ok {
			return t, true
		}
	case *ast.IndexExpr:
		if t, ok := c.elementOwner(x); ok {
			return t, true
		}
	}
	return nil, false
}

// fieldOwner returns the value type whose storage the field sel selects is
// part of: the innermost sel selects it through, or else the owner of what
// it is selected from. It reports false when there is none, or when sel
// selects a method or names another package's declaration.
func (c checker) fieldOwner(sel *ast.SelectorExpr) (types.Type, bool) {
	s, ok := c.Pass.TypesInfo.Selections[sel]
	if !ok || s.Kind() != types.FieldVal {
		return nil, false
	}
	if owner, ok := c.walk(c.Pass.TypesInfo.TypeOf(sel.X), s.Index()).owner(); ok {
		return owner, true
	}
	if t, ok := c.owner(sel.X); ok {
		return t, true
	}
	return nil, false
}

// elementOwner returns the value type whose storage the array element index
// gives is part of: the array's own type, or else the owner of the array.
// It reports false when there is none, or when index gives anything but an
// array's element, such as a slice's or map's.
func (c checker) elementOwner(index *ast.IndexExpr) (types.Type, bool) {
	xt := c.Pass.TypesInfo.TypeOf(index.X)
	if _, ok := underDeref(xt).(*types.Array); !ok {
		return nil, false
	}
	if t := deref(xt); c.Roles.IsValueType(t) {
		return t, true
	}
	if t, ok := c.owner(index.X); ok {
		return t, true
	}
	return nil, false
}

// path is what walking a selection's implicit path finds.
type path struct {
	// Owners are the value types the path's operands have, outermost
	// first.
	Owners []types.Type
	// End is the type the path ends at.
	End types.Type
	// Names are the names of the fields the path selects.
	Names []string
}

// walk follows the field indexes from a value of type t, through pointers,
// and returns the innermost value type among the operands each field is
// selected from, and the type and field names the path ends at.
func (c checker) walk(t types.Type, indexes []int) path {
	p := path{Owners: nil, End: t, Names: nil}
	for _, i := range indexes {
		d := deref(p.End)
		if d == nil {
			return p
		}
		if c.Roles.IsValueType(d) {
			p.Owners = append(p.Owners, d)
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

// owner returns the innermost value type an operand of the path has, and
// false when none has one.
func (p path) owner() (types.Type, bool) {
	if len(p.Owners) == 0 {
		return nil, false
	}
	return p.Owners[len(p.Owners)-1], true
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
