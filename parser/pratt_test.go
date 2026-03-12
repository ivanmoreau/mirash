package parser

import (
	"testing"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

// Helper: build an ExprAtomSeq from a mix of expressions and name parts.
func seq(atoms ...ast.ExprAtom) *ast.ExprAtomSeq {
	return &ast.ExprAtomSeq{Atoms: atoms}
}

func atomE(e ast.Expr) *ast.AtomExpr {
	return &ast.AtomExpr{Expr: e}
}

func nameP(s string) *ast.NamePartAtom {
	return &ast.NamePartAtom{Part: s}
}

func varE(s string) *ast.Var {
	return &ast.Var{Name: s}
}

func litN(n float64) *ast.Lit {
	return &ast.Lit{Value: n}
}

func isApp(t *testing.T, e ast.Expr) *ast.App {
	t.Helper()
	a, ok := e.(*ast.App)
	if !ok {
		t.Fatalf("expected App, got %T", e)
	}
	return a
}

func isVar(t *testing.T, e ast.Expr, name string) {
	t.Helper()
	v, ok := e.(*ast.Var)
	if !ok {
		t.Fatalf("expected Var, got %T", e)
	}
	if v.Name != name {
		t.Fatalf("expected var %q, got %q", name, v.Name)
	}
}

func isLit(t *testing.T, e ast.Expr, val float64) {
	t.Helper()
	l, ok := e.(*ast.Lit)
	if !ok {
		t.Fatalf("expected Lit, got %T", e)
	}
	if l.Value != val {
		t.Fatalf("expected %g, got %v", val, l.Value)
	}
}

func TestPrattSimpleApp(t *testing.T) {
	// f x y => App(App(f, x), y)
	ft := NewFixityTable()
	s := seq(atomE(varE("f")), atomE(varE("x")), atomE(varE("y")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	a1 := isApp(t, result)
	a2 := isApp(t, a1.Func)
	isVar(t, a2.Func, "f")
	isVar(t, a2.Arg, "x")
	isVar(t, a1.Arg, "y")
}

func TestPrattBinaryInfix(t *testing.T) {
	// x + y => App(App(_+_, x), y)
	ft := NewFixityTable()
	ft.Register("_+_", 6, ast.InfixL)
	s := seq(atomE(varE("x")), nameP("+"), atomE(varE("y")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	a1 := isApp(t, result)
	a2 := isApp(t, a1.Func)
	isVar(t, a2.Func, "_+_")
	isVar(t, a2.Arg, "x")
	isVar(t, a1.Arg, "y")
}

func TestPrattPrecedence(t *testing.T) {
	// a + b * c => a + (b * c) => App(App(_+_, a), App(App(_*_, b), c))
	ft := NewFixityTable()
	ft.Register("_+_", 6, ast.InfixL)
	ft.Register("_*_", 7, ast.InfixL)
	s := seq(atomE(varE("a")), nameP("+"), atomE(varE("b")), nameP("*"), atomE(varE("c")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	// result = _+_ a (_*_ b c)
	plus := isApp(t, result)
	plusFn := isApp(t, plus.Func)
	isVar(t, plusFn.Func, "_+_")
	isVar(t, plusFn.Arg, "a")

	times := isApp(t, plus.Arg)
	timesFn := isApp(t, times.Func)
	isVar(t, timesFn.Func, "_*_")
	isVar(t, timesFn.Arg, "b")
	isVar(t, times.Arg, "c")
}

func TestPrattLeftAssoc(t *testing.T) {
	// a + b + c => (a + b) + c
	ft := NewFixityTable()
	ft.Register("_+_", 6, ast.InfixL)
	s := seq(atomE(varE("a")), nameP("+"), atomE(varE("b")), nameP("+"), atomE(varE("c")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	// result = _+_ (_+_ a b) c
	outer := isApp(t, result)
	outerFn := isApp(t, outer.Func)
	isVar(t, outerFn.Func, "_+_")
	isVar(t, outer.Arg, "c")

	inner := isApp(t, outerFn.Arg)
	innerFn := isApp(t, inner.Func)
	isVar(t, innerFn.Func, "_+_")
	isVar(t, innerFn.Arg, "a")
	isVar(t, inner.Arg, "b")
}

func TestPrattRightAssoc(t *testing.T) {
	// a :: b :: c => a :: (b :: c)
	ft := NewFixityTable()
	ft.Register("_::_", 5, ast.InfixR)
	s := seq(atomE(varE("a")), nameP("::"), atomE(varE("b")), nameP("::"), atomE(varE("c")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	// result = _::_ a (_::_ b c)
	outer := isApp(t, result)
	outerFn := isApp(t, outer.Func)
	isVar(t, outerFn.Func, "_::_")
	isVar(t, outerFn.Arg, "a")

	inner := isApp(t, outer.Arg)
	innerFn := isApp(t, inner.Func)
	isVar(t, innerFn.Func, "_::_")
	isVar(t, innerFn.Arg, "b")
	isVar(t, inner.Arg, "c")
}

func TestPrattMixfixIfThenElse(t *testing.T) {
	// if x then y else z => App(App(App(if_then_else_, x), y), z)
	ft := NewFixityTable()
	ft.Register("if_then_else_", 1, ast.Prefix)
	s := seq(nameP("if"), atomE(varE("x")), nameP("then"), atomE(varE("y")), nameP("else"), atomE(varE("z")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	a1 := isApp(t, result)
	a2 := isApp(t, a1.Func)
	a3 := isApp(t, a2.Func)
	isVar(t, a3.Func, "if_then_else_")
	isVar(t, a3.Arg, "x")
	isVar(t, a2.Arg, "y")
	isVar(t, a1.Arg, "z")
}

func TestPrattAppBindsTighter(t *testing.T) {
	// f x + g y => (f x) + (g y)
	ft := NewFixityTable()
	ft.Register("_+_", 6, ast.InfixL)
	s := seq(atomE(varE("f")), atomE(varE("x")), nameP("+"), atomE(varE("g")), atomE(varE("y")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	// result = _+_ (f x) (g y)
	plus := isApp(t, result)
	plusFn := isApp(t, plus.Func)
	isVar(t, plusFn.Func, "_+_")

	fx := isApp(t, plusFn.Arg)
	isVar(t, fx.Func, "f")
	isVar(t, fx.Arg, "x")

	gy := isApp(t, plus.Arg)
	isVar(t, gy.Func, "g")
	isVar(t, gy.Arg, "y")
}

func TestPrattPrefix(t *testing.T) {
	// ! x => App(_!_, x)  (prefix operator)
	ft := NewFixityTable()
	ft.Register("!_", 9, ast.Prefix)
	s := seq(nameP("!"), atomE(varE("x")))
	result, err := Resolve(s, ft)
	if err != nil {
		t.Fatal(err)
	}
	a := isApp(t, result)
	isVar(t, a.Func, "!_")
	isVar(t, a.Arg, "x")
}

func TestPrattEndToEnd(t *testing.T) {
	// Parse "infixl 6 _+_\nx = 1 + 2" and resolve
	prog := mustParse(t, "infixl 6 _+_ ; x = 1 + 2")
	resolved, err := ResolveProgram(prog, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Find the def
	var def *ast.Def
	for _, d := range resolved.Decls {
		if dd, ok := d.Node.(*ast.Def); ok {
			def = dd
			break
		}
	}
	if def == nil {
		t.Fatal("no def found")
	}

	// x = _+_ 1 2
	plus := isApp(t, def.Body)
	plusFn := isApp(t, plus.Func)
	isVar(t, plusFn.Func, "_+_")
	isLit(t, plusFn.Arg, 1)
	isLit(t, plus.Arg, 2)
}

func TestMixfixPatternParse(t *testing.T) {
	tests := []struct {
		input string
		holes int
		first string
	}{
		{"_+_", 2, "+"},
		{"if_then_else_", 3, "if"},
		{"_!", 1, "!"},
		{"!_", 1, "!"},
		{"_", 1, ""},
	}
	for _, tt := range tests {
		pat := ParseMixfixPattern(tt.input)
		if pat.Holes() != tt.holes {
			t.Errorf("%s: expected %d holes, got %d", tt.input, tt.holes, pat.Holes())
		}
		if pat.FirstPart() != tt.first {
			t.Errorf("%s: expected first part %q, got %q", tt.input, tt.first, pat.FirstPart())
		}
	}
}
