package htx

import (
	"bytes"
	"testing"
)

func TestDefault(t *testing.T) {
	if engine == nil {
		t.Fatal("engine should not be nil")
	}
	defer func() {
		wantErr := "default engine is not set, use htx.SetDefault"
		if r := recover(); r != wantErr {
			t.Fatalf("expected panic with %q, got %v", wantErr, r)
		}
	}()
	Default()
	t.Fatal("expected panic")
}

func TestSetDefault(t *testing.T) {
	e := New(Config{})
	SetDefault(e)
	got := Default()
	if got != e {
		t.Fatalf("expected default engine to be %v, got %v", e, got)
	}
	e2 := New(Config{})
	SetDefault(e2)
	got = Default()
	if got != e2 {
		t.Fatalf("expected default engine to be %v, got %v", e2, got)
	}
}

func TestRender(t *testing.T) {
	e := New(Config{})
	SetDefault(e)
	var buf bytes.Buffer
	err := Render(&buf, "name", map[string]any{"Name": "Test"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	want := "execute error: open name: no such file or directory"
	if err.Error() != want {
		t.Fatalf("expected error %q, got %q", want, err.Error())
	}
}
