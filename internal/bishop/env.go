package bishop

import "fmt"

// Env is one lexical scope; lookups fall through to the parent.
type Env struct {
	vars   map[Symbol]any
	parent *Env
}

func NewEnv(parent *Env) *Env {
	return &Env{vars: map[Symbol]any{}, parent: parent}
}

// Global returns a fresh top-level environment.
func Global() *Env {
	e := NewEnv(nil)
	e.Set("nil", 0)
	return e
}

func (e *Env) Get(s Symbol) (any, error) {
	for ; e != nil; e = e.parent {
		if v, ok := e.vars[s]; ok {
			return v, nil
		}
	}
	return nil, fmt.Errorf("unbound symbol %s", s)
}

// Set binds s in this scope, shadowing any outer binding.
func (e *Env) Set(s Symbol, v any) {
	e.vars[s] = v
}
