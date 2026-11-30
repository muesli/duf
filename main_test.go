package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

const mountWarning = "/unavailable: permission denied"

func TestJSONWarnings(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{name: "enabled", args: []string{"--json", "--warnings"}, want: mountWarning + "\n"},
		{name: "disabled", args: []string{"--json"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"-test.run=^TestJSONWarningsProcess$", "--"}, tc.args...)
			cmd := exec.Command(os.Args[0], args...)
			cmd.Env = append(os.Environ(), "DUF_TEST_JSON_WARNINGS=1")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			stdout, err := cmd.Output()
			if err != nil {
				t.Fatalf("duf %v: %v\nstderr: %s", tc.args, err, &stderr)
			}
			var got []Mount
			if err := json.Unmarshal(stdout, &got); err != nil {
				t.Fatalf("invalid JSON on stdout: %v\n%s", err, stdout)
			}
			if len(got) != 1 || got[0].Mountpoint != "/" {
				t.Errorf("unexpected mounts on stdout: %+v", got)
			}
			if stderr.String() != tc.want {
				t.Errorf("stderr = %q, want %q", stderr.String(), tc.want)
			}
		})
	}
}

func TestJSONWarningsProcess(t *testing.T) {
	if os.Getenv("DUF_TEST_JSON_WARNINGS") != "1" {
		return
	}
	os.Args = append(os.Args[:1], os.Args[3:]...)
	run(func() ([]Mount, []string, error) {
		return []Mount{{Mountpoint: "/"}}, []string{mountWarning}, nil
	})
	os.Exit(0)
}
