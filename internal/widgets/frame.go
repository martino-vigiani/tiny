package widgets

// In-place redrawing for the interactive mode.
//
// A frame is the block of lines a live prompt occupies. Redrawing means winding
// the cursor back to where the last frame started and writing the new one over
// it, which is why the number of lines the previous frame occupied has to be
// tracked exactly. Everything is appended into the Env's reusable buffer and
// flushed with a single write, so a keystroke costs one write(2) and no
// allocation.
//
// There is no render loop, no timer and no goroutine: between keystrokes the
// process is blocked in read(2), using no CPU at all.

import (
	"strings"

	"golang.org/x/term"

	"github.com/martino-vigiani/tiny/internal/theme"
)

// frame tracks the block of lines the live prompt occupies.
type frame struct {
	rows   int // lines in the frame being built
	drawn  int // lines the previous frame occupied
	line   int // where the line being built starts in Env.buf
	width  int
	height int
}

// termSize returns the usable terminal size, falling back to a conventional
// 80x24 when it cannot be determined (a pipe, a terminal that will not say).
func (e *Env) termSize() (int, int) {
	if e.Size != nil {
		return e.Size()
	}
	w, h, err := term.GetSize(e.StdinFd)
	if err != nil || w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}

// begin winds the cursor back to the start of the previous frame.
// appendFramed appends a themed fragment, turning each newline into a carriage
// return plus newline.
//
// Theme decoration carries its own newlines — the default header opens with a
// blank line — and raw mode has cleared OPOST, so those newlines move the
// cursor down without returning it to column 0. Writing them verbatim renders
// the frame as a staircase.
func (e *Env) appendFramed(fragment string) {
	for {
		i := strings.IndexByte(fragment, '\n')
		if i < 0 {
			break
		}
		e.buf = append(e.buf, fragment[:i]...)
		e.buf = append(e.buf, '\r', '\n')
		fragment = fragment[i+1:]
		e.frame.line = len(e.buf)
	}
	e.buf = append(e.buf, fragment...)
}

// reset forgets the previous frame, so the next one starts where the cursor is
// instead of winding back into whatever the last widget left on screen.
func (e *Env) reset() {
	e.frame.drawn = 0
}

func (e *Env) begin() {
	e.frame.width, e.frame.height = e.termSize()
	e.buf = append(e.buf, theme.ColumnZero...)
	e.buf = theme.AppendCursorUp(e.buf, e.frame.drawn-1)
	e.frame.rows = 0
	e.frame.line = len(e.buf)
}

// endLine closes a line of the frame. EraseEOL is what stops a line shorter
// than the one it replaces from leaving the old tail visible to its right.
func (e *Env) endLine() {
	e.buf = append(e.buf, theme.EraseEOL...)
	// Raw mode clears OPOST, so the terminal no longer turns a newline into
	// carriage-return-plus-newline. A bare \n moves down without returning to
	// column 0, and the frame renders as a staircase.
	e.buf = append(e.buf, '\r', '\n')
	e.frame.rows++
	e.frame.line = len(e.buf)
}

// end finishes the frame and writes it.
//
// The last line deliberately does not end in a newline: the cursor stays on it,
// and that is the position begin() winds back from. EraseBelow clears in one
// sequence both the rest of that line and every line a taller previous frame
// occupied.
func (e *Env) end() {
	e.buf = append(e.buf, theme.EraseBelow...)
	e.frame.rows++
	e.frame.drawn = e.frame.rows
	e.emit()
}

// room is how many columns are left on the line being built. The last column
// stays empty: a terminal that has written there may wrap.
func (e *Env) room() int {
	return e.frame.width - 1 - theme.DrawnCells(e.buf[e.frame.line:])
}

// appendClipped appends s to the frame, clipped with the theme's ellipsis so
// that it leaves reserve columns for what follows it on the line.
//
// Clipping is not cosmetic. A line wider than the terminal wraps onto a second
// physical row, the frame's line count — which the whole redraw depends on —
// goes wrong, and the next frame overwrites the wrong part of the screen.
//
// Width is counted in terminal CELLS, not runes: a CJK ideograph occupies two,
// so counting runes let an ordinary Japanese label wrap at about half the
// terminal width and corrupt every redraw after it. What is already on the line
// is measured rather than passed in, because a theme decides how wide the
// markers and prefixes around the text are.
func (e *Env) appendClipped(s string, reserve int) {
	limit := e.room() - reserve
	if limit <= 0 {
		return
	}
	if cellWidth(s) <= limit {
		e.appendText(s)
		return
	}
	ellipsis := e.look().Ellipsis
	keep := limit - cellWidth(ellipsis)
	if keep < 1 {
		ellipsis, keep = "", limit
	}
	cells := 0
	cut := len(s)
	for i, r := range s {
		w := theme.RuneCells(r)
		if cells+w > keep {
			cut = i
			break
		}
		cells += w
	}
	e.appendText(s[:cut])
	e.buf = append(e.buf, ellipsis...)
}

// appendNoteClipped appends an explanation after gap, or nothing at all when
// the line has no room left for any of its text.
func (e *Env) appendNoteClipped(gap, note string) {
	t := e.look()
	if e.room() <= len(gap)+theme.DrawnCells(t.NoteOpen) {
		return
	}
	e.buf = append(e.buf, gap...)
	e.buf = append(e.buf, t.NoteOpen...)
	e.appendClipped(note, 0)
	e.buf = append(e.buf, t.NoteClose...)
}

// cellWidth is how many terminal columns a string occupies.
func cellWidth(s string) int {
	n := 0
	for _, r := range s {
		n += theme.RuneCells(r)
	}
	return n
}

// hideCursor and showCursor bracket a live prompt: the caret is drawn as a
// themed symbol, so the hardware cursor would only flicker at the end of the
// frame.
func (e *Env) hideCursor() { WriteUI(e, theme.HideCursor) }
func (e *Env) showCursor() { WriteUI(e, theme.ShowCursor) }

// visibleRows is how many options fit: the step's own height cap, further
// limited by the space the terminal actually has left after everything else the
// frame draws.
//
// Getting this wrong is not a cosmetic overflow. A frame taller than the
// terminal makes the screen scroll, and the next redraw then winds the cursor
// back to somewhere that is no longer where the frame started — so the display
// degrades further with every keystroke. The caller must therefore count ALL of
// its chrome, the header's own blank line included.
func (e *Env) visibleRows(stepHeight, chrome int) int {
	fits := e.frame.height - chrome
	if fits < 1 {
		fits = 1
	}
	if stepHeight > 0 && stepHeight < fits {
		return stepHeight
	}
	return fits
}
