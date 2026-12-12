// Package allowed reads values, replaces whole variables and elements, and points to shells and built-in types, and must pass.
package allowed

import "example.com/model"

// Use does what values allow.
func Use(cfg, other model.Config, o model.Orchestrator, op *model.Orchestrator, c model.Config, n int) model.Port {
	cfg = other
	o.Configs[0] = c
	o.Config = c
	o.Ports[1] = cfg.Server.Port
	op.Config = c
	op.Configs = append(op.Configs, c)
	o.Run()
	_ = &o
	_ = &o.Name
	_ = &n
	_ = op.Name
	arr := [2]model.Config{cfg, other}
	arr[0] = c
	cfgs := []model.Config{cfg}
	cfgs[0] = other
	m := map[string]model.Config{"a": cfg}
	m["b"] = other
	port := cfg.Server.Port
	port = other.Server.Port
	for _, cfg = range cfgs {
		_ = cfg.Digits[0]
	}
	_ = describe(cfg)
	return port
}

func describe(c model.Config) string {
	return string(c.Server.Host)
}
