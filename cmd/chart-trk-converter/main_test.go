package main

import (
	"bytes"
	"testing"
)

func TestRunRequiresInputAndOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stderr.Len() == 0 { t.Fatal("expected usage/error output") }
}

func TestRunRejectsSameInputAndOutputPath(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-in", "same.trk", "-out", "same.trk"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
}
