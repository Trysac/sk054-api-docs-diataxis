package apidocsdiataxis

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// Endpoint is one operation of the OpenAPI document.
type Endpoint struct {
	Method string
	Path   string
	// Query holds the names of the declared query parameters.
	Query map[string]bool
}

// Spec is the part of an OpenAPI document the audit needs.
type Spec struct {
	// Endpoints are sorted by path, then by method.
	Endpoints []Endpoint
	// BasePaths are the path prefixes of the declared servers.
	BasePaths []string

	paths   []string
	pathSet map[string]bool
	ops     map[string]Endpoint
}

var httpMethods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// LoadSpec parses an OpenAPI document written as JSON or YAML (block and flow style).
// It returns an *Error with code spec_invalid or limit_exceeded when the document is
// unusable.
func LoadSpec(data []byte) (*Spec, error) {
	if len(data) > MaxSpecBytes {
		return nil, newError(CodeLimit, "spec larger than %d bytes", MaxSpecBytes)
	}
	var doc any
	if t := bytes.TrimSpace(data); len(t) > 0 && t[0] == '{' {
		if err := json.Unmarshal(t, &doc); err != nil {
			return nil, newError(CodeSpec, "invalid JSON: %s", trunc(err.Error()))
		}
	} else {
		var err error
		if doc, err = parseYAML(data); err != nil {
			return nil, err
		}
	}
	root := asMap(doc)
	if root == nil {
		return nil, newError(CodeSpec, "document root must be a mapping")
	}
	if root["openapi"] == nil && root["swagger"] == nil {
		return nil, newError(CodeSpec, "missing openapi or swagger version")
	}
	paths := asMap(root["paths"])
	if paths == nil {
		return nil, newError(CodeSpec, "missing paths mapping")
	}
	comps := asMap(asMap(root["components"])["parameters"])
	s := &Spec{pathSet: map[string]bool{}, ops: map[string]Endpoint{}}
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		if !strings.HasPrefix(p, "/") {
			continue
		}
		item := asMap(paths[p])
		shared, err := collectParams(item["parameters"], comps)
		if err != nil {
			return nil, err
		}
		s.pathSet[p] = true
		s.paths = append(s.paths, p)
		for _, m := range httpMethods {
			op := asMap(item[m])
			if op == nil {
				continue
			}
			own, err := collectParams(op["parameters"], comps)
			if err != nil {
				return nil, err
			}
			merged := maps.Clone(shared)
			maps.Copy(merged, own)
			q := map[string]bool{}
			for n, in := range merged {
				if in == "query" {
					q[n] = true
				}
			}
			e := Endpoint{Method: strings.ToUpper(m), Path: p, Query: q}
			s.Endpoints = append(s.Endpoints, e)
			s.ops[e.Method+" "+p] = e
		}
	}
	servers, _ := root["servers"].([]any)
	for _, sv := range servers {
		u, _ := asMap(sv)["url"].(string)
		if b := basePath(u); b != "" {
			s.BasePaths = append(s.BasePaths, b)
		}
	}
	return s, nil
}

func basePath(u string) string {
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
		j := strings.IndexByte(u, '/')
		if j < 0 {
			return ""
		}
		u = u[j:]
	}
	u = strings.TrimRight(u, "/")
	if !strings.HasPrefix(u, "/") {
		return ""
	}
	return u
}

func collectParams(list any, comps map[string]any) (map[string]string, error) {
	out := map[string]string{}
	items, _ := list.([]any)
	for _, it := range items {
		m := asMap(it)
		if ref, ok := m["$ref"].(string); ok {
			name := strings.TrimPrefix(ref, "#/components/parameters/")
			target := asMap(comps[name])
			if name == ref || target == nil {
				return nil, newError(CodeSpec, "unresolved parameter reference %s", trunc(ref))
			}
			m = target
		}
		name, _ := m["name"].(string)
		if name == "" {
			return nil, newError(CodeSpec, "parameter without a name")
		}
		in, _ := m["in"].(string)
		out[name] = in
	}
	return out, nil
}

func matchTemplate(tpl, c string) bool {
	a, b := strings.Split(tpl, "/"), strings.Split(c, "/")
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		if strings.HasPrefix(a[i], "{") && strings.HasSuffix(a[i], "}") && b[i] != "" {
			continue
		}
		return false
	}
	return true
}

// match finds the declared path (template form) that an example path refers to.
func (s *Spec) match(p string) (string, bool) {
	cands := []string{p}
	for _, b := range s.BasePaths {
		if p == b {
			cands = append(cands, "/")
		} else if strings.HasPrefix(p, b+"/") {
			cands = append(cands, p[len(b):])
		}
	}
	for _, c := range cands {
		if len(c) > 1 {
			c = strings.TrimRight(c, "/")
			if c == "" {
				c = "/"
			}
		}
		if s.pathSet[c] {
			return c, true
		}
		for _, tpl := range s.paths {
			if matchTemplate(tpl, c) {
				return tpl, true
			}
		}
	}
	return "", false
}
