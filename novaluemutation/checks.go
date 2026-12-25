package novaluemutation

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
)

// checkAssigned reports an assignment to e when e is storage inside a
// value, or a value reached through a pointer.
func (c checker) checkAssigned(e ast.Expr) {
	if e == nil {
		return
	}
	if t, ok := c.owner(e); ok {
		c.Pass.Reportf(e.Pos(), "assigns %s inside a value of %s, which never changes: get a changed copy from its parse function",
			types.ExprString(e), typeName(t))
		return
	}
	star, ok := ast.Unparen(e).(*ast.StarExpr)
	if !ok {
		return
	}
	if t := c.Pass.TypesInfo.TypeOf(star); c.Roles.IsValueType(t) {
		c.Pass.Reportf(e.Pos(), "assigns %s, a value of %s, which never changes: get a changed copy from its parse function and assign it to a variable",
			types.ExprString(e), typeName(t))
	}
}

// checkAddress reports &x when x is storage inside a value, or holds a
// value.
func (c checker) checkAddress(x ast.Expr) {
	held := c.Roles.HoldsValue(c.Pass.TypesInfo.TypeOf(x))
	if t, ok := c.owner(x); ok {
		fix := "copy it into a variable of its own"
		if held {
			fix = "pass it by value"
		}
		c.Pass.Reportf(x.Pos(), "takes the address of %s inside a value of %s, through which code could change it: %s",
			types.ExprString(x), typeName(t), fix)
		return
	}
	if held {
		c.Pass.Reportf(x.Pos(), "takes the address of %s, which holds a value: pass it by value", types.ExprString(x))
	}
}

// checkSlice reports slicing an array that is, or is inside, a value,
// which aliases its storage.
func (c checker) checkSlice(s *ast.SliceExpr) {
	xt := c.Pass.TypesInfo.TypeOf(s.X)
	if _, ok := underDeref(xt).(*types.Array); !ok {
		return
	}
	const fix = "which lets code change it: copy the array and slice the copy"
	if t := deref(xt); c.Roles.IsValueType(t) {
		c.Pass.Reportf(s.X.Pos(), "slices %s, an array of value type %s, %s", types.ExprString(s.X), typeName(t), fix)
		return
	}
	if t, ok := c.owner(s.X); ok {
		c.Pass.Reportf(s.X.Pos(), "slices %s, an array inside a value of %s, %s", types.ExprString(s.X), typeName(t), fix)
	}
}

// checkMethodSelection reports selecting a method with a pointer receiver,
// to call or as a method value, on storage inside a value, which takes
// that storage's address. A pointer receiver on a value type is reported
// where it is declared instead.
func (c checker) checkMethodSelection(sel *ast.SelectorExpr) {
	s, ok := c.Pass.TypesInfo.Selections[sel]
	if !ok || s.Kind() != types.MethodVal {
		return
	}
	fn, ok := s.Obj().(*types.Func)
	if !ok {
		return
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return
	}
	ptr, ok := recv.Type().Underlying().(*types.Pointer)
	if !ok || c.Roles.IsValueType(ptr.Elem()) {
		return
	}
	indexes := s.Index()
	p := c.walk(c.Pass.TypesInfo.TypeOf(sel.X), indexes[:len(indexes)-1])
	if _, isPointer := p.End.Underlying().(*types.Pointer); isPointer {
		return
	}
	owner, ok := p.owner()
	if !ok {
		t, ok := c.owner(sel.X)
		if !ok {
			return
		}
		owner = t
	}
	storage := strings.Join(append([]string{types.ExprString(sel.X)}, p.Names...), ".")
	c.Pass.Reportf(sel.Pos(), "%s has a pointer receiver, so this takes the address of %s inside a value of %s, through which code could change it: copy it into a variable of its own",
		fn.Name(), storage, typeName(owner))
}

// checkPointerType reports a pointer type written anywhere whose element
// holds a value, and a pointer receiver on a value type.
func (c checker) checkPointerType(cur inspector.Cursor, star *ast.StarExpr) {
	tv, ok := c.Pass.TypesInfo.Types[star]
	if !ok || !tv.IsType() {
		return
	}
	ptr, ok := tv.Type.(*types.Pointer)
	if !ok || !c.Roles.HoldsValue(ptr.Elem()) {
		return
	}
	if isReceiver(cur) {
		c.Pass.Reportf(star.Pos(), "pointer receiver on %s, a value type: use a value receiver, and get a changed copy from its parse function",
			typeName(ptr.Elem()))
		return
	}
	c.Pass.Reportf(star.Pos(), "pointer to %s, which holds a value: hold, pass and return it by value", typeName(ptr.Elem()))
}

