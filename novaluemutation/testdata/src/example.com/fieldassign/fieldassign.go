// Package fieldassign assigns fields of values, which is reported in the type's own package, its parse function and on copies too.
package fieldassign

import (
	"errors"

	"example.com/model"
)

// Change assigns fields of values.
func Change(cfg model.Config, s model.Server, port model.Port) {
	s.Port = port            // want `assigns s.Port inside a value of model.Server, which never changes: get a changed copy from its parse function`
	cfg.Server.Port = port   // want `assigns cfg.Server.Port inside a value of model.Server, `
	cfg.Server.Port++        // want `assigns cfg.Server.Port inside a value of model.Server, `
	cfg.Server.Host += "x"   // want `assigns cfg.Server.Host inside a value of model.Server, `
	(cfg.Server).Port = port // want `assigns \(cfg.Server\).Port inside a value of model.Server, `
	copied := cfg
	copied.Server = s // want `assigns copied.Server inside a value of model.Config, `
	var o model.Orchestrator
	o.Config.Server.Port = port // want `assigns o.Config.Server.Port inside a value of model.Server, `
	_ = o
}

// Local is a value struct with a parse function in this package.
type Local struct {
	N int
}

// Pair is a generic value struct.
type Pair[A, B any] struct {
	First  A
	Second B
}

func parsePair[A, B any](a A, b B) (Pair[A, B], error) {
	p := Pair[A, B]{First: a, Second: b}
	p.Second = b // want `assigns p.Second inside a value of fieldassign.Pair\[A, B\], `
	return p, nil
}

// ParseLocal changes the value it builds.
func ParseLocal(n int) (Local, error) {
	if n < 0 {
		return Local{}, errors.New("negative")
	}
	l := Local{N: 0}
	l.N = n // want `assigns l.N inside a value of fieldassign.Local, `
	return l, nil
}

// SwapPair changes an instantiated generic value.
func SwapPair() {
	p, err := parsePair(1, "a")
	if err != nil {
		return
	}
	p.First = 2 // want `assigns p.First inside a value of fieldassign.Pair\[int, string\], `
	_ = p
}

// Limits is a value struct with a field of an unnamed struct type.
type Limits struct {
	Retry struct{ Max int }
}

// ParseLimits parses limits.
func ParseLimits(maxRetries int) (Limits, error) {
	if maxRetries < 0 {
		return Limits{}, errors.New("negative")
	}
	return Limits{Retry: struct{ Max int }{Max: maxRetries}}, nil
}

// ChangeLimits assigns a field of an unnamed struct inside a value.
func ChangeLimits(l Limits) {
	l.Retry.Max = 1 // want `assigns l.Retry.Max inside a value of fieldassign.Limits, `
}
