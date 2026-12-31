package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCLI checks that main starts the REPL without arguments and runs a file otherwise.
func TestCLI(t *testing.T) {
	const helperEnv = "MONKEY_TEST_RUN_CLI"
	if os.Getenv(helperEnv) == "1" {
		os.Args = append(os.Args[:1], os.Args[3:]...)
		main()
		os.Exit(0)
	}

	file := filepath.Join(t.TempDir(), "hello.monkey")
	if err := os.WriteFile(file, []byte("print(\"script output\")\n"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, stdin, want string
		args              []string
	}{
		{name: "REPL", stdin: "40 + 2\n", want: ">> 42\n"},
		{name: "script", args: []string{file}, want: "script output\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), os.Args[0], append([]string{"-test.run=^TestCLI$", "--"}, tc.args...)...)
			cmd.Env = append(cmd.Environ(), helperEnv+"=1")
			cmd.Stdin = strings.NewReader(tc.stdin)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			stdout, err := cmd.Output()
			if err != nil || stderr.Len() != 0 {
				t.Fatalf("CLI exited with %v; stderr: %q", err, stderr.String())
			}
			if tc.args == nil && !strings.Contains(string(stdout), tc.want) || tc.args != nil && string(stdout) != tc.want {
				t.Fatalf("stdout = %q; want %q from %s", stdout, tc.want, tc.name)
			}
		})
	}
}
