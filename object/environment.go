package object

import "unicode"

// Binding holds the value and options associated with a name.
type Binding struct {
	// Value is the object bound to the name.
	Value Object
	// BindingOptions records how the binding is treated by the runtime.
	BindingOptions
}

// BindingOptions controls how a binding is treated by the runtime.
type BindingOptions struct {
	// SuperGlobal marks a binding for inheritance by module environments
	// and prevents reassignment by Monkey code.
	SuperGlobal bool
	// CatchBinding marks a catch-scoped binding that can shadow a builtin name.
	CatchBinding bool
}

// Environment stores named bindings, an optional enclosing scope, and a module cache.
type Environment struct {
	store     map[string]Binding
	modules   map[string]Object
	outer     *Environment
	catchName string
}

// NewEnvironment creates an empty root environment with its own module cache.
func NewEnvironment() *Environment {
	return &Environment{store: make(map[string]Binding), modules: make(map[string]Object)}
}

// NewEnclosedEnvironment creates an empty child scope that shares outer's module cache.
func NewEnclosedEnvironment(outer *Environment) *Environment {
	return &Environment{store: make(map[string]Binding), modules: outer.modules, outer: outer}
}

// NewCatchEnvironment binds failure as an unraised error under name in a child scope.
// Assignments to other names are forwarded to outer.
func NewCatchEnvironment(outer *Environment, name string, failure *Error) *Environment {
	env := NewEnclosedEnvironment(outer)
	env.catchName = name
	env.Set(name, failure.Catch(), BindingOptions{})
	return env
}

// NewModuleEnvironment creates an independent scope for a required module.
// It copies superglobal bindings from the parent chain and shares the parent's module cache.
func NewModuleEnvironment(parent *Environment) *Environment {
	env := &Environment{store: make(map[string]Binding), modules: parent.modules}

	for current := parent; current != nil; current = current.outer {
		for name, binding := range current.store {
			if binding.SuperGlobal {
				env.Set(name, binding.Value, binding.BindingOptions)
			}
		}
	}

	return env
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

// ExportedHash returns the module exports as a new Hash keyed by binding name.
// It includes only local, non-superglobal bindings whose first name byte,
// interpreted as a rune, is uppercase.
func (e *Environment) ExportedHash() *Hash {
	pairs := make(map[HashKey]HashPair)

	for k, v := range e.store {
		if unicode.IsUpper(rune(k[0])) && !v.SuperGlobal {
			s := &String{Value: k}

			hashKey, err := s.HashKey()
			if err != nil {
				continue
			}

			pairs[hashKey] = HashPair{Key: s, Value: v.Value}
		}
	}

	return &Hash{Pairs: pairs}
}

// Get looks up name in the current scope, then in enclosing scopes.
// It reports whether a binding was found.
func (e *Environment) Get(name string) (Binding, bool) {
	obj, ok := e.store[name]

	if !ok && e.outer != nil {
		obj, ok = e.outer.Get(name)
	}

	return obj, ok
}

// Set stores and returns the binding for name. In a catch scope, it keeps the
// caught name local and forwards other assignments to the enclosing scope.
func (e *Environment) Set(name string, val Object, options BindingOptions) Binding {
	if e.catchName != "" {
		if name != e.catchName {
			return e.outer.Set(name, val, options)
		}
		options.CatchBinding = true
	}
	binding := Binding{Value: val, BindingOptions: options}

	e.store[name] = binding

	return binding
}
