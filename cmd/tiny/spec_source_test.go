package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// `tiny <(generate-spec)` hands over a pipe. The spec used to be read once to
// check it and once to parse it, and the second read of a pipe is empty.
func TestSpecFromAPipe(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary; skipped under -short")
	}
	if runtime.GOOS == "windows" {
		t.Skip("no /dev/fd")
	}
	bin := filepath.Join(t.TempDir(), binaryName)
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("building tiny: %v\n%s", err, out)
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

	cmd := exec.Command(bin, "-compact", "-defaults", "/dev/fd/3")
	cmd.ExtraFiles = []*os.File{r}
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != `{"name":"x"}` {
		t.Errorf("tiny /dev/fd/3 = %q, %v", out, err)
	}
}
