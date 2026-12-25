package widgets

import (
	"bufio"
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/martino-vigiani/tiny/internal/keys"
	"github.com/martino-vigiani/tiny/internal/spec"
)

// hostile carries a C0 sequence (OSC 52, which writes the clipboard) and a C1
// one: U+009B alone is a control sequence introducer.
const hostile = "x\x1b]52;c;QUJD\a\u009b2Jy"

// Every text field of every step type is drawn somewhere. None of them may
// reach the terminal with a control character still in it.
func TestSpecTextCannotDriveTheTerminal(t *testing.T) {
	for _, typ := range spec.AllStepTypes() {
		for _, rich := range []bool{false, true} {
			s := spec.Step{
				Type: typ, Key: "k", Title: hostile, Placeholder: hostile, Message: hostile,
				Options: []string{hostile}, Labels: []string{hostile + "l"}, Descriptions: []string{hostile},
				Headers: []string{hostile}, Rows: [][]string{{hostile}}, Selectable: true,
			}
			switch typ {
			case spec.TypeInput, spec.TypeEditor, spec.TypePassword, spec.TypeSelect:
				s.Default = hostile
			case spec.TypeTable:
				s.Default = 0
			case spec.TypeFile:
				s.Root = t.TempDir()
			}
			var out bytes.Buffer
			env := &Env{In: bufio.NewReader(strings.NewReader("")), Out: &out, Rich: rich, Keys: &keys.Script{}}
			if _, err := RunStep(context.Background(), s, env); err != nil {
				t.Fatalf("%s (rich %v): %v", typ, rich, err)
			}
			if got := out.String(); strings.Contains(got, "\x1b]") || strings.ContainsAny(got, "\a\u009b") {
				t.Errorf("%s (rich %v) wrote a control sequence from the spec: %q", typ, rich, got)
			}
			if !strings.Contains(out.String(), "x]52;c;QUJD2Jy") {
				t.Errorf("%s (rich %v) lost the printable text: %q", typ, rich, out.String())
			}
		}
	}
}
