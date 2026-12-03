package apidocsdiataxis

import (
	"cmp"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

// PageInfo is the classification of one page.
type PageInfo struct {
	Path     string `json:"path"`
	Quadrant string `json:"quadrant"`
}

// Finding is one rule violation.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
}

// Result is the full audit output. Every slice is sorted and non-nil.
type Result struct {
	Pages          []PageInfo `json:"pages"`
	BrokenExamples []Finding  `json:"broken_examples"`
	Gaps           []Finding  `json:"gaps"`
	Findings       []Finding  `json:"findings"`
}

// Rule describes one audit rule.
type Rule struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Rules lists every rule id of the audit.
func Rules() []Rule {
	return []Rule{
		{"SK054-R01", "page mixes quadrants"},
		{"SK054-R02", "no getting-started tutorial"},
		{"SK054-R03", "endpoint without reference"},
		{"SK054-R04", "example uses a path, method or parameter missing from the spec"},
		{"SK054-R05", "example without a response code"},
		{"SK054-R06", "no explanation page (authentication, limits)"},
		{"SK054-R07", "broken internal link"},
	}
}

var statusRe = regexp.MustCompile(`(?i)(HTTP/[0-9.]+\s+[1-5][0-9]{2}|"?status"?[ :=]+[1-5][0-9]{2}|(response|returns?|responds?)[^0-9\n]{0,30}\b[1-5][0-9]{2}\b)`)

const pathChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-/{~"

func containsPath(line, p string) bool {
	for off := 0; ; {
		i := strings.Index(line[off:], p)
		if i < 0 {
			return false
		}
		end := off + i + len(p)
		if end >= len(line) || !strings.ContainsRune(pathChars, rune(line[end])) {
			return true
		}
		off += i + 1
	}
}

func documented(pages []*Page, e Endpoint) bool {
	for _, p := range pages {
		if !p.refLike {
			continue
		}
		for _, line := range p.lines {
			if strings.Contains(line, e.Method) && containsPath(line, e.Path) {
				return true
			}
		}
	}
	return false
}

func brokenLink(entries map[string]bool, from, target string) bool {
	if schemeRe.MatchString(target) || strings.HasPrefix(target, "#") {
		return false
	}
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	if target == "" {
		return false
	}
	var p string
	if strings.HasPrefix(target, "/") {
		p = path.Clean(target[1:])
	} else {
		p = path.Clean(path.Join(path.Dir(from), target))
	}
	if p == ".." || strings.HasPrefix(p, "../") {
		return true
	}
	return !entries[p]
}

var (
	dataFlags = map[string]bool{"-d": true, "--data": true, "--data-raw": true, "--data-binary": true, "--data-urlencode": true, "--json": true, "-F": true, "--form": true}
	argFlags  = map[string]bool{"-H": true, "--header": true, "-u": true, "--user": true, "-o": true, "--output": true, "-A": true, "--user-agent": true, "-b": true, "--cookie": true, "-w": true, "-m": true, "--max-time": true, "-e": true, "--referer": true}
)

func parseCurl(tokens []string) (method, target string) {
	hasData := false
	for i := 1; i < len(tokens); i++ {
		tok, next := tokens[i], ""
		if i+1 < len(tokens) {
			next = tokens[i+1]
		}
		switch {
		case tok == "-X" || tok == "--request":
			method = strings.ToUpper(next)
			i++
		case strings.HasPrefix(tok, "-X"):
			method = strings.ToUpper(tok[2:])
		case tok == "--url":
			target = next
			i++
		case dataFlags[tok]:
			hasData = true
			i++
		case argFlags[tok]:
			i++
		case tok == "-I" || tok == "--head":
			if method == "" {
				method = "HEAD"
			}
		case strings.HasPrefix(tok, "--data"):
			hasData = true
		case strings.HasPrefix(tok, "-"):
		default:
			if target == "" {
				target = tok
			}
		}
	}
	if method == "" {
		method = "GET"
		if hasData {
			method = "POST"
		}
	}
	return method, target
}

func splitURL(raw string) (string, string) {
	u := raw
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	}
	if !strings.HasPrefix(u, "/") || strings.Contains(raw, "://") {
		if j := strings.IndexByte(u, '/'); j >= 0 {
			u = u[j:]
		} else {
			u = "/"
		}
	}
	if i := strings.IndexByte(u, '#'); i >= 0 {
		u = u[:i]
	}
	p, q, _ := strings.Cut(u, "?")
	return p, q
}

