package mice

import (
	"errors"
	"fmt"
	"strings"
)

// The declarations of MICE, the grammar of libpkg's decl.c: a header of kind
// and name, then statements "a.b = value" and blocks "a { ... }", one a line,
// with comments from #. A bare "-" removes what was said.

type statement struct {
	path  []string
	value string
}

type declReader struct {
	text string
	at   int
	line int
}

const wordEnds = " \t\r\n.={}#\""

func (r *declReader) peek() byte {
	if r.at < len(r.text) {
		return r.text[r.at]
	}
	return 0
}

func (r *declReader) blanks() {
	for c := r.peek(); c == ' ' || c == '\t' || c == '\r'; c = r.peek() {
		r.at++
	}
}

func (r *declReader) between() {
	for {
		r.blanks()
		if r.peek() == '#' {
			for r.peek() != 0 && r.peek() != '\n' {
				r.at++
			}
		}
		if r.peek() != '\n' {
			return
		}
		r.at++
		r.line++
	}
}

func (r *declReader) endOfLine() bool {
	r.blanks()
	return strings.IndexByte("\x00\n#}", r.peek()) >= 0
}

// word reads a bare word or a quoted string. A bare value may hold dots and =.
func (r *declReader) word(value bool) (string, error) {
	bare := func(c byte) bool {
		return c != 0 && (strings.IndexByte(wordEnds, c) < 0 || (value && (c == '.' || c == '=')))
	}
	if r.peek() != '"' {
		start := r.at
		for bare(r.peek()) {
			r.at++
		}
		if r.at == start {
			return "", errors.New("a name or a value was expected")
		}
		return r.text[start:r.at], nil
	}
	var b strings.Builder
	for r.at++; r.peek() != '"'; r.at++ {
		c := r.peek()
		if c == 0 || c == '\n' {
			return "", errors.New("a string is not closed")
		}
		if c == '\\' {
			r.at++
			switch c = r.peek(); c {
			case 'n':
				c = '\n'
			case '"', '\\':
			default:
				return "", errors.New("no such escape")
			}
		}
		b.WriteByte(c)
	}
	r.at++
	return b.String(), nil
}

// parseDecl returns the statements of a declaration of the given kind, braces
// folded into the paths
func parseDecl(text, kind string) ([]statement, error) {
	r := &declReader{text: text, line: 1}
	out, err := r.statements(kind)
	if err != nil {
		return nil, fmt.Errorf("line %d: %w", r.line, err)
	}
	return out, nil
}

func (r *declReader) statements(kind string) ([]statement, error) {
	r.between()
	if k, err := r.word(false); err != nil || k != kind {
		return nil, fmt.Errorf("not a declaration of %s", kind)
	}
	r.blanks()
	if _, err := r.word(true); err != nil {
		return nil, err
	}
	// the whole text may be a block of its header
	var open [][]string
	r.blanks()
	if r.peek() == '{' {
		r.at++
		open = append(open, nil)
	}
	whole := len(open)
	if !r.endOfLine() {
		return nil, errors.New("more after the header")
	}

	var out []statement
	var prefix []string
	for {
		r.between()
		if r.peek() == 0 {
			break
		}
		if r.peek() == '}' {
			if len(open) == 0 {
				return nil, errors.New("a brace closes nothing")
			}
			r.at++
			prefix = open[len(open)-1]
			open = open[:len(open)-1]
			if !r.endOfLine() {
				return nil, errors.New("more after a brace")
			}
			continue
		}
		path := append([]string(nil), prefix...)
		for {
			part, err := r.word(false)
			if err != nil {
				return nil, err
			}
			path = append(path, part)
			if r.peek() != '.' {
				break
			}
			r.at++
		}
		r.blanks()
		if r.peek() == '{' {
			r.at++
			open = append(open, prefix)
			prefix = path
			if !r.endOfLine() {
				return nil, errors.New("more after a brace")
			}
			continue
		}
		if r.peek() != '=' {
			return nil, errors.New("= or { was expected")
		}
		r.at++
		r.blanks()
		s := statement{path: path}
		removes := r.peek() == '-' && (r.at+1 == len(r.text) || strings.IndexByte(wordEnds, r.text[r.at+1]) >= 0)
		if removes {
			r.at++
		} else {
			value, err := r.word(true)
			if err != nil {
				return nil, err
			}
			s.value = value
		}
		if !r.endOfLine() {
			return nil, errors.New("a value with blanks is quoted")
		}
		if !removes {
			out = append(out, s)
		}
	}
	if len(open) > whole {
		return nil, errors.New("a brace is not closed")
	}
	return out, nil
}
