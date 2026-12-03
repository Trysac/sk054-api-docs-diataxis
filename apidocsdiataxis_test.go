package apidocsdiataxis_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	apidocs "github.com/Trysac/sk054-api-docs-diataxis"
)

const (
	okSpec  = "testdata/ok/openapi.yaml"
	okDocs  = "testdata/ok/docs"
	badDocs = "testdata/bad/docs"
)

func cli(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	code := apidocs.Run(args, &o, &e)
	return code, o.String(), e.String()
}

func copyTree(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func put(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendTo(t *testing.T, dir, rel, extra string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, rel, string(b)+extra)
}

func audit(t *testing.T, dir string) *apidocs.Result {
	t.Helper()
	code, out, errOut := cli("audit", dir, "--spec", okSpec)
	var res apidocs.Result
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("bad json: %v (%s)", err, errOut)
	}
	want := 0
	if len(res.Findings) > 0 {
		want = 1
	}
	if code != want {
		t.Fatalf("exit code %d, want %d", code, want)
	}
	return &res
}

func messages(r *apidocs.Result, rule string) string {
	var parts []string
	for _, f := range r.Findings {
		if f.Rule == rule {
			parts = append(parts, f.Message)
		}
	}
	return strings.Join(parts, "|")
}

func TestCompleteDocsExitZero(t *testing.T) {
	res := audit(t, okDocs)
	if len(res.Findings) != 0 || len(res.Gaps) != 0 || len(res.BrokenExamples) != 0 {
		t.Fatalf("unexpected findings: %+v", res.Findings)
	}
	want := map[string]string{
		"explanation/authentication.md": "explanation",
		"how-to/list-users.md":          "how-to",
		"reference/users.md":            "reference",
		"tutorial/getting-started.md":   "tutorial",
	}
	if len(res.Pages) != len(want) {
		t.Fatalf("pages: %+v", res.Pages)
	}
	for _, p := range res.Pages {
		if want[p.Path] != p.Quadrant {
			t.Errorf("page %s classified %s", p.Path, p.Quadrant)
		}
	}
	code, out, _ := cli("audit", okDocs, "--spec="+okSpec, "--format=md")
	if code != 0 || !strings.Contains(out, "No findings.") || !strings.Contains(out, "| reference/users.md | reference |") {
		t.Fatalf("md output: %d %s", code, out)
	}
}

