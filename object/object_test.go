package object

import "testing"

// TestStringHashKey checks that identical strings share a hash key and that
// the two distinct sample strings have different keys.
func TestStringHashKey(t *testing.T) {
	hello1 := &String{Value: "Hello World"}
	hello2 := &String{Value: "Hello World"}
	diff1 := &String{Value: "My name is johnny"}
	diff2 := &String{Value: "My name is johnny"}

	hello1Key := testHashKey(t, hello1)
	hello2Key := testHashKey(t, hello2)
	diff1Key := testHashKey(t, diff1)
	diff2Key := testHashKey(t, diff2)

	if hello1Key != hello2Key {
		t.Errorf("strings with same content have different hash keys")
	}

	if diff1Key != diff2Key {
		t.Errorf("strings with same content have different hash keys")
	}

	if hello1Key == diff1Key {
		t.Errorf("strings with different content have same hash keys")
	}
}

func testHashKey(t *testing.T, object Hashable) HashKey {
	t.Helper()

	key, err := object.HashKey()
	if err != nil {
		t.Fatalf("HashKey() returned error: %v", err)
	}

	return key
}

func TestEnvironmentModuleIsolation(t *testing.T) {
	runtime := NewEnvironment()
	runtime.Set("Version", &Integer{Value: 1})
	child := NewEnclosedEnvironment(runtime)
	child.Set("Local", &Integer{Value: 2})

	module := NewModuleEnvironment(child)
	assertEnvironmentAbsent(t, module, "Version")
	assertEnvironmentAbsent(t, module, "Local")
	assertEnvironmentExports(t, module, nil)

	module.Set("Exported", &Integer{Value: 3})
	assertEnvironmentAbsent(t, runtime, "Exported")
	assertEnvironmentAbsent(t, NewModuleEnvironment(module), "Exported")

	module.CacheModule("loading", nil)
	if value, ok := runtime.CachedModule("loading"); !ok || value != nil {
		t.Fatalf("runtime cache got (%v, %t), want (nil, true)", value, ok)
	}
}

func TestEnvironmentSourceBindings(t *testing.T) {
	runtime := NewEnvironment()
	main := &String{Value: "main.monkey"}
	other := &String{Value: "other.monkey"}

	child := NewEnclosedEnvironment(runtime)
	runtime.Set("FILE", other)
	child.InitializeSource(map[string]Object{"FILE": main})
	assertEnvironmentValue(t, child, "FILE", other)
	assertEnvironmentExports(t, runtime, map[string]Object{"FILE": other})

	child.Set("FILE", &String{Value: "local.monkey"})
	child.Del("FILE")
	assertEnvironmentValue(t, child, "FILE", other)
	runtime.Del("FILE")
	child.Del("FILE")
	runtime.InitializeSource(map[string]Object{"FILE": other})
	assertEnvironmentValue(t, child, "FILE", main)
	assertEnvironmentValue(t, runtime, "FILE", main)
	assertEnvironmentExports(t, runtime, nil)
	assertEnvironmentExports(t, child, nil)

	module := NewModuleEnvironment(runtime)
	assertEnvironmentAbsent(t, module, "FILE")
	module.InitializeSource(map[string]Object{"FILE": other})
	assertEnvironmentValue(t, NewEnclosedEnvironment(module), "FILE", other)
	assertEnvironmentValue(t, runtime, "FILE", main)
	assertEnvironmentExports(t, module, nil)
}

func TestEnvironmentDelOnlyRemovesLocalBinding(t *testing.T) {
	runtime := NewEnvironment()
	original := &Integer{Value: 1}
	replacement := &Integer{Value: 2}
	runtime.Set("Err", original)
	error := &Error{Diagnostic: Diagnostic{Message: "failed"}}
	caught := NewCatchEnvironment(runtime, "Err", error)
	value, ok := caught.Get("Err")
	if err, isError := value.(*Error); !ok || !isError || !err.Same(error) || !err.unraised {
		t.Fatalf("catch binding got (%v, %t), want the unraised error", value, ok)
	}

	caught.Set("Other", replacement)
	caught.Set("Err", replacement)
	assertEnvironmentValue(t, caught, "Err", replacement)
	assertEnvironmentValue(t, runtime, "Err", original)
	assertEnvironmentValue(t, runtime, "Other", replacement)

	child := NewEnclosedEnvironment(caught)
	child.Del("Err")
	assertEnvironmentValue(t, child, "Err", replacement)
	assertEnvironmentExports(t, caught, map[string]Object{"Err": replacement})

	caught.Del("Err")
	caught.Del("Err")
	caught.Del("Other")
	assertEnvironmentValue(t, child, "Err", original)
	assertEnvironmentExports(t, caught, nil)
	assertEnvironmentExports(t, runtime, map[string]Object{"Err": original, "Other": replacement})
}

func assertEnvironmentValue(t *testing.T, env *Environment, name string, want Object) {
	t.Helper()
	if got, ok := env.Get(name); !ok || got != want {
		t.Fatalf("Get(%q) = (%v, %t), want (%v, true)", name, got, ok, want)
	}
}

func assertEnvironmentAbsent(t *testing.T, env *Environment, name string) {
	t.Helper()
	if got, ok := env.Get(name); ok {
		t.Fatalf("Get(%q) = (%v, true), want absent", name, got)
	}
}

func assertEnvironmentExports(t *testing.T, env *Environment, want map[string]Object) {
	t.Helper()
	pairs := env.Exports().Pairs
	if len(pairs) != len(want) {
		t.Fatalf("got %d exports, want %d: %v", len(pairs), len(want), pairs)
	}
	for _, pair := range pairs {
		name := pair.Key.(*String).Value
		if value, ok := want[name]; !ok || value != pair.Value {
			t.Fatalf("unexpected export %s = %v", name, pair.Value)
		}
	}
}
