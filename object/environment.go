package object

type Environment struct {
	store map[string]Object
	outer *Environment
}

func NewOuterEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}

func NewEnvironment() *Environment {
	store := make(map[string]Object)
	return &Environment{store: store, outer: nil}
}

func (e *Environment) Get(key string) (Object, bool) {
	value, found := e.store[key]
	if !found && e.outer != nil {
		value, found = e.outer.Get(key)
	}
	return value, found
}

func (e *Environment) Set(key string, value Object) Object {
	e.store[key] = value
	return value
}
