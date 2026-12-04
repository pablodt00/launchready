package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	var out bytes.Buffer
	if code := run([]string{"version"}, &out); code != 0 || out.String() != "launchready dev\n" {
		t.Fatalf("version: code %d, out %q", code, out.String())
	}
	if code := run(nil, &out); code != 2 {
		t.Fatalf("no args: code %d, want 2", code)
	}
}
