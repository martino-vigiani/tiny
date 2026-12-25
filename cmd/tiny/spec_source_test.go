package main

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// `tiny <(generate-spec)` hands over a pipe. The spec used to be read once to
// check it and once to parse it, and the second read of a pipe is empty.
func TestSpecFromAPipe(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no /dev/fd")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := w.WriteString("steps: [{type: input, key: name, title: N, default: x}]\n"); err != nil {
		t.Fatal(err)
	}
	w.Close()

	cmd := tinyCommand("-compact", "-defaults", "/dev/fd/3")
	cmd.ExtraFiles = []*os.File{r}
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != `{"name":"x"}` {
		t.Errorf("tiny /dev/fd/3 = %q, %v", out, err)
	}
}
