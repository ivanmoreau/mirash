package parser

import (
	"testing"
)

func testLayout(t *testing.T, input, expected string) {
	t.Helper()
	result := string(InsertLayout([]byte(input)))
	if result != expected {
		t.Errorf("InsertLayout(%q)\n  got:  %q\n  want: %q", input, result, expected)
	}
}

func TestLayoutLet(t *testing.T) {
	input := "f = let\n  x = 1\n  y = 2\n in x"
	expected := "f = let{\n  x = 1\n;  y = 2\n} in x"
	testLayout(t, input, expected)
}

func TestLayoutCase(t *testing.T) {
	input := "f x = case x of\n  True -> 1\n  False -> 0"
	expected := "f x = case x of{\n  True -> 1\n;  False -> 0}"
	testLayout(t, input, expected)
}

func TestLayoutWhere(t *testing.T) {
	input := "f x = y where\n  y = x + 1"
	expected := "f x = y where{\n  y = x + 1}"
	testLayout(t, input, expected)
}

func TestLayoutDo(t *testing.T) {
	input := "f = do\n  x <- a\n  y <- b\n  pure x"
	expected := "f = do{\n  x <- a\n;  y <- b\n;  pure x}"
	testLayout(t, input, expected)
}

func TestLayoutExplicitBraces(t *testing.T) {
	input := "f = let { x = 1 } in x"
	expected := "f = let { x = 1 } in x"
	testLayout(t, input, expected)
}

func TestLayoutNoKeyword(t *testing.T) {
	input := "x = 42"
	expected := "x = 42"
	testLayout(t, input, expected)
}

func TestLayoutNested(t *testing.T) {
	input := "f = let\n  x = case y of\n    True -> 1\n    False -> 0\n in x"
	expected := "f = let{\n  x = case y of{\n    True -> 1\n;    False -> 0\n}} in x"
	testLayout(t, input, expected)
}

func TestLayoutMultilineString(t *testing.T) {
	input := "x = \"\"\"hello\n  world\"\"\""
	expected := "x = \"\"\"hello\n  world\"\"\""
	testLayout(t, input, expected)
}

func TestLayoutLineComment(t *testing.T) {
	input := "-- comment\nx = 1"
	expected := "-- comment\n;x = 1"
	testLayout(t, input, expected)
}

func TestLayoutTopLevel(t *testing.T) {
	input := "x = 1\ny = 2\nf a = a"
	expected := "x = 1\n;y = 2\n;f a = a"
	testLayout(t, input, expected)
}

func TestLayoutKeywordSameLine(t *testing.T) {
	// let with next token on same line
	input := "f = let x = 1\n        y = 2\n    in x"
	// `in` at col 5 < context col 9 → } is inserted by indentation close
	expected := "f = let {x = 1\n        y = 2\n}    in x"
	testLayout(t, input, expected)
}

// Integration: parse layout-based program through full pipeline
func TestLayoutIntegration(t *testing.T) {
	input := `fac n = case n of
  0 -> 1
  _ -> n * fac (n - 1)

main = fac 10`

	laid := InsertLayout([]byte(input))
	result, err := Parse("test", laid)
	if err != nil {
		t.Fatalf("parse after layout failed: %v\nlaid out: %q", err, string(laid))
	}
	if result == nil {
		t.Fatal("nil result")
	}
}

func TestLayoutIntegrationLet(t *testing.T) {
	input := `main = let
  x = 10
  y = 20
  in x`

	laid := InsertLayout([]byte(input))
	result, err := Parse("test", laid)
	if err != nil {
		t.Fatalf("parse after layout failed: %v\nlaid out: %q", err, string(laid))
	}
	if result == nil {
		t.Fatal("nil result")
	}
}

func TestLayoutIntegrationWhere(t *testing.T) {
	input := `f x = y where
  y = x

main = f 42`

	laid := InsertLayout([]byte(input))
	result, err := Parse("test", laid)
	if err != nil {
		t.Fatalf("parse after layout failed: %v\nlaid out: %q", err, string(laid))
	}
	if result == nil {
		t.Fatal("nil result")
	}
}
