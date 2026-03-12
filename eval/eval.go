package eval

import (
	"fmt"
	"sort"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

// EvalError is a runtime error with source position.
type EvalError struct {
	Pos ast.Position
	Msg string
}

func (e *EvalError) Error() string {
	if e.Pos.File != "" {
		return fmt.Sprintf("%s:%d:%d: %s", e.Pos.File, e.Pos.Line, e.Pos.Col, e.Msg)
	}
	return e.Msg
}

// Force evaluates a thunk to WHNF, memoizing the result.
func Force(thunk *Thunk) (Value, error) {
	if thunk.Forced {
		return thunk.Result, nil
	}
	val, err := Eval(thunk.Env, thunk.Expr)
	if err != nil {
		return nil, err
	}
	thunk.Result = val
	thunk.Forced = true
	return val, nil
}

// Eval evaluates an expression in the given environment to WHNF.
func Eval(env *Env, expr ast.Expr) (Value, error) {
	switch e := expr.(type) {
	case *ast.Lit:
		return evalLit(e)

	case *ast.Var:
		return evalVar(env, e)

	case *ast.App:
		return evalApp(env, e)

	case *ast.Lam:
		return &LamVal{Param: e.Param, Body: e.Body, Env: env}, nil

	case *ast.Let:
		return evalLet(env, e)

	case *ast.Case:
		return evalCase(env, e)

	case *ast.Con:
		return evalCon(env, e)

	case *ast.ListLit:
		return evalListLit(env, e)

	case *ast.RecordLit:
		return evalRecordLit(env, e)

	case *ast.StreamArg:
		return Eval(env, e.Arg)

	default:
		return nil, &EvalError{Pos: expr.Pos(), Msg: fmt.Sprintf("cannot evaluate %T", expr)}
	}
}

func evalLit(e *ast.Lit) (Value, error) {
	switch v := e.Value.(type) {
	case float64:
		return &NumVal{N: v}, nil
	case string:
		return &StrVal{S: v}, nil
	default:
		return nil, &EvalError{Pos: e.Position, Msg: fmt.Sprintf("unknown literal type %T", v)}
	}
}

func evalVar(env *Env, e *ast.Var) (Value, error) {
	thunk, ok := env.Lookup(e.Name)
	if !ok {
		// Unbound variable — treat as FFI shell command
		return &FFIVal{Name: e.Name}, nil
	}
	return Force(thunk)
}

func evalApp(env *Env, e *ast.App) (Value, error) {
	// Special case: if_then_else_ is lazy in its branches.
	// Pattern: App(App(App(Var("if_then_else_"), cond), then), else)
	if result, ok := tryIfThenElse(env, e); ok {
		return result, nil
	}

	fnVal, err := Eval(env, e.Func)
	if err != nil {
		return nil, err
	}

	switch fn := fnVal.(type) {
	case *LamVal:
		argThunk := &Thunk{Expr: e.Arg, Env: env}
		bodyEnv, err := bindPat(fn.Env, fn.Param, argThunk)
		if err != nil {
			return nil, err
		}
		return Eval(bodyEnv, fn.Body)

	case *BuiltinVal:
		argVal, err := Eval(env, e.Arg)
		if err != nil {
			return nil, err
		}
		return fn.Apply(argVal)

	case *ConVal:
		if len(fn.Args) >= fn.Arity {
			return nil, &EvalError{Pos: e.Position, Msg: fmt.Sprintf("constructor %s applied to too many arguments", fn.Name)}
		}
		argVal, err := Eval(env, e.Arg)
		if err != nil {
			return nil, err
		}
		newArgs := make([]Value, len(fn.Args)+1)
		copy(newArgs, fn.Args)
		newArgs[len(fn.Args)] = argVal
		return &ConVal{Name: fn.Name, Args: newArgs, Arity: fn.Arity}, nil

	case *FFIVal:
		// Check if arg is a StreamArg (@expr)
		if sa, ok := e.Arg.(*ast.StreamArg); ok {
			stdinVal, err := Eval(env, sa.Arg)
			if err != nil {
				return nil, err
			}
			// Force FFI if the stdin value is itself an FFI call
			stdinVal, err = ForceFFI(stdinVal)
			if err != nil {
				return nil, err
			}
			return fn.ApplyStdin(stdinVal).Execute()
		}
		// Regular arg — eagerly evaluate and accumulate
		argVal, err := Eval(env, e.Arg)
		if err != nil {
			return nil, err
		}
		return fn.Apply(argVal), nil

	default:
		return nil, &EvalError{Pos: e.Position, Msg: fmt.Sprintf("cannot apply non-function: %s", fnVal.String())}
	}
}

// bindPat binds a pattern to a thunk, returning the extended environment.
func bindPat(env *Env, pat ast.Pat, thunk *Thunk) (*Env, error) {
	switch p := pat.(type) {
	case *ast.PatVar:
		return env.Extend(p.Name, thunk), nil
	case *ast.PatWild:
		return env, nil
	default:
		// For now, only var and wildcard patterns in lambdas.
		// Full pattern matching is in evalCase.
		return env.Extend("_", thunk), nil
	}
}

func evalLet(env *Env, e *ast.Let) (Value, error) {
	// Create a shared child environment for mutual recursion.
	letEnv := &Env{bindings: make(map[string]*Thunk), parent: env}

	for i := range e.Defs {
		d := &e.Defs[i]
		var expr ast.Expr
		if len(d.Params) == 0 {
			expr = d.Body
		} else {
			// Multi-param def: wrap in lambdas
			expr = wrapLambdas(d.Params, d.Body)
		}
		letEnv.Set(d.Name, &Thunk{Expr: expr, Env: letEnv})
	}

	return Eval(letEnv, e.Body)
}

// wrapLambdas creates nested Lam nodes for multi-param definitions.
func wrapLambdas(params []ast.Pat, body ast.Expr) ast.Expr {
	result := body
	for i := len(params) - 1; i >= 0; i-- {
		result = &ast.Lam{Param: params[i], Body: result}
	}
	return result
}

func evalCase(env *Env, e *ast.Case) (Value, error) {
	scrutVal, err := Eval(env, e.Scrutinee)
	if err != nil {
		return nil, err
	}

	for _, alt := range e.Alts {
		bindings, ok := matchPattern(alt.Pat, scrutVal)
		if !ok {
			continue
		}
		altEnv := env.ExtendMany(bindings)

		if len(alt.Guards) == 0 {
			return Eval(altEnv, alt.Body)
		}

		// Guarded alternative
		for _, g := range alt.Guards {
			guardVal, err := Eval(altEnv, g.Cond)
			if err != nil {
				return nil, err
			}
			if isTruthy(guardVal) {
				return Eval(altEnv, g.Body)
			}
		}
		// Guards exhausted for this alt, try next
	}

	return nil, &EvalError{Pos: e.Position, Msg: "non-exhaustive patterns in case"}
}

// matchPattern tries to match a value against a pattern, returning bindings.
func matchPattern(pat ast.Pat, val Value) (map[string]*Thunk, bool) {
	bindings := make(map[string]*Thunk)
	if match(pat, val, bindings) {
		return bindings, true
	}
	return nil, false
}

func match(pat ast.Pat, val Value, bindings map[string]*Thunk) bool {
	switch p := pat.(type) {
	case *ast.PatWild:
		return true

	case *ast.PatVar:
		bindings[p.Name] = &Thunk{Result: val, Forced: true}
		return true

	case *ast.PatAs:
		bindings[p.Name] = &Thunk{Result: val, Forced: true}
		return match(p.Pat, val, bindings)

	case *ast.PatLit:
		switch pv := p.Value.(type) {
		case float64:
			if nv, ok := val.(*NumVal); ok {
				return nv.N == pv
			}
		case string:
			if sv, ok := val.(*StrVal); ok {
				return sv.S == pv
			}
		}
		return false

	case *ast.PatCon:
		// Match positional constructor
		if cv, ok := val.(*ConVal); ok {
			if cv.Name != p.Name || len(cv.Args) != len(p.Args) {
				return false
			}
			for i, subPat := range p.Args {
				if !match(subPat, cv.Args[i], bindings) {
					return false
				}
			}
			return true
		}
		// Match record constructor (positional pattern on record fields)
		if rv, ok := val.(*RecVal); ok {
			if rv.ConName != p.Name {
				return false
			}
			// For positional matching on records, we need the field order.
			// This is a fallback: match by field count if pattern args match field count.
			if len(p.Args) != len(rv.Fields) {
				return false
			}
			// We need deterministic field order — use sorted keys
			keys := sortedKeys(rv.Fields)
			for i, subPat := range p.Args {
				if !match(subPat, rv.Fields[keys[i]], bindings) {
					return false
				}
			}
			return true
		}
		return false

	case *ast.PatList:
		// Match against a Cons/Nil list encoding
		current := val
		for _, elemPat := range p.Elems {
			cv, ok := current.(*ConVal)
			if !ok || cv.Name != "Cons" || len(cv.Args) != 2 {
				return false
			}
			if !match(elemPat, cv.Args[0], bindings) {
				return false
			}
			current = cv.Args[1]
		}
		// Remaining must be Nil
		cv, ok := current.(*ConVal)
		return ok && cv.Name == "Nil" && len(cv.Args) == 0

	default:
		return false
	}
}

// tryIfThenElse checks if the expression is if_then_else_ applied to 3 args,
// and evaluates it lazily (only the chosen branch).
func tryIfThenElse(env *Env, e *ast.App) (Value, bool) {
	// Match App(App(App(if_then_else_, cond), thenBr), elseBr)
	elseBr := e.Arg
	app2, ok := e.Func.(*ast.App)
	if !ok {
		return nil, false
	}
	thenBr := app2.Arg
	app3, ok := app2.Func.(*ast.App)
	if !ok {
		return nil, false
	}
	condExpr := app3.Arg

	// Check if the function is if_then_else_ (either Var or already evaluated)
	isITE := false
	if v, ok := app3.Func.(*ast.Var); ok && v.Name == "if_then_else_" {
		isITE = true
	}
	if !isITE {
		return nil, false
	}

	// Evaluate condition
	condVal, err := Eval(env, condExpr)
	if err != nil {
		return nil, false
	}

	if isTruthy(condVal) {
		val, err := Eval(env, thenBr)
		if err != nil {
			return nil, false
		}
		return val, true
	}
	val, err := Eval(env, elseBr)
	if err != nil {
		return nil, false
	}
	return val, true
}

func isTruthy(val Value) bool {
	if cv, ok := val.(*ConVal); ok {
		return cv.Name == "True"
	}
	return false
}

func evalCon(env *Env, e *ast.Con) (Value, error) {
	// If no inline args, look up in environment first (prelude constructors have correct arity)
	if len(e.Args) == 0 {
		if thunk, ok := env.Lookup(e.Name); ok {
			return Force(thunk)
		}
		// Not in env — zero-arity constructor
		return &ConVal{Name: e.Name, Arity: 0}, nil
	}
	// Inline args: evaluate them
	args := make([]Value, len(e.Args))
	for i, arg := range e.Args {
		v, err := Eval(env, arg)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	return &ConVal{Name: e.Name, Args: args, Arity: len(args)}, nil
}

func evalListLit(env *Env, e *ast.ListLit) (Value, error) {
	// Build a Cons/Nil list from the elements
	var result Value = &ConVal{Name: "Nil", Arity: 0}
	for i := len(e.Elems) - 1; i >= 0; i-- {
		elemVal, err := Eval(env, e.Elems[i])
		if err != nil {
			return nil, err
		}
		result = &ConVal{Name: "Cons", Args: []Value{elemVal, result}, Arity: 2}
	}
	return result, nil
}

func sortedKeys(m map[string]Value) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func evalRecordLit(env *Env, e *ast.RecordLit) (Value, error) {
	fields := make(map[string]Value, len(e.Fields))
	for _, f := range e.Fields {
		v, err := Eval(env, f.Val)
		if err != nil {
			return nil, err
		}
		fields[f.Name] = v
	}
	return &RecVal{Fields: fields}, nil
}
