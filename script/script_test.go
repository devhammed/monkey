package script

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestStart checks script output, exit statuses, and located diagnostics.
func TestStart(t *testing.T) {
	const helperEnv = "MONKEY_TEST_RUN_SCRIPT"
	if os.Getenv(helperEnv) == "1" {
		os.Args = append(os.Args[:1], os.Args[3:]...)
		Start()
		os.Exit(0)
	}

	for _, tc := range []struct {
		name, source, stdout string
		missing              bool
		exitCode             int
		wantDiagnostic       []string
	}{
		{name: "success", source: `print("ran script")`, stdout: "ran script\n"},
		{name: "missing file", missing: true, exitCode: 1, wantDiagnostic: []string{"cannot read script", "test.monkey"}},
		{name: "runtime error", source: "print(\"before\")\nthrow error(\"boom\")\nprint(\"after\")", stdout: "before\n", exitCode: 1, wantDiagnostic: []string{"test.monkey:2:1", "RuntimeError: boom"}},
		{name: "syntax error", source: "print(\"before\")\nx = )", exitCode: 1, wantDiagnostic: []string{"test.monkey:2:5", "SyntaxError:"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			const name = "test.monkey"
			if !tc.missing {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(tc.source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestStart$", "--", name)
			cmd.Dir = dir
			cmd.Env = append(cmd.Environ(), helperEnv+"=1")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			stdout, err := cmd.Output()
			code := 0
			if err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatal(err)
				}
				code = exitErr.ExitCode()
			}
			if code != tc.exitCode || string(stdout) != tc.stdout {
				t.Fatalf("got exit %d, stdout %q, stderr %q; want exit %d, stdout %q", code, stdout, stderr.String(), tc.exitCode, tc.stdout)
			}
			if len(tc.wantDiagnostic) == 0 && stderr.Len() != 0 {
				t.Fatalf("unexpected stderr: %q", stderr.String())
			}
			for _, want := range tc.wantDiagnostic {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr = %q; want it to contain %q", stderr.String(), want)
				}
			}
		})
	}
}
