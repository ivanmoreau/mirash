package eval

// Env is a lexical environment mapping names to thunks.
type Env struct {
	bindings map[string]*Thunk
	parent   *Env
}

// NewEnv creates an empty root environment.
func NewEnv() *Env {
	return &Env{bindings: make(map[string]*Thunk)}
}

// Lookup searches for a name in the environment chain.
func (e *Env) Lookup(name string) (*Thunk, bool) {
	for env := e; env != nil; env = env.parent {
		if t, ok := env.bindings[name]; ok {
			return t, true
		}
	}
	return nil, false
}

// Extend returns a new child environment with one additional binding.
func (e *Env) Extend(name string, thunk *Thunk) *Env {
	child := &Env{
		bindings: map[string]*Thunk{name: thunk},
		parent:   e,
	}
	return child
}

// ExtendMany returns a new child environment with multiple bindings.
func (e *Env) ExtendMany(bindings map[string]*Thunk) *Env {
	child := &Env{
		bindings: bindings,
		parent:   e,
	}
	return child
}

// Set adds or updates a binding in this environment frame (for recursive lets).
func (e *Env) Set(name string, thunk *Thunk) {
	e.bindings[name] = thunk
}
