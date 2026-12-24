package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	copyDir := t.TempDir()
	if err := os.CopyFS(copyDir, os.DirFS("../../vectors")); err != nil {
		t.Fatal(err)
	}
	editedDir := t.TempDir()
	if err := os.CopyFS(editedDir, os.DirFS("../../vectors")); err != nil {
		t.Fatal(err)
	}
	// The values stay correct, only the bytes change
	f := filepath.Join(editedDir, "typehashes.json")
	raw, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, append(raw, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"built-in", []string{"vectors", "verify"}, 0, "ok    typehashes.json"},
		{"identical copy", []string{"vectors", "verify", "--dir", copyDir}, 0, "ok    jcs-cid.json"},
		{"edited copy", []string{"vectors", "verify", "--dir", editedDir}, 1, "differs from the released file"},
		{"no directory", []string{"vectors", "verify", "--dir", filepath.Join(copyDir, "none")}, 1, "9 vector file(s) failed"},
		{"help", []string{"--help"}, 0, "Usage:"},
		{"no arguments", nil, 2, "Usage:"},
		{"unknown command", []string{"vectors", "list"}, 2, "Usage:"},
		{"unknown flag", []string{"vectors", "verify", "--x"}, 2, "Usage:"},
		{"extra argument", []string{"vectors", "verify", "x"}, 2, "Usage:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := run(tt.args, &out, &out); code != tt.code {
				t.Errorf("exit code %d, want %d", code, tt.code)
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("output %q does not contain %q", out.String(), tt.want)
			}
		})
	}
}
