// Package pointerreceiver declares methods with pointer receivers on value types.
package pointerreceiver

import "errors"

// Count is a value struct.
type Count struct {
	N int
}

// ParseCount parses a count.
func ParseCount(n int) (Count, error) {
	if n < 0 {
		return Count{}, errors.New("negative")
	}
	return Count{N: n}, nil
}

// Bump has a pointer receiver.
func (c *Count) Bump() { // want `pointer receiver on pointerreceiver.Count, a value type: use a value receiver, and get a changed copy from its parse function`
	c.N++ // want `assigns c.N inside a value of pointerreceiver.Count, `
}

// Read has a value receiver.
func (c Count) Read() int { return c.N }

// Level is a named int value type.
type Level int

// Raise has a pointer receiver.
func (l *Level) Raise() { // want `pointer receiver on pointerreceiver.Level, a value type: `
	_ = l
}

// Pair is a generic value struct.
type Pair[A, B any] struct {
	First  A
	Second B
}

func parsePair[A, B any](a A, b B) (Pair[A, B], error) {
	return Pair[A, B]{First: a, Second: b}, nil
}

// Clear has a pointer receiver on a generic value.
func (p *Pair[A, B]) Clear() { // want `pointer receiver on pointerreceiver.Pair\[A, B\], a value type: `
	_ = p
}

// Use calls the methods: the call isn't reported again, since the receiver is.
func Use(c Count, l Level) {
	c.Bump()
	l.Raise()
	p, err := parsePair(1, 2)
	if err != nil {
		return
	}
	p.Clear()
	_ = c.Read()
}
