package htx

import (
	"bytes"
	"html/template"
	"testing"
)

var testConfig = Config{
	Base:      "layout/base",
	Extension: ".html",
	Load:      []string{"partial/*.html"},
	Root:      "testdata",
}

func TestNew(t *testing.T) {
	e := New(testConfig)
	if e == nil {
		t.Fatal("expected engine, got nil")
	}
	wantBase := "testdata/layout/base.html"
	if e.config.Base != wantBase {
		t.Fatalf("expected base %q, got %q", wantBase, e.config.Base)
	}
	if e.config.Extension != ".html" {
		t.Fatalf("expected extension .html, got %q", e.config.Extension)
	}
	if len(e.config.Load) != 1 || e.config.Load[0] != "partial/*.html" {
		t.Fatalf("expected load [partial/*.html], got %v", e.config.Load)
	}
	if e.config.Root != "testdata" {
		t.Fatalf("expected root testdata, got %q", e.config.Root)
	}
	if e.config.Funcs == nil {
		t.Fatal("expected funcs map, got nil")
	}
	if _, ok := e.config.Funcs["include"]; !ok {
		t.Fatal("expected include func, not found")
	}
	if _, ok := e.config.Funcs["list"]; !ok {
		t.Fatal("expected list func, not found")
	}
	if _, ok := e.config.Funcs["map"]; !ok {
		t.Fatal("expected map func, not found")
	}
}

func TestEngine_AddExtension(t *testing.T) {
	e := New(Config{
		Extension: ".html",
	})
	v := e.addExtension("template")
	if v != "template.html" {
		t.Fatalf("expected template.html, got %q", v)
	}
	v = e.addExtension("template.html")
	if v != "template.html" {
		t.Fatalf("expected template.html, got %q", v)
	}
	v = e.addExtension("dir/template")
	if v != "dir/template.html" {
		t.Fatalf("expected dir/template.html, got %q", v)
	}
	v = e.addExtension("dir/template.html")
	if v != "dir/template.html" {
		t.Fatalf("expected dir/template.html, got %q", v)
	}
}

var wantOutput = "<!DOCTYPE html>\n<html lang=\"en\">\n\n<head>\n\t<title>Test</title>\n</head>\n\n<body>\n\t<header>header</header>\n\t\n<h1>Index Page: tester</h1>\n<div>name is: tester</div>\n<div>\n\tVAR: v1 -- tester\n</div>\n<div>\n\tVAR2:\n\t\n\tk: 0 -- v: one\n\t\n\tk: 1 -- v: two\n\t\n</div>\n\nThis is an example partial: tester\n\n\n\t<footer>copyright 2025</footer>\n</body>\n\n</html>"

