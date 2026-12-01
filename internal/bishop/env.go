package bishop

import "fmt"

// Env is one lexical scope; lookups fall through to the parent. The
// global scope holds many names in a map. Other scopes hold a few, for
// which a slice is cheaper to build and to search.
type Env struct {
	syms   []Symbol
	vals   []any
	vars   map[Symbol]any
	parent *Env
}

// NewEnv returns an empty scope inside parent. A nil parent makes a
// global scope.
func NewEnv(parent *Env) *Env {
	if parent == nil {
		return &Env{vars: map[Symbol]any{}}
	}
	return &Env{parent: parent}
}

// Global returns a fresh top-level environment.
func Global() *Env {
	e := NewEnv(nil)
	e.Set("nil", 0)
	return e
}

// Get returns the value of s in the innermost scope that binds it.
func (e *Env) Get(s Symbol) (any, error) {
	for ; e != nil; e = e.parent {
		if e.vars != nil {
			if v, ok := e.vars[s]; ok {
				return v, nil
			}
			continue
		}
		for i := len(e.syms) - 1; i >= 0; i-- {
			if e.syms[i] == s {
				return e.vals[i], nil
			}
		}
	}
	return nil, fmt.Errorf("unbound symbol %s", s)
}

// Set binds s in this scope, shadowing any outer binding.
func (e *Env) Set(s Symbol, v any) {
	if e.vars != nil {
		e.vars[s] = v
		return
	}
	for i := len(e.syms) - 1; i >= 0; i-- {
		if e.syms[i] == s {
			e.vals[i] = v
			return
		}
	}
	e.syms = append(e.syms, s)
	e.vals = append(e.vals, v)
}
