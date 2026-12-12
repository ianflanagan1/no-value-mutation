// Package pointerassign assigns values through pointers to them.
package pointerassign

import (
	"sync/atomic"

	"example.com/model"
)

// Change assigns through pointers. Each pointer is reported once, where it
// is written or made, and each assignment through it once more.
func Change(p *model.Config, other model.Config, port model.Port) { // want `pointer to model.Config, `
	*p = other                 // want `assigns \*p, a value of model.Config, which never changes: `
	p.Server.Port = port       // want `assigns p.Server.Port inside a value of model.Server, `
	(*p).Server = other.Server // want `assigns \(\*p\).Server inside a value of model.Config, `
	var a atomic.Pointer[model.Config]
	a.Load().Server.Port = port // want `call returns a \*model.Config, ` `assigns a.Load\(\).Server.Port inside a value of model.Server, `
}
