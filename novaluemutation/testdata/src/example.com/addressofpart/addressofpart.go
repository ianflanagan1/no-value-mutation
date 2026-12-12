// Package addressofpart takes the addresses of storage inside values.
package addressofpart

import "example.com/model"

// Take takes addresses of storage inside values.
func Take(cfg model.Config, o model.Orchestrator) {
	_ = &cfg.Codes[0]      // want `takes the address of cfg.Codes\[0\] inside a value of model.Config, through which code could change it: copy it into a variable of its own`
	_ = &cfg.Codes         // want `takes the address of cfg.Codes inside a value of model.Config, `
	_ = &cfg.Server.Port   // want `takes the address of cfg.Server.Port inside a value of model.Server, `
	_ = &cfg.Digits[0]     // want `takes the address of cfg.Digits\[0\] inside a value of model.Digits, `
	_ = &o.Config.Codes[1] // want `takes the address of o.Config.Codes\[1\] inside a value of model.Config, `
}
