// Package model declares the types the other fixtures change and point to.
package model

import "errors"

// Port is a named int: a value type.
type Port int

// Host is a named string: a value type.
type Host string

// Digit is a named int: a value type.
type Digit int

// Digits is a named array of values: a value type.
type Digits [3]Digit

// Server is a value struct.
type Server struct {
	Host Host
	Port Port
}

// Config is a value struct that holds other values.
type Config struct {
	Server Server
	Digits Digits
	Codes  [2]int
}

// Settings is a value only because it has a parse function, which is
// unexported, so another package learns its class from a fact.
type Settings struct {
	Names []string
}

// Orchestrator is a shell: it has a method with a pointer receiver. It holds
// values in its fields.
type Orchestrator struct {
	Name    string
	Config  Config
	Configs []Config
	Ports   [2]Port
}

// Run has a pointer receiver.
func (o *Orchestrator) Run() { o.Name = "run" }

// Holder is a shell that embeds a value.
type Holder struct {
	Server
	Log []string
}

// Wrapped is a value that embeds a value.
type Wrapped struct {
	Server
}

// ParsePort parses a port.
func ParsePort(n int) (Port, error) {
	if n <= 0 {
		return 0, errors.New("not positive")
	}
	return Port(n), nil
}

// ParseHost parses a host.
func ParseHost(s string) (Host, error) {
	if s == "" {
		return "", errors.New("empty")
	}
	return Host(s), nil
}

// ParseDigits parses digits.
func ParseDigits(a, b, c int) (Digits, error) {
	if a < 0 || b < 0 || c < 0 {
		return Digits{}, errors.New("negative")
	}
	return Digits{Digit(a), Digit(b), Digit(c)}, nil
}

// ParseServer parses a server.
func ParseServer(host string, port int) (Server, error) {
	h, err := ParseHost(host)
	if err != nil {
		return Server{}, err
	}
	p, err := ParsePort(port)
	if err != nil {
		return Server{}, err
	}
	return Server{Host: h, Port: p}, nil
}

// ParseConfig parses a config.
func ParseConfig(host string, port int) (Config, error) {
	s, err := ParseServer(host, port)
	if err != nil {
		return Config{}, err
	}
	d, err := ParseDigits(1, 2, 3)
	if err != nil {
		return Config{}, err
	}
	return Config{Server: s, Digits: d, Codes: [2]int{1, 2}}, nil
}

func parseSettings(names []string) (Settings, error) {
	if len(names) == 0 {
		return Settings{}, errors.New("no names")
	}
	return Settings{Names: names}, nil
}

// LoadSettings parses settings.
func LoadSettings(names []string) (Settings, error) {
	return parseSettings(names)
}

// ParseWrapped parses a wrapped server.
func ParseWrapped(host string, port int) (Wrapped, error) {
	s, err := ParseServer(host, port)
	if err != nil {
		return Wrapped{}, err
	}
	return Wrapped{Server: s}, nil
}

// Registry is a named collection of values.
type Registry map[string]Config
