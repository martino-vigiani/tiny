package widgets

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/martino-vigiani/tiny/internal/spec"
)

func init() {
	Register(spec.TypeEditor, editorWidget{})
}

type editorWidget struct{}

func (editorWidget) Run(ctx context.Context, s spec.Step, env *Env) (any, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	PrintHeader(env, s.Prompt())
	// The editor command comes from the ENVIRONMENT ONLY, never from the spec.
	//
	// A spec is meant to be inert: something you can be sent, or generate from
	// an untrusted issue, and run without consequence. Honouring a spec's
	// `editor:` field made that false — `editor: /usr/bin/env sh` with the
	// step's own default as the script body is arbitrary code execution, and
	// `editor: /bin/cp /etc/passwd` puts the file's contents in the payload.
	// The field is still parsed, so old specs load, and deliberately ignored.
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if env.IsTTY && editor != "" {
		if v, ok, err := editUntilValid(ctx, s, env, editor); ok || err != nil {
			return v, err
		}
	}
	return readMultiline(ctx, s, env)
}

// editUntilValid opens the editor until its text satisfies the step's own
// rules, reopening it on the rejected text so nothing has to be typed twice.
// It reports false when there is no editor to run or no one left to run it.
func editUntilValid(ctx context.Context, s spec.Step, env *Env, editor string) (string, bool, error) {
	for {
		text, err := runEditor(ctx, s, editor)
		if err != nil {
			return "", false, nil
		}
		problem := ""
		if text != "" {
			problem = s.Rule().Check(text)
		} else if s.Required {
			problem = "This field is required."
		}
		if problem == "" {
			return text, true, nil
		}
		// The next editor would cover the message at once, so wait for enter.
		PrintError(env, problem)
		PrintNote(env, "Press enter to edit it again.")
		if _, eof, err := ReadInput(env); err != nil || eof {
			return "", false, err
		}
		s.Default = text
	}
}

// endOfText is the sentinel that closes multi-line entry: a line containing
// nothing but a single dot, the convention SMTP and `ed` have used for decades.
// A blank line cannot serve as the terminator, because blank lines are exactly
// what multi-line text is made of.
const endOfText = "."

// readMultiline collects text a line at a time until the sentinel or EOF.
//
// This is the path taken whenever no editor can be launched — no $EDITOR, no
// terminal, a pipe, CI. Before, it read a single line and returned it, so
// multi-line content was simply impossible without an editor: the one thing the
// step exists for.
func readMultiline(ctx context.Context, s spec.Step, env *Env) (any, error) {
	PrintNote(env, "Type the content; finish with a line containing only "+endOfText)
	var lines []string
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		PrintPrompt(env, "")
		line, eof, err := ReadInput(env)
		if err != nil {
			return nil, err
		}
		if line == endOfText {
			break
		}
		if eof {
			if len(lines) > 0 {
				break
			}
			if def, ok := s.Default.(string); ok && def != "" {
				return def, nil
			}
			if s.Required {
				return nil, unexpectedEOF(s.Key)
			}
			return "", nil
		}
		lines = append(lines, line)
	}

	// Trailing blank lines are an artefact of typing, not content.
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		if def, ok := s.Default.(string); ok && def != "" {
			return def, nil
		}
		if s.Required {
			PrintError(env, "This field is required.")
			return readMultiline(ctx, s, env)
		}
		return "", nil
	}
	text := strings.Join(lines, "\n")
	if problem := s.Rule().Check(text); problem != "" {
		PrintError(env, problem)
		return readMultiline(ctx, s, env)
	}
	return text, nil
}

func runEditor(ctx context.Context, s spec.Step, editor string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp("", "tiny-editor-*")
	if err != nil {
		return "", err
	}
	path := tmp.Name()
	defer os.Remove(path)
	if def, ok := s.Default.(string); ok {
		if _, err := tmp.WriteString(def); err != nil {
			tmp.Close()
			return "", err
		}
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	fields := strings.Fields(editor)
	if len(fields) == 0 {
		return "", fmt.Errorf("empty editor command")
	}
	args := append(append([]string{}, fields[1:]...), path)
	cmd := exec.CommandContext(ctx, fields[0], args...)
	cmd.Stdin = os.Stdin
	// The editor's own chatter goes to the UI stream, not to stdout. Some real
	// editors print warnings on startup, and stdout carries the payload: one
	// line from `code -w` or `emacsclient` would corrupt the JSON.
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(content), "\r\n"), nil
}
