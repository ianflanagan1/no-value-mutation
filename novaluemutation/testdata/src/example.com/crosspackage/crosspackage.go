// Package crosspackage changes a value whose parse function another package keeps unexported.
package crosspackage

import "example.com/model"

// Change changes settings, a value only for its unexported parse function.
func Change(s model.Settings, names []string) {
	s.Names = names       // want `assigns s.Names inside a value of model.Settings, `
	_ = &s                // want `takes the address of s, which holds a value: `
	var p *model.Settings // want `pointer to model.Settings, `
	_ = p
	s.Names[0] = "x"
}
