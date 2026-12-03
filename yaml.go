package apidocsdiataxis

import "strings"

// A small YAML subset reader: block maps and lists, flow collections, quoted and plain
// scalars, block scalars. Anchors, aliases, tags and merge keys are rejected loudly.

type yline struct {
	indent int
	text   string
	num    int
}

type yparser struct {
	lines []yline
	pos   int
}

func unsupported(num int) error {
	return newError(CodeSpec, "line %d: anchors, aliases, tags and merge keys are not supported", num)
}

func stripComment(s string) string {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		prev := byte(' ')
		if i > 0 {
			prev = s[i-1]
		}
		switch {
		case (c == '"' || c == '\'') && strings.IndexByte(" :[{,", prev) >= 0:
			quote = c
		case c == '#' && prev == ' ':
			return s[:i]
		}
	}
	return s
}

func parseYAML(data []byte) (any, error) {
	var lines []yline
	for i, raw := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		body := strings.TrimRight(stripComment(raw), " \t\r")
		trimmed := strings.TrimLeft(body, " ")
		if trimmed == "" || trimmed == "---" {
			continue
		}
		if trimmed[0] == '\t' {
			return nil, newError(CodeSpec, "line %d: tab indentation is not allowed", i+1)
		}
		lines = append(lines, yline{indent: len(body) - len(trimmed), text: trimmed, num: i + 1})
	}
	if len(lines) == 0 {
		return nil, newError(CodeSpec, "empty document")
	}
	p := &yparser{lines: lines}
	v, err := p.block(lines[0].indent, 0)
	if err != nil {
		return nil, err
	}
	if p.pos < len(lines) {
		return nil, newError(CodeSpec, "line %d: unexpected content or indentation", lines[p.pos].num)
	}
	return v, nil
}

func isItem(t string) bool { return t == "-" || strings.HasPrefix(t, "- ") }

func (p *yparser) block(indent, depth int) (any, error) {
	if depth > maxDepth {
		return nil, newError(CodeLimit, "nesting deeper than %d", maxDepth)
	}
	if isItem(p.lines[p.pos].text) {
		return p.list(indent, depth)
	}
	return p.mapping(indent, depth)
}