func TestRulesPositiveAndNegative(t *testing.T) {
	cases := []struct {
		name, rule, contains string
		apply                func(t *testing.T, dir string)
	}{
		{"mixed page", "SK054-R01", "how-to, reference", func(t *testing.T, d string) {
			appendTo(t, d, "reference/users.md", "\n## How to use\n")
		}},
		{"no tutorial", "SK054-R02", "tutorial", func(t *testing.T, d string) {
			if err := os.Remove(filepath.Join(d, "tutorial/getting-started.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{"endpoint without reference", "SK054-R03", "POST /users has no reference", func(t *testing.T, d string) {
			put(t, d, "reference/users.md", "# Users reference\n\n## GET /users/{id}\n")
		}},
		{"unknown path", "SK054-R04", "/nope", func(t *testing.T, d string) {
			put(t, d, "how-to/x.md", `# How to fail

~~~bash
curl https://api.example.com/v1/nope
~~~

Response: 200 OK
`)
		}},
		{"unknown method", "SK054-R04", "method DELETE", func(t *testing.T, d string) {
			put(t, d, "how-to/x.md", `# How to fail

~~~bash
curl -X DELETE https://api.example.com/v1/users
~~~

Response: 200 OK
`)
		}},
		{"unknown parameter", "SK054-R04", "bogus", func(t *testing.T, d string) {
			put(t, d, "how-to/x.md", `# How to fail

~~~bash
curl 'https://api.example.com/v1/users?bogus=1'
~~~

Response: 200 OK
`)
		}},
		{"head not declared", "SK054-R04", "method HEAD", func(t *testing.T, d string) {
			put(t, d, "how-to/x.md", "# How to fail\n\n~~~bash\ncurl -I https://api.example.com/v1/users\n~~~\n\nResponse: 200 OK\n")
		}},
		{"no response code", "SK054-R05", "no response code", func(t *testing.T, d string) {
			put(t, d, "how-to/x.md", "# How to fail\n\n~~~bash\ncurl https://api.example.com/v1/users\n~~~\n")
		}},
		{"no explanation", "SK054-R06", "explanation", func(t *testing.T, d string) {
			if err := os.Remove(filepath.Join(d, "explanation/authentication.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{"broken link", "SK054-R07", "nothere.md", func(t *testing.T, d string) {
			put(t, d, "how-to/link.md", "# How to link\n\n[x](nothere.md)\n")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if n := messages(audit(t, copyTree(t, okDocs)), c.rule); n != "" {
				t.Fatalf("negative case reports %s: %s", c.rule, n)
			}
			dir := copyTree(t, okDocs)
			c.apply(t, dir)
			msg := messages(audit(t, dir), c.rule)
			if msg == "" || !strings.Contains(msg, c.contains) {
				t.Fatalf("rule %s message %q does not contain %q", c.rule, msg, c.contains)
			}
		})
	}
}

func TestValidExampleVariantsAndLinks(t *testing.T) {
	dir := copyTree(t, okDocs)
	put(t, dir, "how-to/variants.md", `# How to use variants

~~~bash
curl https://api.example.com/v1/users/42
~~~

Returns 404 when missing.

~~~bash
curl -H "Accept: application/json" "$BASE/users?limit=2"
~~~

Response: 200 OK

~~~bash
curl -X POST https://api.example.com/v1/users \
  -d '{"name":"bo"}'
~~~

Returns 201.

~~~bash
curl --request GET --url https://api.example.com/v1/users/7
HTTP/1.1 200 OK
curl -XPOST https://api.example.com/v1/users --data x
HTTP/1.1 201 Created
~~~

See [ref](../reference/users.md#x), [site](https://example.com), [top](#top),
[abs](/reference/users.md), [dir](../reference/) and [ftp](ftp://example.com/x).
`)
	if res := audit(t, dir); len(res.Findings) != 0 {
		t.Fatalf("valid variants flagged: %+v", res.Findings)
	}
	put(t, dir, "how-to/escape.md", "# How to escape\n\n[out](../../outside.md)\n")
	if msg := messages(audit(t, dir), "SK054-R07"); !strings.Contains(msg, "outside.md") {
		t.Fatalf("escaping link not flagged: %q", msg)
	}
}

func TestFencedHeadingsAndUnclosedFenceIgnored(t *testing.T) {
	dir := copyTree(t, okDocs)
	put(t, dir, "notes.md", "# Notes\n\n~~~md\n## How to ignore\n[x](nowhere.md)\n~~~\n\n~~~bash\ncurl https://api.example.com/v1/users\n")
	res := audit(t, dir)
	if messages(res, "SK054-R07") != "" || messages(res, "SK054-R01") != "" {
		t.Fatalf("fenced content parsed: %+v", res.Findings)
	}
	if messages(res, "SK054-R05") == "" {
		t.Fatal("unclosed fence example not checked")
	}
}

func TestDeterministicOutput(t *testing.T) {
	for _, format := range []string{"json", "md"} {
		c1, o1, _ := cli("audit", badDocs, "--spec", okSpec, "--format", format)
		c2, o2, _ := cli("audit", badDocs, "--spec", okSpec, "--format", format)
		if c1 != 1 || c2 != 1 || o1 != o2 || o1 == "" {
			t.Fatalf("%s output differs or exit != 1: %d %d", format, c1, c2)
		}
	}
}

func TestBadFixtureFindsEveryRuleFamily(t *testing.T) {
	res := audit(t, badDocs)
	for _, rule := range []string{"SK054-R01", "SK054-R02", "SK054-R03", "SK054-R04", "SK054-R05", "SK054-R06", "SK054-R07"} {
		if messages(res, rule) == "" {
			t.Errorf("rule %s not reported", rule)
		}
	}
	if len(res.BrokenExamples) != 2 || len(res.Gaps) != 5 {
		t.Errorf("broken=%d gaps=%d", len(res.BrokenExamples), len(res.Gaps))
	}
	_, out, _ := cli("audit", badDocs, "--spec", okSpec, "--format", "md")
	if !strings.Contains(out, "- `SK054-R07` index.md:3 broken internal link missing.md") {
		t.Errorf("md output: %s", out)
	}
}

func TestUsageAndInputErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "big.md")
	dir := t.TempDir()
	put(t, dir, "big.md", strings.Repeat("x", apidocs.MaxDocBytes+1))
	_ = file
	cases := [][]string{
		{},
		{"bogus"},
		{"audit"},
		{"audit", okDocs},
		{"audit", okDocs, "--spec"},
		{"audit", okDocs, "--spec", okSpec, "--format", "xml"},
		{"audit", okDocs, "--spec", okSpec, "--nope", "x"},
		{"audit", okDocs, "-x"},
		{"audit", "a", "b", "--spec", okSpec},
		{"audit", "testdata/missing", "--spec", okSpec},
		{"audit", okSpec, "--spec", okSpec},
		{"audit", okDocs, "--spec", "testdata/missing.yaml"},
		{"audit", okDocs, "--spec", "testdata/invalid/openapi.yaml"},
		{"audit", dir, "--spec", okSpec},
		{"scaffold"},
		{"scaffold", okSpec},
		{"scaffold", "--x", "y"},
		{"rules", "--format", "xml"},
		{"rules", "extra"},
	}
	for _, args := range cases {
		code, out, errOut := cli(args...)
		if code != 2 || out != "" && args[0] != "scaffold" || !strings.HasPrefix(errOut, "error: ") {
			t.Errorf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
	if code, out, _ := cli("help"); code != 0 || !strings.Contains(out, "usage:") {
		t.Errorf("help: %d %q", code, out)
	}
}

func TestScaffoldNeverOverwrites(t *testing.T) {
	docs := filepath.Join(t.TempDir(), "docs")
	code, out, _ := cli("scaffold", docs)
	if code != 0 || strings.Count(out, "created ") != 4 {
		t.Fatalf("scaffold: %d %q", code, out)
	}
	mine := "# My own tutorial\n"
	put(t, docs, "tutorial/getting-started.md", mine)
	code, out, _ = cli("scaffold", docs)
	if code != 0 || strings.Count(out, "skipped ") != 4 {
		t.Fatalf("second scaffold: %d %q", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(docs, "tutorial/getting-started.md")); string(b) != mine {
		t.Fatalf("existing file overwritten: %q", b)
	}
	put(t, docs, "tutorial/getting-started.md", "# Getting started\n")
	res := audit(t, docs)
	for _, rule := range []string{"SK054-R01", "SK054-R02", "SK054-R06", "SK054-R07"} {
		if messages(res, rule) != "" {
			t.Errorf("scaffolded docs violate %s", rule)
		}
	}
}

func TestRulesCommand(t *testing.T) {
	code, out, _ := cli("rules")
	if code != 0 || !strings.Contains(out, "SK054-R07  broken internal link") {
		t.Fatalf("rules: %d %q", code, out)
	}
	code, out, _ = cli("rules", "--format", "json")
	var rules []apidocs.Rule
	if err := json.Unmarshal([]byte(out), &rules); err != nil || code != 0 || len(rules) != 7 || rules[0].ID != "SK054-R01" {
		t.Fatalf("rules json: %d %v %q", code, err, out)
	}
}

func TestLoadSpecSubset(t *testing.T) {
	doc := `openapi: "3.0.0"   # comment
info:
  description: |
    multi # not a comment
    line
  title: 'it''s'
servers:
  - url: /api
  - url: https://h.example.com/v2/
paths:
  /a:
    get:
      parameters:
        - name: q
          in: query
        - {name: "p", in: path}
        -
          name: z
          in: query
      responses: {"200": {description: "ok, fine"}, '404': {}}
  x-ignored: 1
  /b/{id}:
    parameters:
      - name: id
        in: path
    delete: {}
x-m:
  - - a
    - b
  - [c, d]
x-null: ~
x-empty:
`
	s, err := apidocs.LoadSpec([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Endpoints) != 2 || s.Endpoints[0].Method != "GET" || s.Endpoints[1].Path != "/b/{id}" || s.Endpoints[1].Method != "DELETE" {
		t.Fatalf("endpoints: %+v", s.Endpoints)
	}
	q := s.Endpoints[0].Query
	if !q["q"] || !q["z"] || q["p"] || len(s.BasePaths) != 2 || s.BasePaths[0] != "/api" || s.BasePaths[1] != "/v2" {
		t.Fatalf("query=%v base=%v", q, s.BasePaths)
	}
	j, err := apidocs.LoadSpec([]byte(`{"openapi":"3.0.0","paths":{"/a":{"get":{}}}}`))
	if err != nil || len(j.Endpoints) != 1 {
		t.Fatalf("json spec: %v %+v", err, j)
	}
	data, err := os.ReadFile(okSpec)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := apidocs.LoadSpec(data)
	if err != nil || len(ok.Endpoints) != 3 || !ok.Endpoints[0].Query["limit"] || ok.Endpoints[2].Query["limit"] {
		t.Fatalf("fixture spec: %v %+v", err, ok)
	}
}

func TestLoadSpecErrors(t *testing.T) {
	var deep strings.Builder
	for i := 0; i < 70; i++ {
		deep.WriteString(strings.Repeat("  ", i) + "k:\n")
	}
	deep.WriteString(strings.Repeat("  ", 70) + "v: 1\n")
	base := "openapi: 3.0.0\n"
	cases := []struct{ name, doc, code string }{
		{"empty", "", apidocs.CodeSpec},
		{"no version", "hello: world", apidocs.CodeSpec},
		{"no paths", base, apidocs.CodeSpec},
		{"list root", "- a\n- b", apidocs.CodeSpec},
		{"missing ref", base + "paths:\n  /a:\n    get:\n      parameters:\n        - $ref: '#/components/parameters/Nope'\n", apidocs.CodeSpec},
		{"anchor", base + "paths: &a\n  /x: {}\n", apidocs.CodeSpec},
		{"merge key", base + "<<: x\n", apidocs.CodeSpec},
		{"unterminated flow", base + "paths: [a, b\n", apidocs.CodeSpec},
		{"flow trailing text", base + "paths: {} x\n", apidocs.CodeSpec},
		{"flow without colon", base + "paths: {a, b}\n", apidocs.CodeSpec},
		{"tab indentation", base + "\tpaths: {}\n", apidocs.CodeSpec},
		{"unterminated quote", "openapi: \"abc\n", apidocs.CodeSpec},
		{"text after quote", "openapi: \"abc\" x\n", apidocs.CodeSpec},
		{"bad json", "{not json", apidocs.CodeSpec},
		{"nameless parameter", base + "paths:\n  /a:\n    get:\n      parameters: [{in: query}]\n", apidocs.CodeSpec},
		{"outdented", "  a: 1\nb: 2\n", apidocs.CodeSpec},
		{"over-indented", "a: 1\n b: 2\n", apidocs.CodeSpec},
		{"no colon", base + "foo\n", apidocs.CodeSpec},
		{"deep flow", base + "paths: " + strings.Repeat("[", 100) + strings.Repeat("]", 100) + "\n", apidocs.CodeLimit},
		{"deep block", deep.String(), apidocs.CodeLimit},
		{"too large", strings.Repeat("a", apidocs.MaxSpecBytes+1), apidocs.CodeLimit},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := apidocs.LoadSpec([]byte(c.doc))
			var e *apidocs.Error
			if !errors.As(err, &e) || e.Code != c.code || len(e.Message) > 200 || !strings.HasPrefix(err.Error(), c.code) {
				t.Fatalf("got %v, want code %s", err, c.code)
			}
		})
	}
}

func TestBinaryEndToEnd(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not found")
	}
	bin := filepath.Join(t.TempDir(), "apidocs")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, "./cmd/apidocs").CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	run := func(args ...string) (int, string) {
		out, err := exec.Command(bin, args...).Output()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode(), string(out)
		}
		if err != nil {
			t.Fatal(err)
		}
		return 0, string(out)
	}
	if code, out := run("audit", okDocs, "--spec", okSpec); code != 0 || !strings.Contains(out, `"findings": []`) {
		t.Fatalf("ok fixture: %d %s", code, out)
	}
	code, out := run("audit", badDocs, "--spec", okSpec)
	if code != 1 {
		t.Fatalf("bad fixture exit %d", code)
	}
	for _, rule := range []string{"SK054-R01", "SK054-R04", "SK054-R05", "SK054-R07"} {
		if !strings.Contains(out, rule) {
			t.Errorf("binary output lacks %s", rule)
		}
	}
	if code, _ := run("audit", okDocs, "--spec", "testdata/invalid/openapi.yaml"); code != 2 {
		t.Fatalf("invalid spec exit %d", code)
	}
}

func TestLiteScript(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not found")
	}
	script := "skill/api-docs-diataxis/scripts/list-gaps.sh"
	run := func(args ...string) (int, string) {
		out, err := exec.Command("sh", append([]string{script}, args...)...).Output()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode(), string(out)
		}
		if err != nil {
			t.Fatal(err)
		}
		return 0, string(out)
	}
	if code, out := run(okDocs); code != 0 || out != "" {
		t.Fatalf("complete docs: %d %q", code, out)
	}
	if code, out := run(badDocs); code != 1 || !strings.Contains(out, "index.md:3: SK054-R07") {
		t.Fatalf("bad docs: %d %q", code, out)
	}
	dir := copyTree(t, okDocs)
	for _, d := range []string{"tutorial", "explanation"} {
		if err := os.RemoveAll(filepath.Join(dir, d)); err != nil {
			t.Fatal(err)
		}
	}
	if code, out := run(dir); code != 1 || !strings.Contains(out, "SK054-R02") || !strings.Contains(out, "SK054-R06") {
		t.Fatalf("missing quadrants: %d %q", code, out)
	}
	if code, _ := run("testdata/missing"); code != 2 {
		t.Fatalf("missing dir exit %d", code)
	}
}
