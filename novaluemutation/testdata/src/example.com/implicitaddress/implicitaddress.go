// Package implicitaddress calls methods with pointer receivers on storage inside values, which takes its address.
package implicitaddress

import (
	"errors"
	"time"

	"other.org/thirdparty"
)

// Stamp is a value: it has a parse function, though it holds types a value
// shouldn't, which no-mixed-struct-roles reports.
type Stamp struct {
	When   time.Time
	Server thirdparty.Server
}

// Embeds is a value that embeds a third-party struct.
type Embeds struct {
	thirdparty.Server
}

func parseStamp(t time.Time) (Stamp, error) {
	if t.IsZero() {
		return Stamp{}, errors.New("zero time")
	}
	return Stamp{When: t, Server: thirdparty.Server{Port: 1}}, nil
}

func parseEmbeds(p thirdparty.Port) (Embeds, error) {
	if p == 0 {
		return Embeds{}, errors.New("no port")
	}
	return Embeds{Server: thirdparty.Server{Port: p}}, nil
}

// Change calls pointer methods on storage inside values.
func Change(s Stamp, e Embeds, b []byte, server thirdparty.Server) error {
	if err := s.When.UnmarshalText(b); err != nil { // want `UnmarshalText has a pointer receiver, so this takes the address of s.When inside a value of implicitaddress.Stamp, through which code could change it: copy it into a variable of its own`
		return err
	}
	s.Server.Set(2) // want `Set has a pointer receiver, so this takes the address of s.Server inside a value of implicitaddress.Stamp, `
	e.Set(3)        // want `Set has a pointer receiver, so this takes the address of e.Server inside a value of implicitaddress.Embeds, `
	set := e.Set    // want `Set has a pointer receiver, so this takes the address of e.Server inside a value of implicitaddress.Embeds, `
	set(4)
	server.Set(5)
	when := s.When
	return when.UnmarshalText(b)
}
