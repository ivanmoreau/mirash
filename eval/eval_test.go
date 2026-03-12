package eval

import (
	"testing"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

// Helper to create a number literal.
func num(n float64) *ast.Lit {
	return &ast.Lit{Value: n}
}

// Helper to create a string literal.
func str(s string) *ast.Lit {
	return &ast.Lit{Value: s}
}

// Helper to create a variable reference.
func v(name string) *ast.Var {
	return &ast.Var{Name: name}
}

// Helper to create function application.
func app(fn, arg ast.Expr) *ast.App {
	return &ast.App{Func: fn, Arg: arg}
}

// Helper to create a lambda with a variable pattern parameter.
func lam(param string, body ast.Expr) *ast.Lam {
	return &ast.Lam{Param: &ast.PatVar{Name: param}, Body: body}
}

// Helper to create a let expression with a single binding.
func let1(name string, val, body ast.Expr) *ast.Let {
	return &ast.Let{
		Defs: []ast.Def{{Name: name, Body: val}},
		Body: body,
	}
}

// Helper to create a constructor with no args.
func con0(name string) *ast.Con {
	return &ast.Con{Name: name}
}

// Helper to create a case expression.
func caseExpr(scrut ast.Expr, alts ...ast.Alt) *ast.Case {
	return &ast.Case{Scrutinee: scrut, Alts: alts}
}

func mustEval(t *testing.T, env *Env, expr ast.Expr) Value {
	t.Helper()
	val, err := Eval(env, expr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return val
}

func expectNum(t *testing.T, val Value, expected float64) {
	t.Helper()
	nv, ok := val.(*NumVal)
	if !ok {
		t.Fatalf("expected NumVal, got %T (%s)", val, val.String())
	}
	if nv.N != expected {
		t.Fatalf("expected %g, got %g", expected, nv.N)
	}
}

func expectStr(t *testing.T, val Value, expected string) {
	t.Helper()
	sv, ok := val.(*StrVal)
	if !ok {
		t.Fatalf("expected StrVal, got %T (%s)", val, val.String())
	}
	if sv.S != expected {
		t.Fatalf("expected %q, got %q", expected, sv.S)
	}
}

func expectCon(t *testing.T, val Value, name string) {
	t.Helper()
	cv, ok := val.(*ConVal)
	if !ok {
		t.Fatalf("expected ConVal, got %T (%s)", val, val.String())
	}
	if cv.Name != name {
		t.Fatalf("expected constructor %s, got %s", name, cv.Name)
	}
}

func TestEvalLitNumber(t *testing.T) {
	val := mustEval(t, NewEnv(), num(42))
	expectNum(t, val, 42)
}

func TestEvalLitString(t *testing.T) {
	val := mustEval(t, NewEnv(), str("hello"))
	expectStr(t, val, "hello")
}

func TestEvalVar(t *testing.T) {
	env := NewEnv()
	env.Set("x", &Thunk{Expr: num(7), Env: env})
	val := mustEval(t, env, v("x"))
	expectNum(t, val, 7)
}

func TestEvalVarUnbound(t *testing.T) {
	// Unbound variables now produce FFIVal (shell command) instead of error
	val, err := Eval(NewEnv(), v("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := val.(*FFIVal); !ok {
		t.Fatalf("expected FFIVal, got %T", val)
	}
}

func TestEvalLambdaApp(t *testing.T) {
	// (\x -> x) 5 => 5
	expr := app(lam("x", v("x")), num(5))
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 5)
}

func TestEvalNestedApp(t *testing.T) {
	// (\x -> \y -> x) 1 2 => 1
	expr := app(app(lam("x", lam("y", v("x"))), num(1)), num(2))
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 1)
}

func TestEvalLet(t *testing.T) {
	// let x = 1 in x => 1
	expr := let1("x", num(1), v("x"))
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 1)
}

func TestEvalLetRecursive(t *testing.T) {
	// let { x = y ; y = 42 } in x => 42
	expr := &ast.Let{
		Defs: []ast.Def{
			{Name: "x", Body: v("y")},
			{Name: "y", Body: num(42)},
		},
		Body: v("x"),
	}
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 42)
}

func TestEvalLaziness(t *testing.T) {
	// let x = <error> in 42 => 42 (x is never forced)
	errorExpr := v("undefined_var")
	expr := let1("x", errorExpr, num(42))
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 42)
}

func TestEvalCaseWild(t *testing.T) {
	// case 1 of { _ -> 42 } => 42
	expr := caseExpr(num(1), ast.Alt{Pat: &ast.PatWild{}, Body: num(42)})
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 42)
}

func TestEvalCaseVar(t *testing.T) {
	// case 5 of { x -> x } => 5
	expr := caseExpr(num(5), ast.Alt{Pat: &ast.PatVar{Name: "x"}, Body: v("x")})
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 5)
}

func TestEvalCaseLit(t *testing.T) {
	// case 1 of { 1 -> "one" ; 2 -> "two" } => "one"
	expr := caseExpr(num(1),
		ast.Alt{Pat: &ast.PatLit{Value: 1.0}, Body: str("one")},
		ast.Alt{Pat: &ast.PatLit{Value: 2.0}, Body: str("two")},
	)
	val := mustEval(t, NewEnv(), expr)
	expectStr(t, val, "one")
}

func TestEvalCaseLitFallthrough(t *testing.T) {
	// case 2 of { 1 -> "one" ; 2 -> "two" } => "two"
	expr := caseExpr(num(2),
		ast.Alt{Pat: &ast.PatLit{Value: 1.0}, Body: str("one")},
		ast.Alt{Pat: &ast.PatLit{Value: 2.0}, Body: str("two")},
	)
	val := mustEval(t, NewEnv(), expr)
	expectStr(t, val, "two")
}

