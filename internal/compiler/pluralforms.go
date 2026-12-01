// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler

import (
	"fmt"
	"strconv"
	"strings"
)

// pluralExpr evaluates a gettext plural expression for n.
type pluralExpr func(n int64) int64

// parsePluralForms parses a header value such as
// "nplurals=2; plural=(n != 1);" into nplurals and the plural expression.
func parsePluralForms(header string) (int, pluralExpr, error) {
	var nplurals int
	var expr string
	for _, part := range strings.Split(header, ";") {
		key, val, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "nplurals":
			n, err := strconv.Atoi(strings.TrimSpace(val))
			if err != nil || n < 1 {
				return 0, nil, fmt.Errorf("invalid nplurals in Plural-Forms %q", header)
			}
			nplurals = n
		case "plural":
			expr = val
		}
	}
	if nplurals == 0 || strings.TrimSpace(expr) == "" {
		return 0, nil, fmt.Errorf("Plural-Forms %q needs nplurals and plural", header)
	}

	p := &exprParser{src: expr}
	p.next()
	f, err := p.parseTernary()
	if err != nil {
		return 0, nil, fmt.Errorf("Plural-Forms %q: %w", header, err)
	}
	if p.tok != "" {
		return 0, nil, fmt.Errorf("Plural-Forms %q: unexpected %q", header, p.tok)
	}
	return nplurals, f, nil
}

// exprParser is a recursive-descent parser for the C-like gettext plural
// expression grammar: ?: || && == != < > <= >= + - * / % ! ( ) n integers.
type exprParser struct {
	src string
	pos int
	tok string
}

func (p *exprParser) next() {
	for p.pos < len(p.src) && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t') {
		p.pos++
	}
	if p.pos >= len(p.src) {
		p.tok = ""
		return
	}
	for _, op := range []string{"||", "&&", "==", "!=", "<=", ">="} {
		if strings.HasPrefix(p.src[p.pos:], op) {
			p.tok = op
			p.pos += 2
			return
		}
	}
	start := p.pos
	if c := p.src[p.pos]; c >= '0' && c <= '9' {
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
	} else {
		p.pos++
	}
	p.tok = p.src[start:p.pos]
}

func (p *exprParser) expect(tok string) error {
	if p.tok != tok {
		return fmt.Errorf("expected %q, found %q", tok, p.tok)
	}
	p.next()
	return nil
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func (p *exprParser) parseTernary() (pluralExpr, error) {
	cond, err := p.parseBinary(0)
	if err != nil || p.tok != "?" {
		return cond, err
	}
	p.next()
	yes, err := p.parseTernary()
	if err != nil {
		return nil, err
	}
	if err := p.expect(":"); err != nil {
		return nil, err
	}
	no, err := p.parseTernary()
	if err != nil {
		return nil, err
	}
	return func(n int64) int64 {
		if cond(n) != 0 {
			return yes(n)
		}
		return no(n)
	}, nil
}

// binaryLevels lists operators from lowest to highest precedence.
var binaryLevels = [][]string{
	{"||"}, {"&&"}, {"==", "!="}, {"<", ">", "<=", ">="}, {"+", "-"}, {"*", "/", "%"},
}

func (p *exprParser) parseBinary(level int) (pluralExpr, error) {
	if level == len(binaryLevels) {
		return p.parseUnary()
	}
	left, err := p.parseBinary(level + 1)
	if err != nil {
		return nil, err
	}
	for contains(binaryLevels[level], p.tok) {
		op := p.tok
		p.next()
		right, err := p.parseBinary(level + 1)
		if err != nil {
			return nil, err
		}
		l, r := left, right
		left = func(n int64) int64 {
			a, b := l(n), r(n)
			switch op {
			case "||":
				return b2i(a != 0 || b != 0)
			case "&&":
				return b2i(a != 0 && b != 0)
			case "==":
				return b2i(a == b)
			case "!=":
				return b2i(a != b)
			case "<":
				return b2i(a < b)
			case ">":
				return b2i(a > b)
			case "<=":
				return b2i(a <= b)
			case ">=":
				return b2i(a >= b)
			case "+":
				return a + b
			case "-":
				return a - b
			case "*":
				return a * b
			case "/":
				if b == 0 {
					return 0
				}
				return a / b
			default: // "%"
				if b == 0 {
					return 0
				}
				return a % b
			}
		}
	}
	return left, nil
}

func (p *exprParser) parseUnary() (pluralExpr, error) {
	switch {
	case p.tok == "!":
		p.next()
		inner, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return func(n int64) int64 { return b2i(inner(n) == 0) }, nil
	case p.tok == "(":
		p.next()
		inner, err := p.parseTernary()
		if err != nil {
			return nil, err
		}
		return inner, p.expect(")")
	case p.tok == "n":
		p.next()
		return func(n int64) int64 { return n }, nil
	case p.tok != "" && p.tok[0] >= '0' && p.tok[0] <= '9':
		v, err := strconv.ParseInt(p.tok, 10, 64)
		if err != nil {
			return nil, err
		}
		p.next()
		return func(int64) int64 { return v }, nil
	default:
		return nil, fmt.Errorf("unexpected %q", p.tok)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
