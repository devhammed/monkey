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
	leaf := writeModule(t, dir, "leaf.monkey", moduleExecutionMarker(dir)+`Value = 42`)
	parent := writeModule(t, dir, "parent.monkey", `Leaf = require(DIR + "/leaf.monkey")`)
	env := object.NewEnvironment()
	source := fmt.Sprintf(`
load = fn() { require(%q) }
first = load().Leaf
second = require(%q)
[first == second, second.Value]`, parent, dir+string(filepath.Separator)+"."+string(filepath.Separator)+"leaf.monkey")
	assertModuleResult(t, Run(source, "main.monkey", dir, true, env), "[true, 42]")
	assertModuleResult(t, Run(fmt.Sprintf(`require(%q) == first`, leaf), "main.monkey", dir, true, env), "true")
	assertModuleExecutions(t, dir, 1)

	otherEnv := object.NewEnvironment()
	assertModuleResult(t, Run(fmt.Sprintf(`require(%q).Value`, leaf), "main.monkey", dir, true, otherEnv), "42")
	assertModuleExecutions(t, dir, 2)
}

// TestRequireSourceDefaults checks that module functions keep their own source metadata.
func TestRequireSourceDefaults(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "source.monkey", `FILE = "override"
DIR = "override"
MAIN = true
del FILE, DIR, MAIN
Source = fn() { [FILE, DIR, MAIN] }`)
	source := fmt.Sprintf(`module = require(%q)
[module.Source(), module.FILE, module.DIR, module.MAIN, FILE, DIR, MAIN]`, file)
	result := Run(source, "main.monkey", "main-dir", true, object.NewEnvironment())
	assertModuleResult(t, result, fmt.Sprintf("[[%s, %s, false], null, null, null, main.monkey, main-dir, true]", file, dir))
}

// TestRequireResolvesSymlinkAliases checks that a symlink and its target share
// one cached module instance.
func TestRequireResolvesSymlinkAliases(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "original.monkey", moduleExecutionMarker(dir))
	alias := filepath.Join(dir, "alias.monkey")
	if err := os.Symlink(file, alias); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	source := fmt.Sprintf(`require(%q) == require(%q)`, alias, file)
	assertModuleResult(t, Run(source, "main.monkey", dir, true, object.NewEnvironment()), "true")
	assertModuleExecutions(t, dir, 1)
}

// TestRequireCachesModuleErrorsWithoutCachingCallerTrace checks that a module
// that raises an error runs once but each load reports its own call site.
func TestRequireCachesModuleErrorsWithoutCachingCallerTrace(t *testing.T) {
	dir := t.TempDir()
	file := writeModule(t, dir, "broken.monkey", moduleExecutionMarker(dir)+`throw error("broken")`)
	env := object.NewEnvironment()
	source := fmt.Sprintf("try { require(%q) } catch (err) { first = err }\ntry { require(%q) } catch (err) { second = err }\nfirst == second", file, file)
	assertModuleResult(t, Run(source, "main.monkey", dir, true, env), "true")
	assertModuleExecutions(t, dir, 1)
	binding, ok := env.Get("second")
	evalErr, isError := binding.(*object.Error)
	if !ok || !isError || evalErr.Position.File != file || len(evalErr.Trace) != 1 || evalErr.Trace[0].Position.Line != 2 {
		t.Fatalf("expected module origin and only the second call site, got %v", binding)
	}
}

// TestRequireRejectsCircularLoads checks that a two-module dependency cycle
// raises an error naming the module being loaded again.
func TestRequireRejectsCircularLoads(t *testing.T) {
	dir := t.TempDir()
	first := writeModule(t, dir, "first.monkey", `require(DIR + "/second.monkey")`)
	writeModule(t, dir, "second.monkey", `require(DIR + "/first.monkey")`)
	result := Run(fmt.Sprintf(`require(%q)`, first), "main.monkey", dir, true, object.NewEnvironment())
	evalErr, ok := object.AsRaisedError(result)
	if !ok || !strings.Contains(evalErr.Message, "require: circular load") || !strings.Contains(evalErr.Message, "first.monkey") {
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

func moduleExecutionMarker(dir string) string {
	return fmt.Sprintf("marker = open(%q, \"a\")\nwrite(marker, \"x\")\nclose(marker)\n", filepath.Join(dir, "executions"))
}

func assertModuleExecutions(t *testing.T, dir string, want int) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "executions"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != strings.Repeat("x", want) {
		t.Fatalf("expected %d execution markers, got %q", want, data)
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
	env.Set("STDOUT", &object.Resource{Kind: "TEST", Handle: output})
	return env, output
}

func assertModuleResult(t *testing.T, result object.Object, expected string) {
	t.Helper()
	if result == nil || result.Inspect() != expected {
		t.Fatalf("expected %q, got %v", expected, result)
	}
}
