// Package embedding reaches values through embedded fields.
package embedding

import "example.com/model"

// Change changes values reached through embedding.
func Change(h model.Holder, w model.Wrapped, s model.Server, port model.Port) {
	h.Port = port        // want `assigns h.Port inside a value of model.Server, `
	h.Server.Port = port // want `assigns h.Server.Port inside a value of model.Server, `
	w.Port = port        // want `assigns w.Port inside a value of model.Server, `
	w.Server = s         // want `assigns w.Server inside a value of model.Wrapped, `
	_ = &h.Host          // want `takes the address of h.Host inside a value of model.Server, `
	_ = &h.Server        // want `takes the address of h.Server, which holds a value: `
	h.Server = s
	h.Log = nil
	_ = &h
}

// Outer embeds a pointer to a value.
type Outer struct {
	*model.Server // want `pointer to model.Server, `
}

// ChangeOuter changes a value through an embedded pointer.
func ChangeOuter(o Outer, port model.Port) {
	o.Port = port // want `assigns o.Port inside a value of model.Server, `
}
