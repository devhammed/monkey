package evaluator

import (
	"fmt"
	"monkey/object"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRequireCachesAcrossCallsAndModules checks that direct and indirect loads
// share one module instance per runtime, even when paths differ.
func TestRequireCachesAcrossCallsAndModules(t *testing.T) {
	dir := t.TempDir()
	leaf := writeModule(t, dir, "leaf.monkey", `print("leaf loaded")
	Value = 42`)
	parent := writeModule(t, dir, "parent.monkey", `Leaf = require(DIR + "/leaf.monkey")`)
	env, output := moduleTestEnvironment()
	source := fmt.Sprintf(`
load = fn() { require(%q) }
first = load().Leaf
second = require(%q)
[first == second, second.Value]`, parent, dir+string(filepath.Separator)+"."+string(filepath.Separator)+"leaf.monkey")
	assertModuleResult(t, Run(source, "main.monkey", dir, true, env), "[true, 42]")
	assertModuleResult(t, Run(fmt.Sprintf(`require(%q) == first`, leaf), "main.monkey", dir, true, env), "true")
	if got := output.String(); got != "leaf loaded\n" {
		t.Fatalf("expected one execution in the first runtime, got %q", got)
	}

	otherEnv, otherOutput := moduleTestEnvironment()
	assertModuleResult(t, Run(fmt.Sprintf(`require(%q).Value`, leaf), "main.monkey", dir, true, otherEnv), "42")
	if got := otherOutput.String(); got != "leaf loaded\n" {
		t.Fatalf("expected a separate execution in the second runtime, got %q", got)
	}
}

// TestRequireResolvesSymlinkAliases checks that a symlink and its target share
// one cached module instance.
func TestRequireResolvesSymlinkAliases(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "original.monkey", `print("loaded")`)
	alias := filepath.Join(dir, "alias.monkey")
	if err := os.Symlink(file, alias); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	env, output := moduleTestEnvironment()
	source := fmt.Sprintf(`require(%q) == require(%q)`, alias, file)
	assertModuleResult(t, Run(source, "main.monkey", dir, true, env), "true")
	if got := output.String(); got != "loaded\n" {
		t.Fatalf("expected one execution via both paths, got %q", got)
	}
}

// TestRequireCachesModuleFailuresWithoutCachingCallerTrace checks that a failing
// module runs once but each load reports its own call site.
func TestRequireCachesModuleFailuresWithoutCachingCallerTrace(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "broken.monkey", "print(\"loaded\")\nthrow error(\"broken\")")
	env, output := moduleTestEnvironment()
	source := fmt.Sprintf("try { require(%q) } catch (err) { first = err }\ntry { require(%q) } catch (err) { second = err }\nfirst == second", file, file)
	assertModuleResult(t, Run(source, "main.monkey", dir, true, env), "true")
	if got := output.String(); got != "loaded\n" {
		t.Fatalf("expected the failing module to execute once, got %q", got)
	}
	binding, ok := env.Get("second")
	failure, isError := binding.Value.(*object.Error)
	if !ok || !isError || failure.Position.File != file || len(failure.Trace) != 1 || failure.Trace[0].Position.Line != 2 {
		t.Fatalf("expected module origin and only the second call site, got %v", binding.Value)
	}
}

// TestRequireRejectsCircularLoads checks that a two-module dependency cycle
// raises an error naming the module being loaded again.
func TestRequireRejectsCircularLoads(t *testing.T) {
	dir := t.TempDir()
	first := writeModule(t, dir, "first.monkey", `require(DIR + "/second.monkey")`)
	writeModule(t, dir, "second.monkey", `require(DIR + "/first.monkey")`)
	result := Run(fmt.Sprintf(`require(%q)`, first), "main.monkey", dir, true, object.NewEnvironment())
	failure, ok := object.AsRaisedError(result)
	if !ok || !strings.Contains(failure.Message, "require: circular load") || !strings.Contains(failure.Message, "first.monkey") {
		t.Fatalf("expected circular load error, got %v", result)
	}
}

// TestRequireDoesNotReexecuteEntryScript checks that requiring the running entry
// script reports a circular load instead of executing it again.
func TestRequireDoesNotReexecuteEntryScript(t *testing.T) {
	dir := t.TempDir()
	source := `print("main loaded")
	try { require(FILE) } catch (err) { err.message }`
	file := writeModule(t, dir, "main.monkey", source)
	env, output := moduleTestEnvironment()
	result := Run(source, file, dir, true, env)
	if result == nil || !strings.HasPrefix(result.Inspect(), "require: circular load") {
		t.Fatalf("expected a circular load error from requiring the entry script, got %v", result)
	}
	if got := output.String(); got != "main loaded\n" {
		t.Fatalf("expected one execution of the entry script, got %q", got)
	}
}

func writeModule(t *testing.T, dir, name, source string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func moduleTestEnvironment() (*object.Environment, *strings.Builder) {
	env := object.NewEnvironment()
	output := &strings.Builder{}
	env.Set("STDOUT", &object.Resource{Kind: "TEST", Handle: output}, object.BindingOptions{SuperGlobal: true})
	return env, output
}

func assertModuleResult(t *testing.T, result object.Object, expected string) {
	t.Helper()
	if result == nil || result.Inspect() != expected {
		t.Fatalf("expected %q, got %v", expected, result)
	}
}