func TestEvalCaseExhaust(t *testing.T) {
	// case 3 of { 1 -> "one" } => error
	expr := caseExpr(num(3),
		ast.Alt{Pat: &ast.PatLit{Value: 1.0}, Body: str("one")},
	)
	_, err := Eval(NewEnv(), expr)
	if err == nil {
		t.Fatal("expected non-exhaustive pattern error")
	}
}

func TestEvalCaseConstructor(t *testing.T) {
	// case Just 42 of { Just x -> x ; Nothing -> 0 } => 42
	just42 := &ast.Con{Name: "Just", Args: []ast.Expr{num(42)}}
	expr := caseExpr(just42,
		ast.Alt{
			Pat:  &ast.PatCon{Name: "Just", Args: []ast.Pat{&ast.PatVar{Name: "x"}}},
			Body: v("x"),
		},
		ast.Alt{
			Pat:  &ast.PatCon{Name: "Nothing"},
			Body: num(0),
		},
	)
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 42)
}

func TestEvalCaseConstructorNoMatch(t *testing.T) {
	// case Nothing of { Just x -> x ; Nothing -> 0 } => 0
	nothing := &ast.Con{Name: "Nothing"}
	expr := caseExpr(nothing,
		ast.Alt{
			Pat:  &ast.PatCon{Name: "Just", Args: []ast.Pat{&ast.PatVar{Name: "x"}}},
			Body: v("x"),
		},
		ast.Alt{
			Pat:  &ast.PatCon{Name: "Nothing"},
			Body: num(0),
		},
	)
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 0)
}

func TestEvalCaseNested(t *testing.T) {
	// case Just (Just 1) of { Just (Just x) -> x } => 1
	inner := &ast.Con{Name: "Just", Args: []ast.Expr{num(1)}}
	outer := &ast.Con{Name: "Just", Args: []ast.Expr{inner}}
	expr := caseExpr(outer,
		ast.Alt{
			Pat: &ast.PatCon{Name: "Just", Args: []ast.Pat{
				&ast.PatCon{Name: "Just", Args: []ast.Pat{&ast.PatVar{Name: "x"}}},
			}},
			Body: v("x"),
		},
	)
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 1)
}

func TestEvalCaseAsPattern(t *testing.T) {
	// case Just 5 of { whole@(Just x) -> x } => 5
	just5 := &ast.Con{Name: "Just", Args: []ast.Expr{num(5)}}
	expr := caseExpr(just5,
		ast.Alt{
			Pat: &ast.PatAs{
				Name: "whole",
				Pat:  &ast.PatCon{Name: "Just", Args: []ast.Pat{&ast.PatVar{Name: "x"}}},
			},
			Body: v("x"),
		},
	)
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 5)
}

func TestEvalConstructorZeroArity(t *testing.T) {
	val := mustEval(t, NewEnv(), con0("True"))
	expectCon(t, val, "True")
}

func TestEvalListLit(t *testing.T) {
	// [1, 2, 3] => Cons 1 (Cons 2 (Cons 3 Nil))
	expr := &ast.ListLit{Elems: []ast.Expr{num(1), num(2), num(3)}}
	val := mustEval(t, NewEnv(), expr)
	cv, ok := val.(*ConVal)
	if !ok || cv.Name != "Cons" {
		t.Fatalf("expected Cons, got %s", val.String())
	}
	expectNum(t, cv.Args[0], 1)
}

func TestEvalRecordLit(t *testing.T) {
	expr := &ast.RecordLit{Fields: []ast.FieldAssign{
		{Name: "x", Val: num(1)},
		{Name: "y", Val: num(2)},
	}}
	val := mustEval(t, NewEnv(), expr)
	rv, ok := val.(*RecVal)
	if !ok {
		t.Fatalf("expected RecVal, got %T", val)
	}
	expectNum(t, rv.Fields["x"], 1)
	expectNum(t, rv.Fields["y"], 2)
}

func TestEvalBuiltin(t *testing.T) {
	// A builtin add function
	add := &BuiltinVal{
		Name:  "add",
		Arity: 2,
		Fn: func(args []Value) (Value, error) {
			a := args[0].(*NumVal).N
			b := args[1].(*NumVal).N
			return &NumVal{N: a + b}, nil
		},
	}
	env := NewEnv()
	env.Set("add", &Thunk{Result: add, Forced: true})

	// add 3 4 => 7
	expr := app(app(v("add"), num(3)), num(4))
	val := mustEval(t, env, expr)
	expectNum(t, val, 7)
}

func TestEvalBuiltinPartial(t *testing.T) {
	// Partial application: (add 3) should return a partial builtin
	add := &BuiltinVal{
		Name:  "add",
		Arity: 2,
		Fn: func(args []Value) (Value, error) {
			a := args[0].(*NumVal).N
			b := args[1].(*NumVal).N
			return &NumVal{N: a + b}, nil
		},
	}
	env := NewEnv()
	env.Set("add", &Thunk{Result: add, Forced: true})

	// let f = add 3 in f 4 => 7
	expr := let1("f", app(v("add"), num(3)), app(v("f"), num(4)))
	val := mustEval(t, env, expr)
	expectNum(t, val, 7)
}

func TestEvalLetWithParams(t *testing.T) {
	// let { f x = x } in f 5 => 5
	expr := &ast.Let{
		Defs: []ast.Def{
			{Name: "f", Params: []ast.Pat{&ast.PatVar{Name: "x"}}, Body: v("x")},
		},
		Body: app(v("f"), num(5)),
	}
	val := mustEval(t, NewEnv(), expr)
	expectNum(t, val, 5)
}
