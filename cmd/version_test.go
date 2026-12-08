package cmd

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	t.Parallel()

	if os.Getenv("PROBE_TEST_VERSION") == "1" {
		rootCmd.SetArgs([]string{"--version"})
		err := rootCmd.Execute()
		if err != nil {
			t.Fatalf("execute: %v", err)
		}

		return
	}

	command := exec.Command(os.Args[0], "-test.run=^TestVersionFlag$")
	command.Env = append(os.Environ(), "PROBE_TEST_VERSION=1")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("version command failed: %v; output: %s", err, output)
	}

	want := "probe version " + Version + "\n"
	if !strings.HasPrefix(string(output), want) {
		t.Fatalf("unexpected version output: %s", output)
	}
}
