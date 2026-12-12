// Package arrayslice slices arrays that are, or are inside, values.
package arrayslice

import "example.com/model"

// Slice slices arrays reached from values.
func Slice(cfg model.Config, d model.Digits, o model.Orchestrator, arr [3]int) {
	_ = d[:]               // want `slices d, an array of value type model.Digits, which lets code change it: copy the array and slice the copy`
	_ = cfg.Digits[1:]     // want `slices cfg.Digits, an array of value type model.Digits, `
	_ = cfg.Codes[:]       // want `slices cfg.Codes, an array inside a value of model.Config, `
	_ = o.Config.Codes[:1] // want `slices o.Config.Codes, an array inside a value of model.Config, `
	_ = arr[:]
	_ = o.Ports[:]
}
