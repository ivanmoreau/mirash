package eval

import (
	"testing"
)

func TestFFICall(t *testing.T) {
	result, err := FFICall("echo", []Value{&StrVal{S: "hello"}}, nil)
	if err != nil {
		t.Fatalf("FFICall failed: %v", err)
	}
	sv, ok := result.(*StreamVal)
	if !ok {
		t.Fatalf("expected StreamVal, got %T", result)
	}
	if len(sv.Lines) != 1 || sv.Lines[0] != "hello" {
		t.Fatalf("expected [\"hello\"], got %v", sv.Lines)
	}
	if sv.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", sv.ExitCode)
	}
}

func TestFFICallWithStdin(t *testing.T) {
	stdin := "hello\nworld"
	result, err := FFICall("cat", nil, &stdin)
	if err != nil {
		t.Fatalf("FFICall failed: %v", err)
	}
	sv := result.(*StreamVal)
	if len(sv.Lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %v", len(sv.Lines), sv.Lines)
	}
	if sv.Lines[0] != "hello" || sv.Lines[1] != "world" {
		t.Fatalf("expected [hello, world], got %v", sv.Lines)
	}
}

func TestFFIValAccumulation(t *testing.T) {
	ffi := &FFIVal{Name: "echo"}
	ffi2 := ffi.Apply(&StrVal{S: "test"})
	if ffi2.Name != "echo" || len(ffi2.Args) != 1 {
		t.Fatalf("expected echo with 1 arg, got %v", ffi2)
	}

	result, err := ffi2.Execute()
	if err != nil {
		t.Fatal(err)
	}
	sv := result.(*StreamVal)
	if sv.String() != "test" {
		t.Fatalf("expected 'test', got %q", sv.String())
	}
}

func TestStreamValToList(t *testing.T) {
	sv := &StreamVal{Lines: []string{"a", "b", "c"}}
	list := sv.ToList()

	// Should be Cons("a", Cons("b", Cons("c", Nil)))
	cv := list.(*ConVal)
	if cv.Name != "Cons" {
		t.Fatalf("expected Cons, got %s", cv.Name)
	}
	if cv.Args[0].(*StrVal).S != "a" {
		t.Fatalf("expected 'a', got %v", cv.Args[0])
	}
}