// isReceiver reports whether the type expression at cur is a method's
// receiver type.
func isReceiver(cur inspector.Cursor) bool {
	outermost := cur // the type expression with any parentheses around it
	for outermost.ParentEdgeKind() == edge.ParenExpr_X {
		outermost = outermost.Parent()
	}
	if outermost.ParentEdgeKind() != edge.Field_Type {
		return false
	}
	return outermost.Parent().Parent().ParentEdgeKind() == edge.FuncDecl_Recv
}

// checkCall reports new of a type that holds a value, and a call whose
// result is a pointer to a type that holds a value only because its callee
// was instantiated with one. A pointer its callee's declaration writes is
// reported there.
func (c checker) checkCall(call *ast.CallExpr) {
	if c.Pass.TypesInfo.Types[call.Fun].IsType() {
		return
	}
	obj := c.callee(call.Fun)
	if b, ok := obj.(*types.Builtin); ok {
		c.checkNew(call, b)
		return
	}
	declared, ok := originResults(obj)
	if !ok {
		return
	}
	actual := results(c.Pass.TypesInfo.TypeOf(call))
	if len(actual) != declared.Len() {
		return
	}
	for i, t := range actual {
		if elem, ok := c.valuePointer(t); ok {
			if _, written := c.valuePointer(declared.At(i).Type()); !written {
				c.Pass.Reportf(call.Pos(), "call returns a *%s, a pointer to a value: use one that returns it by value", typeName(elem))
				return
			}
		}
	}
}

// checkNew reports call, a call of the builtin b, when it is new of a type
// that holds a value.
func (c checker) checkNew(call *ast.CallExpr, b *types.Builtin) {
	if b.Name() != "new" || len(call.Args) != 1 {
		return
	}
	if t := c.Pass.TypesInfo.TypeOf(call.Args[0]); c.Roles.HoldsValue(t) {
		c.Pass.Reportf(call.Pos(), "new makes a *%s, a pointer to a value: get the value from its parse function and pass it by value",
			typeName(t))
	}
}

// valuePointer returns what t points to when t is a pointer to a type that
// holds a value.
func (c checker) valuePointer(t types.Type) (types.Type, bool) {
	ptr, ok := t.Underlying().(*types.Pointer)
	if !ok || !c.Roles.HoldsValue(ptr.Elem()) {
		return nil, false
	}
	return ptr.Elem(), true
}

// callee returns the function, method, func-typed variable or field, or
// builtin that fun names, or nil.
func (c checker) callee(fun ast.Expr) types.Object {
	switch f := ast.Unparen(fun).(type) {
	case *ast.Ident:
		return c.Pass.TypesInfo.Uses[f]
	case *ast.SelectorExpr:
		if s, ok := c.Pass.TypesInfo.Selections[f]; ok {
			return s.Obj()
		}
		return c.Pass.TypesInfo.Uses[f.Sel]
	case *ast.IndexExpr:
		return c.callee(f.X)
	case *ast.IndexListExpr:
		return c.callee(f.X)
	}
	return nil
}

// originResults returns the results obj's declaration writes, before any
// instantiation, when obj is a function, method, or func-typed variable or
// field.
func originResults(obj types.Object) (*types.Tuple, bool) {
	switch o := obj.(type) {
	case *types.Func:
		return o.Origin().Signature().Results(), true
	case *types.Var:
		if sig, ok := o.Origin().Type().Underlying().(*types.Signature); ok {
			return sig.Results(), true
		}
	}
	return nil, false
}

// results returns the types a call's type t gives: each of a tuple's, or t
// alone.
func results(t types.Type) []types.Type {
	if t == nil {
		return nil
	}
	tuple, ok := t.(*types.Tuple)
	if !ok {
		return []types.Type{t}
	}
	out := make([]types.Type, 0, tuple.Len())
	for v := range tuple.Variables() {
		out = append(out, v.Type())
	}
	return out
}
