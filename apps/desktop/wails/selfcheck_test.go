package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelfCheck_PassesAndWritesTheFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "result.txt")
	out := &bytes.Buffer{}
	if code := runSelfCheckCommand([]string{"clear-signal", selfCheckFlag, file}, out); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	want := "self-check ok " + version + "\n"
	got, err := os.ReadFile(file)
	if err != nil || string(got) != want || out.String() != want {
		t.Errorf("stdout %q, file %q (%v), want %q", out, got, err, want)
	}
}

func TestSelfCheck_OnlyTheFlagStartsIt(t *testing.T) {
	if selfCheckRequested([]string{"clear-signal"}) || selfCheckRequested([]string{"clear-signal", "--other"}) || !selfCheckRequested([]string{"clear-signal", "--self-check"}) {
		t.Error("only `--self-check` as the first argument starts the check")
	}
}

func TestSelfCheck_FailsWhenTheResultFileCannotBeWritten(t *testing.T) {
	out := &bytes.Buffer{}
	if code := runSelfCheckCommand([]string{"clear-signal", selfCheckFlag, filepath.Join(t.TempDir(), "no", "such", "dir", "r.txt")}, out); code != 1 || !strings.Contains(out.String(), "self-check failed") {
		t.Errorf("exit %d: %s", code, out)
	}
}
