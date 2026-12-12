// Package pointertype names pointers to types that hold values.
package pointertype

import (
	"sync/atomic"

	"example.com/model"
)

// Shell holds pointers to values.
type Shell struct {
	Config  *model.Config             // want `pointer to model.Config, which holds a value: hold, pass and return it by value`
	Configs []*model.Config           // want `pointer to model.Config, `
	Ports   map[string]*model.Port    // want `pointer to model.Port, `
	Arr     *[2]model.Config          // want `pointer to \[2\]model.Config, `
	Slice   *[]model.Config           // want `pointer to \[\]model.Config, `
	Anon    *struct{ S model.Server } // want `pointer to struct{S model.Server}, `
	Twice   **model.Config            // want `pointer to model.Config, `
	Func    func(*model.Server)       // want `pointer to model.Server, `
	Atomic  atomic.Pointer[model.Config]
}

// ConfigPtr is a named pointer to a value.
type ConfigPtr *model.Config // want `pointer to model.Config, `

// Take names pointers to values as parameters, results, variables,
// conversions and type arguments.
func Take(p *model.Server) *model.Port { // want `pointer to model.Server, ` `pointer to model.Port, `
	var q *model.Config // want `pointer to model.Config, `
	_ = q
	_ = (*model.Server)(p)    // want `pointer to model.Server, `
	_ = Identity[*model.Port] // want `pointer to model.Port, `
	_ = ConfigPtr(nil)
	return nil
}

// Identity returns its argument.
func Identity[T any](v T) T { return v }

// Constrained has a constraint that names a pointer to a value.
func Constrained[T interface{ *model.Server }](v T) T { return v } // want `pointer to model.Server, `
