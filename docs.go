package apidocsdiataxis

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var quadrants = []string{"tutorial", "how-to", "reference", "explanation"}

var hints = map[string]string{
	"tutorial": "tutorial", "tutorials": "tutorial", "getting-started": "tutorial", "quickstart": "tutorial",
	"how-to": "how-to", "how-tos": "how-to", "howto": "how-to", "guide": "how-to", "guides": "how-to",
	"reference": "reference", "api": "reference",
	"explanation": "explanation", "explanations": "explanation", "concepts": "explanation",
	"background": "explanation", "authentication": "explanation", "auth": "explanation", "rate-limits": "explanation",
}

var (
	headingRe    = regexp.MustCompile(`^#{1,6}\s+(.+?)\s*#*\s*$`)
	linkRe       = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	schemeRe     = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	stepRe       = regexp.MustCompile(`^step \d`)
	methodHeadRe = regexp.MustCompile(`^(get|put|post|delete|patch|head|options)\s+/`)
)

type example struct {
	line, last, fenceEnd int
	tokens               []string
}

type link struct {
	line   int
	target string
}

// Page is one Markdown page of the docs tree.
type Page struct {
	Path     string
	Quadrant string

	lines    []string
	counts   map[string]int
	mixed    []string
	refLike  bool
	examples []example
	links    []link
}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

func classifyHeading(h string) string {
	h = strings.ToLower(h)
	switch {
	case methodHeadRe.MatchString(h):
		return "reference"
	case strings.Contains(h, "how to") || strings.HasPrefix(h, "how-to"):
		return "how-to"
	case stepRe.MatchString(h) || containsAny(h, "getting started", "tutorial", "first steps", "quickstart", "quick start"):
		return "tutorial"
	case containsAny(h, "reference", "parameters", "response codes", "endpoints"):
		return "reference"
	case containsAny(h, "why ", "concepts", "background", "authentication", "limits", "design", "architecture"):
		return "explanation"
	}
	return ""
}

func pathHint(p string) string {
	p = strings.TrimSuffix(p, path.Ext(p))
	for _, seg := range strings.Split(strings.ToLower(p), "/") {
		if q, ok := hints[seg]; ok {
			return q
		}
	}
	return ""
}

func tokenize(s string) []string {
	var out []string
	var cur strings.Builder
	var quote byte
	has := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote = c
			has = true
		case c == ' ' || c == '\t':
			if has || cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteByte(c)
		}
	}
	if has || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func fenceMarker(t string) string {
	if strings.HasPrefix(t, "```") {
		return "```"
	}
	if strings.HasPrefix(t, "~~~") {
		return "~~~"
	}
	return ""
}

func scanPage(rel, content string) *Page {
	p := &Page{Path: rel, counts: map[string]int{}}
	p.lines = strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	inFence, firstEx, fence := false, 0, ""
	closeFence := func(end int) {
		for k := firstEx; k < len(p.examples); k++ {
			p.examples[k].fenceEnd = end
		}
		inFence = false
	}
	for i := 0; i < len(p.lines); i++ {
		t := strings.TrimSpace(p.lines[i])
		if m := fenceMarker(t); m != "" {
			if !inFence {
				inFence, fence, firstEx = true, m, len(p.examples)
			} else if strings.HasPrefix(t, fence) {
				closeFence(i + 1)
			}
			continue
		}
		if inFence {
			if t == "curl" || strings.HasPrefix(t, "curl ") {
				start, cmd := i, t
				for strings.HasSuffix(cmd, "\\") && i+1 < len(p.lines) {
					i++
					cmd = strings.TrimSuffix(cmd, "\\") + " " + strings.TrimSpace(p.lines[i])
				}
				cmd = strings.TrimSuffix(cmd, "\\")
				p.examples = append(p.examples, example{line: start + 1, last: i + 1, tokens: tokenize(cmd)})
			}
			continue
		}
		if m := headingRe.FindStringSubmatch(t); m != nil {
			if q := classifyHeading(m[1]); q != "" {
				p.counts[q]++
			}
		}
		for _, m := range linkRe.FindAllStringSubmatch(p.lines[i], -1) {
			p.links = append(p.links, link{line: i + 1, target: m[1]})
		}
	}
	if inFence {
		closeFence(len(p.lines))
	}
	return p
}

func (p *Page) classify() {
	hint := pathHint(p.Path)
	var present []string
	for _, q := range quadrants {
		if p.counts[q] > 0 {
			present = append(present, q)
		}
	}
	p.refLike = hint == "reference" || p.counts["reference"] > 0
	switch {
	case len(present) > 1:
		p.Quadrant, p.mixed = "mixed", present
	case hint != "":
		p.Quadrant = hint
	case len(present) == 1:
		p.Quadrant = present[0]
	default:
		p.Quadrant = "unclassified"
	}
}

func readLimited(file string, limit int64) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, newError(CodeIO, "cannot read %s", trunc(file))
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, newError(CodeIO, "cannot read %s", trunc(file))
	}
	if int64(len(data)) > limit {
		return nil, newError(CodeLimit, "%s is larger than %d bytes", trunc(file), limit)
	}
	return data, nil
}

func loadPages(dir string) ([]*Page, map[string]bool, error) {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return nil, nil, newError(CodeIO, "docs directory %s not found", trunc(dir))
	}
	entries := map[string]bool{".": true}
	var pages []*Page
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if len(entries) >= MaxDocEntries {
			return newError(CodeLimit, "more than %d entries in the docs tree", MaxDocEntries)
		}
		entries[rel] = true
		if d.IsDir() || !d.Type().IsRegular() || !strings.EqualFold(path.Ext(rel), ".md") {
			return nil
		}
		data, rerr := readLimited(p, MaxDocBytes)
		if rerr != nil {
			return rerr
		}
		pages = append(pages, scanPage(rel, string(data)))
		return nil
	})
	if err != nil {
		var e *Error
		if errors.As(err, &e) {
			return nil, nil, err
		}
		return nil, nil, newError(CodeIO, "cannot read docs directory: %s", trunc(err.Error()))
	}
	slices.SortFunc(pages, func(a, b *Page) int { return strings.Compare(a.Path, b.Path) })
	return pages, entries, nil
}
