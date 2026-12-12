// Package thirdparty declares types in another module, which the fixtures change and point to freely.
package thirdparty

// Port is a named int.
type Port int

// Server is a struct.
type Server struct{ Port Port }

// Set changes s.
func (s *Server) Set(p Port) { s.Port = p }
