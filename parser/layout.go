package parser

import (
	"strings"
	"unicode/utf8"
)

// InsertLayout transforms Mirash source by inserting implicit {, ;, }
// based on indentation after layout keywords: where, let, of, do.
func InsertLayout(src []byte) []byte {
	l := &layouter{
		src: src,
		pos: 0,
		out: &strings.Builder{},
	}
	l.run()
	return []byte(l.out.String())
}

type layouter struct {
	src       []byte
	pos       int
	out       *strings.Builder
	stack     []int // indentation column stack
	col       int   // current column (1-based)
	line      int   // current line (1-based)
	firstItem []bool // whether the next item in each context is the first
}

func (l *layouter) run() {
	l.col = 1
	l.line = 1

	// Push a virtual top-level layout context at column 1
	// so that top-level definitions get semicolons between them.
	// firstItem=false: always insert ';' at top-level indentation transitions.
	l.stack = append(l.stack, 1)
	l.firstItem = append(l.firstItem, false)

	for l.pos < len(l.src) {
		ch := l.src[l.pos]

		// Skip string literals
		if ch == '"' {
			l.copyString()
			continue
		}

		// Handle comments
		if l.matchAt("--") {
			l.copyLineComment()
			continue
		}
		if l.matchAt("{-") {
			l.copyBlockComment()
			continue
		}

		// Newlines
		if ch == '\n' {
			l.out.WriteByte('\n')
			l.pos++
			l.col = 1
			l.line++
			l.handleNewline()
			continue
		}

		// Check for context-closing keyword (in)
		if l.matchWord("in") && len(l.stack) > 1 {
			// Close the let context (but never the virtual top-level context)
			l.out.WriteString("} ")
			l.stack = l.stack[:len(l.stack)-1]
			l.firstItem = l.firstItem[:len(l.firstItem)-1]
			// Don't advance past "in" — let the normal character copy handle it.
			// But we must stop popping to avoid closing non-let contexts.
			// Now copy "in" as regular text.
			l.copyN(2)
			continue
		}

		// Check for layout keyword
		if kw := l.checkLayoutKeyword(); kw != "" {
			l.copyN(len(kw))
			l.skipSpacesWriting()

			if l.pos < len(l.src) && l.src[l.pos] == '{' {
				// Explicit brace — don't insert layout
				continue
			}

			// Insert { and push indentation
			l.out.WriteByte('{')

			// Find the column of the next non-whitespace token
			if l.pos < len(l.src) && l.src[l.pos] == '\n' {
				// Keyword at end of line — next token on next line
				nextCol := l.peekNextTokenCol()
				l.stack = append(l.stack, nextCol)
				l.firstItem = append(l.firstItem, true)
			} else if l.pos < len(l.src) {
				// Next token on same line
				l.stack = append(l.stack, l.col)
				l.firstItem = append(l.firstItem, true)
			}
			continue
		}

		// Regular character
		l.copyChar()
	}

	// Close all remaining layout contexts except the virtual top-level one (index 0)
	for i := len(l.stack) - 1; i > 0; i-- {
		l.out.WriteByte('}')
	}
}

// handleNewline processes layout at the start of a new line.
func (l *layouter) handleNewline() {
	// Measure indentation without consuming yet
	indent := l.measureIndent()

	if indent < 0 {
		// Empty line or EOF
		return
	}

	// Check if next token is `in` — if so, don't insert semicolon
	nextIsIn := l.peekWordAt(indent)

	// Compare with stack
	for len(l.stack) > 0 {
		top := l.stack[len(l.stack)-1]
		if indent < top {
			// Don't close the virtual top-level context (index 0)
			if len(l.stack) <= 1 {
				break
			}
			// Less indentation — close this context
			l.out.WriteByte('}')
			l.stack = l.stack[:len(l.stack)-1]
			l.firstItem = l.firstItem[:len(l.firstItem)-1]
		} else if indent == top {
			if nextIsIn {
				// `in` will close the context — don't insert semicolon
				break
			}
			// Same indentation — insert semicolon (unless first item)
			if len(l.firstItem) > 0 && l.firstItem[len(l.firstItem)-1] {
				l.firstItem[len(l.firstItem)-1] = false
			} else {
				l.out.WriteByte(';')
			}
			break
		} else {
			// More indentation — continuation
			break
		}
	}
}

// peekWordAt checks if the word at the given column (on the current line) is "in".
func (l *layouter) peekWordAt(col int) bool {
	// Position is at start of line, col-1 spaces in
	off := l.pos + (col - 1)
	if off+2 > len(l.src) {
		return false
	}
	if string(l.src[off:off+2]) != "in" {
		return false
	}
	if off+2 < len(l.src) && isIdentChar(l.src[off+2]) {
		return false
	}
	return true
}

