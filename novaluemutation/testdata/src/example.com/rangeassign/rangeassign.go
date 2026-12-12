// Package rangeassign assigns fields of values in a range clause.
package rangeassign

import "example.com/model"

// Change assigns fields of a value in range clauses.
func Change(cfg model.Config, ports []model.Port, digits map[model.Digit]model.Digit) {
	for _, cfg.Server.Port = range ports { // want `assigns cfg.Server.Port inside a value of model.Server, `
	}
	for cfg.Digits[0], cfg.Digits[1] = range digits { // want `assigns cfg.Digits\[0\] inside a value of model.Digits, ` `assigns cfg.Digits\[1\] inside a value of model.Digits, `
	}
	_ = cfg
}
