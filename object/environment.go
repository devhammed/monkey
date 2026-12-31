package object

import (
	"maps"
	"unicode"
	"unicode/utf8"
)

// Environment stores named bindings, an optional enclosing scope, and a module cache.
type Environment struct {
	// store holds bindings owned by this scope, excluding source defaults.
	store map[string]Object
	// exports tracks uppercase names assigned in this scope for Exports.
	exports map[string]bool
	// modules is the cache shared across lexical scopes and module environments.
	// A present nil entry marks a module that is still loading.
	modules map[string]Object
	// source holds the defaults shared by one source's lexical scopes, used
	// only when no lexical binding is found.
	source map[string]Object
	// catching names the binding kept local to a catch scope. A nil pointer
	// means assignments stay local rather than being forwarded to outer.
	catching *string
	// outer is the enclosing lexical scope, or nil for a root environment.
	outer *Environment
}

// NewEnvironment creates an empty root environment with its own module cache.
func NewEnvironment() *Environment {
	return &Environment{
		store:   make(map[string]Object),
		modules: make(map[string]Object),
		source:  make(map[string]Object),
	}
}

// NewEnclosedEnvironment creates an empty child scope that shares outer's
// source bindings and module cache.
func NewEnclosedEnvironment(outer *Environment) *Environment {
	return &Environment{
		store:   make(map[string]Object),
		modules: outer.modules,
		outer:   outer,
		source:  outer.source,
	}
}

// NewCatchEnvironment binds error as an unraised error under name in a child scope.
// Assignments to other names are forwarded to outer.
func NewCatchEnvironment(outer *Environment, name string, error *Error) *Environment {
	env := NewEnclosedEnvironment(outer)
	env.catching = &name
	env.store[name] = error.Catch()
	return env
}

// NewModuleEnvironment creates an independent root that shares the parent's module cache.
func NewModuleEnvironment(parent *Environment) *Environment {
	return &Environment{
		store:   make(map[string]Object),
		modules: parent.modules,
		source:  make(map[string]Object),
	}
}

// InitializeSource sets the source defaults shared by this environment's
// lexical scopes. Once set, the defaults are not replaced or exported.
func (e *Environment) InitializeSource(bindings map[string]Object) {
	if len(e.source) == 0 {
		maps.Copy(e.source, bindings)
	}
}

// CachedModule returns the shared result for a path. A present nil result is still loading.
func (e *Environment) CachedModule(path string) (Object, bool) {
	result, ok := e.modules[path]
	return result, ok
}

// CacheModule stores a result for path in the shared module cache.
// A nil result marks a module as still loading.
func (e *Environment) CacheModule(path string, result Object) {
	e.modules[path] = result
}

// Exports returns the explicitly assigned local names starting with an
// uppercase letter as a new Hash.
func (e *Environment) Exports() *Hash {
	pairs := make(map[HashKey]HashPair, len(e.exports))
	for name := range e.exports {
		key := &String{Value: name}
		hashKey, err := key.HashKey()
		if err == nil {
			pairs[hashKey] = HashPair{Key: key, Value: e.store[name]}
		}
	}
	return &Hash{Pairs: pairs}
}

// Get looks up name in the current scope, then in enclosing scopes, and
// finally in the source defaults. It reports whether a binding was found.
func (e *Environment) Get(name string) (Object, bool) {
	for scope := e; scope != nil; scope = scope.outer {
		if value, ok := scope.store[name]; ok {
			return value, true
		}
	}
	value, ok := e.source[name]
	return value, ok
}

// Set stores and returns value. In a catch scope, it keeps the caught name
// local and forwards other assignments to the enclosing scope.
func (e *Environment) Set(name string, value Object) Object {
	if e.catching != nil && name != *e.catching {
		return e.outer.Set(name, value)
	}
	e.store[name] = value
	if first, _ := utf8.DecodeRuneInString(name); unicode.IsUpper(first) {
		if e.exports == nil {
			e.exports = make(map[string]bool)
		}
		e.exports[name] = true
	}
	return value
}

// Del removes name from the current scope without touching enclosing scopes.
func (e *Environment) Del(name string) {
	delete(e.store, name)
	delete(e.exports, name)
}
