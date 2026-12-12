// Package foreign changes and points to built-in, standard-library, third-party and type-parameter types, and must pass.
package foreign

import (
	"bytes"
	"time"

	"other.org/thirdparty"
)

// Change changes types the project doesn't declare.
func Change[T any](s thirdparty.Server, p *thirdparty.Server, b *bytes.Buffer, t *time.Time, v T) *T {
	s.Port = 1
	p.Port = 2
	*p = s
	s.Set(3)
	n := 4
	q := &n
	*q = 5
	arr := [2]int{1, 2}
	_ = arr[:]
	_ = &s.Port
	_ = new(thirdparty.Server)
	_, _ = b, t
	return &v
}