func (p *yparser) list(indent, depth int) (any, error) {
	out := []any{}
	for p.pos < len(p.lines) {
		l := p.lines[p.pos]
		if l.indent != indent || !isItem(l.text) {
			break
		}
		rest := strings.TrimLeft(strings.TrimPrefix(l.text, "-"), " ")
		if rest == "" {
			p.pos++
			if p.pos < len(p.lines) && p.lines[p.pos].indent > indent {
				v, err := p.block(p.lines[p.pos].indent, depth+1)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			} else {
				out = append(out, nil)
			}
			continue
		}
		if _, _, ok := splitKey(rest); ok || isItem(rest) {
			off := len(l.text) - len(rest)
			p.lines[p.pos] = yline{indent: indent + off, text: rest, num: l.num}
			v, err := p.block(indent+off, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			continue
		}
		p.pos++
		v, err := parseValue(rest, l.num)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func isBlockScalar(v string) bool {
	return (v[0] == '|' || v[0] == '>') && strings.Trim(v[1:], "+-0123456789") == ""
}

func (p *yparser) mapping(indent, depth int) (any, error) {
	out := map[string]any{}
	for p.pos < len(p.lines) {
		l := p.lines[p.pos]
		if l.indent != indent || isItem(l.text) {
			break
		}
		key, val, ok := splitKey(l.text)
		if !ok {
			return nil, newError(CodeSpec, "line %d: expected key: value", l.num)
		}
		if key == "<<" {
			return nil, unsupported(l.num)
		}
		p.pos++
		switch {
		case val == "":
			if p.pos < len(p.lines) && (p.lines[p.pos].indent > indent || (p.lines[p.pos].indent == indent && isItem(p.lines[p.pos].text))) {
				v, err := p.block(p.lines[p.pos].indent, depth+1)
				if err != nil {
					return nil, err
				}
				out[key] = v
			} else {
				out[key] = nil
			}
		case isBlockScalar(val):
			var parts []string
			for p.pos < len(p.lines) && p.lines[p.pos].indent > indent {
				parts = append(parts, p.lines[p.pos].text)
				p.pos++
			}
			out[key] = strings.Join(parts, " ")
		default:
			v, err := parseValue(val, l.num)
			if err != nil {
				return nil, err
			}
			out[key] = v
		}
	}
	return out, nil
}

func splitKey(t string) (string, string, bool) {
	if t == "" {
		return "", "", false
	}
	switch t[0] {
	case '[', '{', '&', '*', '!':
		return "", "", false
	case '"', '\'':
		end := strings.IndexByte(t[1:], t[0])
		if end < 0 {
			return "", "", false
		}
		rest := t[end+2:]
		if rest == ":" {
			return t[1 : end+1], "", true
		}
		if strings.HasPrefix(rest, ": ") {
			return t[1 : end+1], strings.TrimSpace(rest[2:]), true
		}
		return "", "", false
	}
	if i := strings.Index(t, ": "); i >= 0 {
		return strings.TrimSpace(t[:i]), strings.TrimSpace(t[i+2:]), true
	}
	if strings.HasSuffix(t, ":") {
		return t[:len(t)-1], "", true
	}
	return "", "", false
}

func parseValue(v string, num int) (any, error) {
	switch v[0] {
	case '[', '{':
		f := &flowParser{s: v}
		val, err := f.value(0)
		if err != nil {
			return nil, err
		}
		f.skip()
		if f.i != len(f.s) {
			return nil, flowErr()
		}
		return val, nil
	case '&', '*', '!':
		return nil, unsupported(num)
	case '"', '\'':
		s, rest, err := unquote(v)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(rest) != "" {
			return nil, newError(CodeSpec, "line %d: unexpected text after quoted string", num)
		}
		return s, nil
	}
	if v == "null" || v == "~" {
		return nil, nil
	}
	return v, nil
}

func unquote(s string) (string, string, error) {
	q := s[0]
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		c := s[i]
		switch {
		case q == '"' && c == '\\' && i+1 < len(s):
			i++
			b.WriteByte(s[i])
		case c == q:
			if q == '\'' && i+1 < len(s) && s[i+1] == '\'' {
				b.WriteByte('\'')
				i++
				continue
			}
			return b.String(), s[i+1:], nil
		default:
			b.WriteByte(c)
		}
	}
	return "", "", newError(CodeSpec, "unterminated quoted string")
}

type flowParser struct {
	s string
	i int
}

func flowErr() error { return newError(CodeSpec, "malformed flow collection") }

func (f *flowParser) skip() {
	for f.i < len(f.s) && f.s[f.i] == ' ' {
		f.i++
	}
}

func (f *flowParser) value(depth int) (any, error) {
	if depth > maxDepth {
		return nil, newError(CodeLimit, "nesting deeper than %d", maxDepth)
	}
	f.skip()
	if f.i >= len(f.s) {
		return nil, flowErr()
	}
	switch f.s[f.i] {
	case '[':
		return f.list(depth)
	case '{':
		return f.mapping(depth)
	}
	return f.scalar(false)
}

func (f *flowParser) list(depth int) (any, error) {
	f.i++
	out := []any{}
	for {
		f.skip()
		if f.i >= len(f.s) {
			return nil, flowErr()
		}
		if f.s[f.i] == ']' {
			f.i++
			return out, nil
		}
		v, err := f.value(depth + 1)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		f.skip()
		if f.i < len(f.s) && f.s[f.i] == ',' {
			f.i++
		} else if f.i >= len(f.s) || f.s[f.i] != ']' {
			return nil, flowErr()
		}
	}
}

func (f *flowParser) mapping(depth int) (any, error) {
	f.i++
	out := map[string]any{}
	for {
		f.skip()
		if f.i >= len(f.s) {
			return nil, flowErr()
		}
		if f.s[f.i] == '}' {
			f.i++
			return out, nil
		}
		k, err := f.scalar(true)
		if err != nil {
			return nil, err
		}
		f.skip()
		if f.i >= len(f.s) || f.s[f.i] != ':' {
			return nil, flowErr()
		}
		f.i++
		v, err := f.value(depth + 1)
		if err != nil {
			return nil, err
		}
		key, _ := k.(string)
		out[key] = v
		f.skip()
		if f.i < len(f.s) && f.s[f.i] == ',' {
			f.i++
		} else if f.i >= len(f.s) || f.s[f.i] != '}' {
			return nil, flowErr()
		}
	}
}

func (f *flowParser) scalar(key bool) (any, error) {
	if f.i < len(f.s) && (f.s[f.i] == '"' || f.s[f.i] == '\'') {
		s, rest, err := unquote(f.s[f.i:])
		if err != nil {
			return nil, err
		}
		f.i = len(f.s) - len(rest)
		return s, nil
	}
	start := f.i
	for f.i < len(f.s) {
		c := f.s[f.i]
		if c == ',' || c == ']' || c == '}' || (key && c == ':') {
			break
		}
		f.i++
	}
	text := strings.TrimSpace(f.s[start:f.i])
	if text == "" || text == "null" || text == "~" {
		return nil, nil
	}
	return text, nil
}
