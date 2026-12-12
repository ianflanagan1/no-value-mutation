// Package pointertovalue makes pointers to values with &, &T{…} and new.
package pointertovalue

import (
	"fmt"

	"example.com/model"
)

// Make makes pointers to values.
func Make(cfg model.Config, port model.Port, cfgs []model.Config, arr [2]model.Config) {
	_ = &cfg                              // want `takes the address of cfg, which holds a value: pass it by value`
	_ = &port                             // want `takes the address of port, which holds a value: `
	_ = &cfgs                             // want `takes the address of cfgs, which holds a value: `
	_ = &arr                              // want `takes the address of arr, which holds a value: `
	_ = &arr[0]                           // want `takes the address of arr\[0\], which holds a value: `
	_ = &model.Server{Host: "h", Port: 1} // want `takes the address of model.Server\{…\}, which holds a value: `
	_ = new(model.Config)                 // want `new makes a \*model.Config, a pointer to a value: get the value from its parse function and pass it by value`
	_ = new(port)                         // want `new makes a \*model.Port, `
	_, _ = fmt.Sscan("1", &port)          // want `takes the address of port, which holds a value: `
}

// Collection takes the address of a named collection of values, through
// which a decoder could fill it with values no parse function checked.
func Collection(reg model.Registry, decode func(any) error) {
	_ = decode(&reg)      // want `takes the address of reg, which holds a value: `
	var p *model.Registry // want `pointer to model.Registry, `
	_ = p
}