// measureIndent returns the column of the first non-space char on the current line,
// or -1 if the line is blank.
func (l *layouter) measureIndent() int {
	save := l.pos
	col := 1
	for save < len(l.src) && l.src[save] == ' ' {
		save++
		col++
	}
	if save >= len(l.src) || l.src[save] == '\n' {
		return -1 // blank line
	}
	// Check for comment-only line
	if save+1 < len(l.src) && l.src[save] == '-' && l.src[save+1] == '-' {
		return -1
	}
	return col
}

// peekNextTokenCol finds the column of the first non-space token after the current newline.
func (l *layouter) peekNextTokenCol() int {
	save := l.pos
	for save < len(l.src) {
		if l.src[save] == '\n' {
			save++
			col := 1
			for save < len(l.src) && l.src[save] == ' ' {
				save++
				col++
			}
			if save < len(l.src) && l.src[save] != '\n' {
				return col
			}
			// blank line, continue
		} else {
			save++
		}
	}
	return 1
}

// checkLayoutKeyword checks if the current position starts with a layout keyword.
func (l *layouter) checkLayoutKeyword() string {
	keywords := []string{"where", "let", "of", "do"}
	for _, kw := range keywords {
		if l.matchWord(kw) {
			return kw
		}
	}
	return ""
}

// matchWord checks if src[pos:] starts with a keyword preceded and followed by non-identifier chars.
func (l *layouter) matchWord(word string) bool {
	if l.pos+len(word) > len(l.src) {
		return false
	}
	// Must not be preceded by an identifier character
	if l.pos > 0 && isIdentChar(l.src[l.pos-1]) {
		return false
	}
	if string(l.src[l.pos:l.pos+len(word)]) != word {
		return false
	}
	end := l.pos + len(word)
	if end >= len(l.src) {
		return true
	}
	return !isIdentChar(l.src[end])
}

// matchAt checks if src[pos:] starts with the given string.
func (l *layouter) matchAt(s string) bool {
	if l.pos+len(s) > len(l.src) {
		return false
	}
	return string(l.src[l.pos:l.pos+len(s)]) == s
}

// skipSpacesWriting skips spaces and tabs, writing them to output.
func (l *layouter) skipSpacesWriting() {
	for l.pos < len(l.src) && (l.src[l.pos] == ' ' || l.src[l.pos] == '\t') {
		l.out.WriteByte(l.src[l.pos])
		l.pos++
		l.col++
	}
}

// copyChar copies one UTF-8 character from src to out.
func (l *layouter) copyChar() {
	_, size := utf8.DecodeRune(l.src[l.pos:])
	l.out.Write(l.src[l.pos : l.pos+size])
	l.pos += size
	l.col++
}

// copyN copies N bytes from src to out.
func (l *layouter) copyN(n int) {
	l.out.Write(l.src[l.pos : l.pos+n])
	l.col += n
	l.pos += n
}

// copyString copies a string literal from src to out.
func (l *layouter) copyString() {
	if l.matchAt(`"""`) {
		l.copyN(3)
		for l.pos < len(l.src) {
			if l.matchAt(`"""`) {
				l.copyN(3)
				return
			}
			if l.src[l.pos] == '\n' {
				l.out.WriteByte('\n')
				l.pos++
				l.col = 1
				l.line++
			} else {
				l.copyChar()
			}
		}
	} else {
		l.out.WriteByte('"')
		l.pos++
		l.col++
		for l.pos < len(l.src) {
			ch := l.src[l.pos]
			if ch == '"' {
				l.out.WriteByte('"')
				l.pos++
				l.col++
				return
			}
			if ch == '\\' && l.pos+1 < len(l.src) {
				l.out.WriteByte(ch)
				l.pos++
				l.col++
				l.copyChar()
				continue
			}
			if ch == '\n' {
				l.out.WriteByte('\n')
				l.pos++
				l.col = 1
				l.line++
				continue
			}
			l.copyChar()
		}
	}
}

// copyLineComment copies a -- line comment.
func (l *layouter) copyLineComment() {
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		l.out.WriteByte(l.src[l.pos])
		l.pos++
		l.col++
	}
}

// copyBlockComment copies a {- -} block comment (nestable).
func (l *layouter) copyBlockComment() {
	depth := 0
	for l.pos < len(l.src) {
		if l.matchAt("{-") {
			l.copyN(2)
			depth++
		} else if l.matchAt("-}") {
			l.copyN(2)
			depth--
			if depth == 0 {
				return
			}
		} else if l.src[l.pos] == '\n' {
			l.out.WriteByte('\n')
			l.pos++
			l.col = 1
			l.line++
		} else {
			l.copyChar()
		}
	}
}

func isIdentChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') || ch == '_' || ch == '\''
}
