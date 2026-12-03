package apidocsdiataxis

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const usageText = `usage:
  apidocs audit <docs-dir> --spec <file> [--format json|md]
  apidocs scaffold <docs-dir>
  apidocs rules [--format json|md]
`

type scaffoldFile struct{ path, body string }

var scaffoldFiles = []scaffoldFile{
	{"tutorial/getting-started.md", "# Getting started\n\nState the goal of this tutorial and what the reader will have at the end.\n\n## Step 1: Make your first request\n\nAdd a curl example and the response code it returns.\n"},
	{"how-to/common-tasks.md", "# How to complete a common task\n\nList the steps for one concrete task, with a checked example.\n"},
	{"reference/endpoints.md", "# Endpoint reference\n\nDocument every endpoint under a heading made of the method and the path.\n"},
	{"explanation/authentication-and-limits.md", "# Authentication and rate limits\n\nExplain how clients authenticate and which limits apply, and why.\n"},
}

// Run executes the apidocs command line and returns the process exit code:
// 0 without findings, 1 with findings, 2 on a usage or input error.
func Run(args []string, stdout, stderr io.Writer) int {
	code, err := dispatch(args, stdout)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		var e *Error
		if errors.As(err, &e) && e.Code == CodeUsage {
			_, _ = io.WriteString(stderr, usageText)
		}
		return 2
	}
	return code
}

func dispatch(args []string, out io.Writer) (int, error) {
	if len(args) == 0 {
		return 2, newError(CodeUsage, "missing command")
	}
	switch args[0] {
	case "help", "--help", "-h":
		_, _ = io.WriteString(out, usageText)
		return 0, nil
	case "audit":
		return cmdAudit(args[1:], out)
	case "scaffold":
		return cmdScaffold(args[1:], out)
	case "rules":
		return cmdRules(args[1:], out)
	}
	return 2, newError(CodeUsage, "unknown command %s", trunc(args[0]))
}

func parseArgs(args []string, flags map[string]*string) ([]string, error) {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") {
			return nil, newError(CodeUsage, "unknown flag %s", trunc(a))
		}
		if !strings.HasPrefix(a, "--") {
			pos = append(pos, a)
			continue
		}
		name, val, hasVal := strings.Cut(a[2:], "=")
		dst, ok := flags[name]
		if !ok {
			return nil, newError(CodeUsage, "unknown flag --%s", trunc(name))
		}
		if !hasVal {
			i++
			if i >= len(args) {
				return nil, newError(CodeUsage, "flag --%s needs a value", name)
			}
			val = args[i]
		}
		*dst = val
	}
	return pos, nil
}

func emitJSON(out io.Writer, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return newError(CodeIO, "cannot encode output")
	}
	_, _ = fmt.Fprintf(out, "%s\n", data)
	return nil
}

func cmdAudit(args []string, out io.Writer) (int, error) {
	format, specFile := "json", ""
	pos, err := parseArgs(args, map[string]*string{"format": &format, "spec": &specFile})
	if err != nil {
		return 2, err
	}
	if len(pos) != 1 {
		return 2, newError(CodeUsage, "audit needs exactly one docs directory")
	}
	if specFile == "" {
		return 2, newError(CodeUsage, "audit needs --spec <file>")
	}
	if format != "json" && format != "md" {
		return 2, newError(CodeUsage, "--format must be json or md")
	}
	data, err := readLimited(specFile, MaxSpecBytes)
	if err != nil {
		return 2, err
	}
	spec, err := LoadSpec(data)
	if err != nil {
		return 2, err
	}
	res, err := Audit(pos[0], spec)
	if err != nil {
		return 2, err
	}
	if format == "md" {
		_, _ = io.WriteString(out, RenderMarkdown(res))
	} else if err := emitJSON(out, res); err != nil {
		return 2, err
	}
	if len(res.Findings) > 0 {
		return 1, nil
	}
	return 0, nil
}

func cmdScaffold(args []string, out io.Writer) (int, error) {
	pos, err := parseArgs(args, map[string]*string{})
	if err != nil {
		return 2, err
	}
	if len(pos) != 1 {
		return 2, newError(CodeUsage, "scaffold needs exactly one docs directory")
	}
	for _, f := range scaffoldFiles {
		target := filepath.Join(pos[0], filepath.FromSlash(f.path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return 2, newError(CodeIO, "cannot create folder for %s", trunc(f.path))
		}
		fh, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			fmt.Fprintf(out, "skipped %s\n", f.path)
			continue
		}
		if err != nil {
			return 2, newError(CodeIO, "cannot create %s", trunc(f.path))
		}
		_, werr := fh.WriteString(f.body)
		if cerr := fh.Close(); werr != nil || cerr != nil {
			return 2, newError(CodeIO, "cannot write %s", trunc(f.path))
		}
		fmt.Fprintf(out, "created %s\n", f.path)
	}
	return 0, nil
}

func cmdRules(args []string, out io.Writer) (int, error) {
	format := "md"
	pos, err := parseArgs(args, map[string]*string{"format": &format})
	if err != nil {
		return 2, err
	}
	if len(pos) != 0 || (format != "json" && format != "md") {
		return 2, newError(CodeUsage, "rules takes only --format json|md")
	}
	if format == "json" {
		if err := emitJSON(out, Rules()); err != nil {
			return 2, err
		}
		return 0, nil
	}
	for _, r := range Rules() {
		fmt.Fprintf(out, "%s  %s\n", r.ID, r.Title)
	}
	return 0, nil
}