func TestEngine_Execute(t *testing.T) {
	e := New(testConfig)
	e.Store("year", 2025)
	var w bytes.Buffer
	err := e.execute(&w, "index", map[string]any{
		"name": "tester",
	}, Options{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}
}

func TestEngine_Render(t *testing.T) {
	e := New(testConfig)
	e.Store("year", 2025)
	var w bytes.Buffer
	err := e.Render(&w, "index", map[string]any{
		"name": "tester",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}
	w.Reset()
	err = e.Render(&w, "unit/name", map[string]any{
		"name": "tester",
	}, Options{DisableBase: true})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := "<div>name is: tester</div>"
	if w.String() != want {
		t.Fatalf("expected output %q, got %q", want, w.String())
	}
}

func TestEngine_RenderString(t *testing.T) {
	e := New(testConfig)
	e.Store("year", 2025)
	var w bytes.Buffer
	tpl := `
{{ define "content" }}
<h1>Index Page: {{.name}}</h1>
{{ include "unit/name" . }}
{{ include "unit/var" (map "k1" "v1" "k2" .name) }}
{{ include "unit/var2" (map "items" (list "one" "two")) }}
{{ template "example" . }}
{{ end }}
	`
	err := e.RenderString(&w, tpl, map[string]any{
		"name": "tester",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}
}

func TestEngine_RenderOptions(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.Render(&w, "index2", map[string]any{
		"name": "tester",
	}, Options{
		DisableBase: true,
		Load:        []string{"index2/*"},
		Funcs: template.FuncMap{
			"testFn": func() string { return "testFnVal" },
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	wantOutput := "<header>header</header>\n<h1>Index2 Page: tester</h1>\ntest1 content: testFnVal\ntest2 content: <header>header</header>\ntest3 content\n"
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}
}

func TestEngine_MapFunc(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.RenderString(
		&w,
		`{{ $m := map "k1" "v1" "k2" "v2" }}k1: {{index $m "k1"}}, k2: {{index $m "k2"}}`,
		nil,
		Options{DisableBase: true},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != "k1: v1, k2: v2" {
		t.Fatalf("expected output %q, got %q", "k1: v1, k2: v2", w.String())
	}
	w.Reset()
	err = e.RenderString(
		&w,
		`{{ $m := map "k1" "v1" "k2" }}k1: {{index $m "k1"}}, k2: {{index $m "k2"}}`,
		nil,
		Options{DisableBase: true},
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	wantErr := "template: string:1:9: executing \"string\" at <map \"k1\" \"v1\" \"k2\">: error calling map: need even number of key/value pairs"
	if err.Error() != wantErr {
		t.Fatalf("expected error %q, got %q", wantErr, err.Error())
	}
}

func TestEngine_Caching(t *testing.T) {
	e := New(testConfig)
	e.Store("year", 2025)

	e.mu.Lock()
	if len(e.cache) != 0 {
		t.Fatalf("expected empty cache, got %d", len(e.cache))
	}
	if _, ok := e.cache["index"]; ok {
		t.Fatal("expected index not in cache")
	}
	e.mu.Unlock()

	var w bytes.Buffer
	err := e.execute(&w, "index", map[string]any{
		"name": "tester",
	}, Options{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}

	e.mu.RLock()
	if len(e.cache) != 6 {
		t.Fatalf("expected cache size 6, got %d", len(e.cache))
	}
	if _, ok := e.cache["index"]; !ok {
		t.Fatal("expected index in cache")
	}
	if _, ok := e.cache["layout/header"]; !ok {
		t.Fatal("expected layout/header in cache")
	}
	if _, ok := e.cache["layout/footer"]; !ok {
		t.Fatal("expected layout/footer in cache")
	}
	if _, ok := e.cache["unit/name"]; !ok {
		t.Fatal("expected unit/name in cache")
	}
	if _, ok := e.cache["unit/var"]; !ok {
		t.Fatal("expected unit/var in cache")
	}
	if _, ok := e.cache["unit/var2"]; !ok {
		t.Fatal("expected unit/var2 in cache")
	}
	e.mu.RUnlock()

	w.Reset()
	err = e.execute(&w, "index", map[string]any{
		"name": "tester",
	}, Options{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}

	e.mu.Lock()
	e.cache = map[string]*template.Template{}
	e.mu.Unlock()

	w.Reset()
	err = e.execute(&w, "index", map[string]any{
		"name": "tester",
	}, Options{DisableCache: true})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}

	e.mu.RLock()
	if len(e.cache) != 5 {
		t.Fatalf("expected cache size 5, got %d", len(e.cache))
	}
	if _, ok := e.cache["index"]; ok {
		t.Fatal("expected index not in cache")
	}
	if _, ok := e.cache["layout/header"]; !ok {
		t.Fatal("expected layout/header in cache")
	}
	if _, ok := e.cache["layout/footer"]; !ok {
		t.Fatal("expected layout/footer in cache")
	}
	if _, ok := e.cache["unit/name"]; !ok {
		t.Fatal("expected unit/name in cache")
	}
	if _, ok := e.cache["unit/var"]; !ok {
		t.Fatal("expected unit/var in cache")
	}
	if _, ok := e.cache["unit/var2"]; !ok {
		t.Fatal("expected unit/var2 in cache")
	}
	e.mu.RUnlock()

	w.Reset()
	tc := testConfig
	tc.DisableCache = true
	e = New(tc)
	e.Store("year", 2025)
	err = e.execute(&w, "index", map[string]any{
		"name": "tester",
	}, Options{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.String() != wantOutput {
		t.Fatalf("expected output %q, got %q", wantOutput, w.String())
	}
	e.mu.RLock()
	if len(e.cache) != 0 {
		t.Fatalf("expected empty cache, got %d", len(e.cache))
	}
	if _, ok := e.cache["index"]; ok {
		t.Fatal("expected index not in cache")
	}
	e.mu.RUnlock()
}

func TestEngine_EmptyValue(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.execute(&w, "", nil, Options{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	wantErr := "no template name or string provided"
	if err.Error() != wantErr {
		t.Fatalf("expected error %q, got %q", wantErr, err.Error())
	}
}

func TestEngine_InvalidTemplateString(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.execute(&w, "{{ .Name ", nil, Options{stringTemplate: true})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	wantErr := "parse error: template: base.html:1: unclosed action"
	if err.Error() != wantErr {
		t.Fatalf("expected error %q, got %q", wantErr, err.Error())
	}
}

func TestEngine_InvalidTemplate(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.execute(&w, "invalid/invalid", nil, Options{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	wantErr := "execute error: template: invalid.html:1: bad character U+007D '}'"
	if err.Error() != wantErr {
		t.Fatalf("expected error %q, got %q", wantErr, err.Error())
	}
}

func TestEngine_LoadInvalidTemplate(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.execute(&w, "index", nil, Options{
		Load: []string{"invalid/*"},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	wantErr := "execute error: template: invalid.html:1: bad character U+007D '}'"
	if err.Error() != wantErr {
		t.Fatalf("expected error %q, got %q", wantErr, err.Error())
	}
}

func TestEngine_LoadInvalid(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.execute(&w, "index", nil, Options{
		Load: []string{"[invalid"},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	wantErr := "execute error: syntax error in pattern"
	if err.Error() != wantErr {
		t.Fatalf("expected error %q, got %q", wantErr, err.Error())
	}
}

func TestEngine_GetMissingKey(t *testing.T) {
	e := New(testConfig)
	var w bytes.Buffer
	err := e.RenderString(&w, `{{get "nokey"}}`, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	wantErr := "template: base.html:11:4: executing \"base.html\" at <include \"layout/footer\" .>: error calling include: template: footer.html:1:20: executing \"footer.html\" at <get \"year\">: error calling get: key \"year\" not found"
	if err.Error() != wantErr {
		t.Fatalf("expected error %q, got %q", wantErr, err.Error())
	}
}
