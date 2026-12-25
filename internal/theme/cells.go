package theme

import "unicode/utf8"

// RuneCells reports how many terminal columns a rune occupies: two for East
// Asian Wide and Fullwidth characters and emoji, none for combining marks,
// zero-width marks and control characters.
//
// It is not a complete implementation of UAX #11, which needs a generated
// table, but it covers what people put in a label. A symbol measured too narrow
// makes its line wrap, and a wrapped line breaks every redraw after it.
func RuneCells(r rune) int {
	switch {
	case r < 0x20, r >= 0x7f && r <= 0x9f: // control characters
		return 0
	case r >= 0x0300 && r <= 0x036f: // combining diacriticals
		return 0
	case r >= 0x200b && r <= 0x200f, r == 0xfeff: // zero-width and marks
		return 0
	case r < 0x1100:
		return 1
	case r >= 0x2300 && r <= 0x2bff:
		return symbolCells(r)
	case r <= 0x115f, // Hangul Jamo
		r >= 0x2e80 && r <= 0x303e,   // CJK radicals, Kangxi, punctuation
		r >= 0x3041 && r <= 0x4dbf,   // Hiragana, Katakana, compat, CJK extension A
		r >= 0x4e00 && r <= 0xa4cf,   // CJK unified, Yi
		r >= 0xac00 && r <= 0xd7a3,   // Hangul syllables
		r >= 0xf900 && r <= 0xfaff,   // CJK compatibility ideographs
		r >= 0xfe30 && r <= 0xfe6f,   // CJK compatibility forms
		r >= 0xff00 && r <= 0xff60,   // fullwidth forms
		r >= 0xffe0 && r <= 0xffe6,   // fullwidth signs
		r >= 0x1f300 && r <= 0x1f64f, // emoji
		r >= 0x1f680 && r <= 0x1f6c5, // transport; the gaps are narrow symbols
		r == 0x1f6cc, r >= 0x1f6d0 && r <= 0x1f6d2, r >= 0x1f6d5 && r <= 0x1f6d7,
		r >= 0x1f6dc && r <= 0x1f6df, r == 0x1f6eb, r == 0x1f6ec, r >= 0x1f6f4 && r <= 0x1f6fc,
		r == 0x1f18e, r >= 0x1f191 && r <= 0x1f19a, // squared words, such as NEW
		r >= 0x1f7e0 && r <= 0x1f7f0, // colored circles and squares
		r >= 0x1f900 && r <= 0x1f9ff,
		r >= 0x1fa70 && r <= 0x1faff,
		r >= 0x20000 && r <= 0x3fffd: // CJK extensions B onward
		return 2
	default:
		return 1
	}
}

// symbolCells covers the blocks where wide emoji sit among narrow symbols.
func symbolCells(r rune) int {
	switch r {
	case '⌚', '⌛', '⏩', '⏪', '⏫', '⏬', '⏰', '⏳', '◽', '◾', '☔', '☕',
		'♈', '♉', '♊', '♋', '♌', '♍', '♎', '♏', '♐', '♑', '♒', '♓',
		'♿', '⚓', '⚡', '⚪', '⚫', '⚽', '⚾', '⛄', '⛅', '⛎', '⛔', '⛪',
		'⛲', '⛳', '⛵', '⛺', '⛽', '✅', '✊', '✋', '✨', '❌', '❎', '❓',
		'❔', '❕', '❗', '➕', '➖', '➗', '➰', '➿', '⬛', '⬜', '⭐', '⭕':
		return 2
	}
	return 1
}

// DrawnCells is how many terminal columns s occupies once drawn, ignoring any
// ANSI escape sequence in it: a theme's colors take no space.
func DrawnCells[T string | []byte](s T) int {
	n := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && (s[i] < 0x40 || s[i] > 0x7e) {
				i++
			}
			i++ // the final byte of the CSI sequence
			continue
		}
		r, size := utf8.DecodeRuneInString(string(s[i:min(i+utf8.UTFMax, len(s))]))
		n += RuneCells(r)
		i += size
	}
	return n
}
