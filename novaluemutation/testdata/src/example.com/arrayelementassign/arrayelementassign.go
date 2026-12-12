// Package arrayelementassign assigns elements of value arrays, and fields of values held in slices and arrays.
package arrayelementassign

import "example.com/model"

// Change assigns elements reached from values.
func Change(cfgs []model.Config, d model.Digits, cfg model.Config, digit model.Digit, port model.Port) {
	d[0] = digit               // want `assigns d\[0\] inside a value of model.Digits, `
	d[1]++                     // want `assigns d\[1\] inside a value of model.Digits, `
	cfg.Digits[2] = digit      // want `assigns cfg.Digits\[2\] inside a value of model.Digits, `
	cfg.Codes[0] = 5           // want `assigns cfg.Codes\[0\] inside a value of model.Config, `
	cfgs[0].Server.Port = port // want `assigns cfgs\[0\].Server.Port inside a value of model.Server, `
	cfgs[1].Digits[0] = digit  // want `assigns cfgs\[1\].Digits\[0\] inside a value of model.Digits, `
	var arr [2]model.Config
	arr[0].Server.Port = port // want `assigns arr\[0\].Server.Port inside a value of model.Server, `
	_ = arr
}