func checkExample(spec *Spec, ex example) []string {
	method, target := parseCurl(ex.tokens)
	if target == "" {
		return nil
	}
	p, query := splitURL(target)
	tpl, ok := spec.match(p)
	if !ok {
		return []string{"path " + trunc(p) + " is not defined in the spec"}
	}
	op, ok := spec.ops[method+" "+tpl]
	if !ok {
		return []string{"method " + trunc(method) + " is not defined for " + tpl}
	}
	var out []string
	for _, part := range strings.Split(query, "&") {
		name, _, _ := strings.Cut(part, "=")
		if dec, err := url.QueryUnescape(name); err == nil {
			name = dec
		}
		if name != "" && !op.Query[name] {
			out = append(out, "query parameter "+trunc(name)+" is not defined for "+method+" "+tpl)
		}
	}
	return out
}

func hasStatus(p *Page, i int) bool {
	ex := p.examples[i]
	end := min(len(p.lines), ex.fenceEnd+15)
	if i+1 < len(p.examples) && p.examples[i+1].line-1 < end {
		end = p.examples[i+1].line - 1
	}
	for l := ex.last; l < end; l++ {
		if statusRe.MatchString(p.lines[l]) {
			return true
		}
	}
	return false
}

// Audit scans the Markdown pages below docsDir and checks them against spec.
// The result is deterministic: pages and findings are sorted.
func Audit(docsDir string, spec *Spec) (*Result, error) {
	pages, entries, err := loadPages(docsDir)
	if err != nil {
		return nil, err
	}
	res := &Result{Pages: []PageInfo{}, BrokenExamples: []Finding{}, Gaps: []Finding{}, Findings: []Finding{}}
	have := map[string]bool{}
	add := func(rule, file string, line int, msg string) {
		res.Findings = append(res.Findings, Finding{Rule: rule, Severity: "error", File: file, Line: line, Message: msg})
	}
	for _, p := range pages {
		p.classify()
		have[p.Quadrant] = true
		res.Pages = append(res.Pages, PageInfo{Path: p.Path, Quadrant: p.Quadrant})
		if len(p.mixed) > 0 {
			add("SK054-R01", p.Path, 0, "page mixes quadrants: "+strings.Join(p.mixed, ", "))
		}
		for _, l := range p.links {
			if brokenLink(entries, p.Path, l.target) {
				add("SK054-R07", p.Path, l.line, "broken internal link "+trunc(l.target))
			}
		}
		for i, ex := range p.examples {
			for _, m := range checkExample(spec, ex) {
				add("SK054-R04", p.Path, ex.line, "example "+m)
			}
			if !hasStatus(p, i) {
				add("SK054-R05", p.Path, ex.line, "example shows no response code")
			}
		}
	}
	if !have["tutorial"] {
		add("SK054-R02", ".", 0, "no getting-started tutorial page")
	}
	if !have["explanation"] {
		add("SK054-R06", ".", 0, "no explanation page (authentication, limits)")
	}
	for _, e := range spec.Endpoints {
		if !documented(pages, e) {
			add("SK054-R03", ".", 0, "endpoint "+e.Method+" "+e.Path+" has no reference entry")
		}
	}
	slices.SortFunc(res.Findings, func(a, b Finding) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line),
			strings.Compare(a.Rule, b.Rule), strings.Compare(a.Message, b.Message))
	})
	for _, f := range res.Findings {
		switch f.Rule {
		case "SK054-R04", "SK054-R05":
			res.BrokenExamples = append(res.BrokenExamples, f)
		case "SK054-R02", "SK054-R03", "SK054-R06":
			res.Gaps = append(res.Gaps, f)
		}
	}
	return res, nil
}

// RenderMarkdown renders a Result as a Markdown report.
func RenderMarkdown(r *Result) string {
	var b strings.Builder
	b.WriteString("# API docs audit\n\n## Pages\n\n")
	if len(r.Pages) == 0 {
		b.WriteString("No pages found.\n")
	} else {
		b.WriteString("| Path | Quadrant |\n| --- | --- |\n")
		for _, p := range r.Pages {
			b.WriteString("| " + p.Path + " | " + p.Quadrant + " |\n")
		}
	}
	b.WriteString("\n## Findings\n\n")
	if len(r.Findings) == 0 {
		b.WriteString("No findings.\n")
	}
	for _, f := range r.Findings {
		loc := f.File
		if f.Line > 0 {
			loc += ":" + itoa(f.Line)
		}
		b.WriteString("- `" + f.Rule + "` " + loc + " " + f.Message + "\n")
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for ; n > 0; n /= 10 {
		digits = string(rune('0'+n%10)) + digits
	}
	return digits
}
