package testfiles

import (
	"testing"

	"example.com/model"
)

func TestSomething(t *testing.T) {
	cfg, err := model.ParseConfig("h", 1)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Server.Port = 2 // want `assigns cfg.Server.Port inside a value of model.Server, `
	_ = &cfg            // want `takes the address of cfg, which holds a value: `
}
