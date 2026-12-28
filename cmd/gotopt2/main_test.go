package main

import (
	"os"
	"os/exec"
	"testing"
)

func TestHelpExitCode(t *testing.T) {
	if os.Getenv("BE_CRASHER") == "1" {
		// Mock the stdin so it reads a config
		r, w, _ := os.Pipe()
		w.WriteString("flags:\n- name: foo\n  type: string\n")
		w.Close()
		os.Stdin = r

		os.Args = []string{"gotopt2", "--help"}
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestHelpExitCode")
	cmd.Env = append(os.Environ(), "BE_CRASHER=1")
	err := cmd.Run()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		if e.ExitCode() != 11 {
			t.Fatalf("expected exit code 11, got %d", e.ExitCode())
		}
		return
	}
	t.Fatalf("process ran with err %v, want exit status 11", err)
}

func TestVersion(t *testing.T) {
	if os.Getenv("BE_CRASHER") == "1" {
		// No stdin is provided on purpose: --version must not wait for a
		// configuration to arrive.
		os.Args = []string{"gotopt2", "--version"}
		main()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestVersion$")
	cmd.Env = append(os.Environ(), "BE_CRASHER=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("process ran with err %v, want exit status 0 (output: %q)", err, out)
	}
	if got, want := string(out), "gotopt2 version dev\n"; got != want {
		t.Errorf("--version printed %q, want %q", got, want)
	}
}

func TestWantsVersion(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "long flag", args: []string{"--version"}, want: true},
		{name: "short flag", args: []string{"-version"}, want: true},
		{name: "after other flags", args: []string{"--foo=bar", "--version"}, want: true},
		{name: "no arguments", args: nil, want: false},
		{name: "other flag", args: []string{"--verbose"}, want: false},
		{name: "after terminator", args: []string{"--", "--version"}, want: false},
		{name: "after positional argument", args: []string{"file", "--version"}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := wantsVersion(tc.args); got != tc.want {
				t.Errorf("wantsVersion(%q) = %v, want %v", tc.args, got, tc.want)
			}
		})
	}
}
