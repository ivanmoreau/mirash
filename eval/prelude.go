package eval

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ivanmolinarebolledo/mirash/ast"
	"github.com/ivanmolinarebolledo/mirash/parser"
)

// Prelude returns the base environment with all built-in definitions.
func Prelude() *Env {
	env := NewEnv()
	register := func(name string, arity int, fn func([]Value) (Value, error)) {
		env.Set(name, &Thunk{
			Result: &BuiltinVal{Name: name, Arity: arity, Fn: fn},
			Forced: true,
		})
	}

	// Constructors
	env.Set("True", &Thunk{Result: &ConVal{Name: "True", Arity: 0}, Forced: true})
	env.Set("False", &Thunk{Result: &ConVal{Name: "False", Arity: 0}, Forced: true})
	env.Set("Nothing", &Thunk{Result: &ConVal{Name: "Nothing", Arity: 0}, Forced: true})
	env.Set("Just", &Thunk{
		Result: &BuiltinVal{Name: "Just", Arity: 1, Fn: func(args []Value) (Value, error) {
			return &ConVal{Name: "Just", Args: args, Arity: 1}, nil
		}},
		Forced: true,
	})
	env.Set("Cons", &Thunk{
		Result: &BuiltinVal{Name: "Cons", Arity: 2, Fn: func(args []Value) (Value, error) {
			return &ConVal{Name: "Cons", Args: args, Arity: 2}, nil
		}},
		Forced: true,
	})
	env.Set("Nil", &Thunk{Result: &ConVal{Name: "Nil", Arity: 0}, Forced: true})

	// if_then_else_
	register("if_then_else_", 3, func(args []Value) (Value, error) {
		cond := args[0]
		if cv, ok := cond.(*ConVal); ok && cv.Name == "True" {
			return args[1], nil
		}
		return args[2], nil
	})

	// Arithmetic
	register("_+_", 2, numBinOp(func(a, b float64) float64 { return a + b }))
	register("_-_", 2, numBinOp(func(a, b float64) float64 { return a - b }))
	register("_*_", 2, numBinOp(func(a, b float64) float64 { return a * b }))
	register("_/_", 2, func(args []Value) (Value, error) {
		a, b := asNum(args[0]), asNum(args[1])
		if b == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		return &NumVal{N: a / b}, nil
	})
	register("_%_", 2, func(args []Value) (Value, error) {
		a, b := asNum(args[0]), asNum(args[1])
		if b == 0 {
			return nil, fmt.Errorf("modulo by zero")
		}
		return &NumVal{N: math.Mod(a, b)}, nil
	})
	register("negate", 1, func(args []Value) (Value, error) {
		return &NumVal{N: -asNum(args[0])}, nil
	})

	// Comparison (polymorphic: strings compared as strings, otherwise as numbers)
	register("_==_", 2, eqOp(true))
	register("_/=_", 2, eqOp(false))
	register("_<_", 2, cmpOp(func(a, b float64) bool { return a < b }))
	register("_>_", 2, cmpOp(func(a, b float64) bool { return a > b }))
	register("_<=_", 2, cmpOp(func(a, b float64) bool { return a <= b }))
	register("_>=_", 2, cmpOp(func(a, b float64) bool { return a >= b }))

	// Boolean
	register("_&&_", 2, func(args []Value) (Value, error) {
		if isBoolTrue(args[0]) && isBoolTrue(args[1]) {
			return &ConVal{Name: "True", Arity: 0}, nil
		}
		return &ConVal{Name: "False", Arity: 0}, nil
	})
	register("_||_", 2, func(args []Value) (Value, error) {
		if isBoolTrue(args[0]) || isBoolTrue(args[1]) {
			return &ConVal{Name: "True", Arity: 0}, nil
		}
		return &ConVal{Name: "False", Arity: 0}, nil
	})
	register("not", 1, func(args []Value) (Value, error) {
		if isBoolTrue(args[0]) {
			return &ConVal{Name: "False", Arity: 0}, nil
		}
		return &ConVal{Name: "True", Arity: 0}, nil
	})

	// String
	register("show", 1, func(args []Value) (Value, error) {
		return &StrVal{S: args[0].String()}, nil
	})
	register("_++_", 2, func(args []Value) (Value, error) {
		a := asStr(args[0])
		b := asStr(args[1])
		return &StrVal{S: a + b}, nil
	})

	// String primitives for character-level processing
	register("strHead", 1, func(args []Value) (Value, error) {
		s := asStr(args[0])
		if len(s) == 0 {
			return &StrVal{S: ""}, nil
		}
		return &StrVal{S: string(s[0])}, nil
	})
	register("strTail", 1, func(args []Value) (Value, error) {
		s := asStr(args[0])
		if len(s) == 0 {
			return &StrVal{S: ""}, nil
		}
		return &StrVal{S: s[1:]}, nil
	})
	register("strNull", 1, func(args []Value) (Value, error) {
		s := asStr(args[0])
		return boolVal(len(s) == 0), nil
	})
	register("strLength", 1, func(args []Value) (Value, error) {
		s := asStr(args[0])
		return &NumVal{N: float64(len(s))}, nil
	})
	register("ord", 1, func(args []Value) (Value, error) {
		s := asStr(args[0])
		if len(s) == 0 {
			return &NumVal{N: 0}, nil
		}
		return &NumVal{N: float64(s[0])}, nil
	})
	register("chr", 1, func(args []Value) (Value, error) {
		n := asNum(args[0])
		return &StrVal{S: string(rune(int(n)))}, nil
	})
	register("strDrop", 2, func(args []Value) (Value, error) {
		n := int(asNum(args[0]))
		s := asStr(args[1])
		if n >= len(s) {
			return &StrVal{S: ""}, nil
		}
		return &StrVal{S: s[n:]}, nil
	})
	register("strTake", 2, func(args []Value) (Value, error) {
		n := int(asNum(args[0]))
		s := asStr(args[1])
		if n >= len(s) {
			return &StrVal{S: s}, nil
		}
		return &StrVal{S: s[:n]}, nil
	})
	register("strToNum", 1, func(args []Value) (Value, error) {
		s := asStr(args[0])
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("strToNum: cannot parse %q as number", s)
		}
		return &NumVal{N: n}, nil
	})
	register("strChars", 1, func(args []Value) (Value, error) {
		s := asStr(args[0])
		var result Value = &ConVal{Name: "Nil", Arity: 0}
		for i := len(s) - 1; i >= 0; i-- {
			result = &ConVal{Name: "Cons", Args: []Value{&StrVal{S: string(s[i])}, result}, Arity: 2}
		}
		return result, nil
	})

	// List operations
	register("head", 1, func(args []Value) (Value, error) {
		cv, ok := args[0].(*ConVal)
		if !ok || cv.Name != "Cons" {
			return nil, fmt.Errorf("head: empty list")
		}
		return cv.Args[0], nil
	})
	register("tail", 1, func(args []Value) (Value, error) {
		cv, ok := args[0].(*ConVal)
		if !ok || cv.Name != "Cons" {
			return nil, fmt.Errorf("tail: empty list")
		}
		return cv.Args[1], nil
	})
	register("length", 1, func(args []Value) (Value, error) {
		n := 0
		cur := args[0]
		for {
			cv, ok := cur.(*ConVal)
			if !ok || cv.Name != "Cons" {
				break
			}
			n++
			cur = cv.Args[1]
		}
		return &NumVal{N: float64(n)}, nil
	})
	register("null", 1, func(args []Value) (Value, error) {
		cv, ok := args[0].(*ConVal)
		if ok && cv.Name == "Nil" {
			return &ConVal{Name: "True", Arity: 0}, nil
		}
		return &ConVal{Name: "False", Arity: 0}, nil
	})

	// map, flatMap, filter on lists and streams
	register("map", 2, func(args []Value) (Value, error) {
		fn, collection := args[0], args[1]
		// Force FFI if needed
		collection, err := ForceFFI(collection)
		if err != nil {
			return nil, err
		}
		if sv, ok := collection.(*StreamVal); ok {
			collection = sv.ToList()
		}
		return mapList(fn, collection)
	})
	register("flatMap", 2, func(args []Value) (Value, error) {
		collection, fn := args[0], args[1]
		collection, err := ForceFFI(collection)
		if err != nil {
			return nil, err
		}
		if sv, ok := collection.(*StreamVal); ok {
			collection = sv.ToList()
		}
		return flatMapList(collection, fn)
	})
	register("filter", 2, func(args []Value) (Value, error) {
		fn, collection := args[0], args[1]
		collection, err := ForceFFI(collection)
		if err != nil {
			return nil, err
		}
		if sv, ok := collection.(*StreamVal); ok {
			collection = sv.ToList()
		}
		return filterList(fn, collection)
	})
	register("pure", 1, func(args []Value) (Value, error) {
		return &ConVal{Name: "Cons", Args: []Value{args[0], &ConVal{Name: "Nil", Arity: 0}}, Arity: 2}, nil
	})

	register("listAppend", 2, func(args []Value) (Value, error) {
		return appendLists(args[0], args[1])
	})
	register("listReverse", 1, func(args []Value) (Value, error) {
		return reverseList(args[0])
	})
	register("_::_", 2, func(args []Value) (Value, error) {
		return &ConVal{Name: "Cons", Args: []Value{args[0], args[1]}, Arity: 2}, nil
	})

	// Pipe operator: x |> f = f x
	register("_|>_", 2, func(args []Value) (Value, error) {
		left, err := ForceFFI(args[0])
		if err != nil {
			return nil, err
		}
		return applyValue(args[1], left)
	})

	// Range functions
	register("enumFromTo", 2, func(args []Value) (Value, error) {
		from := asNum(args[0])
		to := asNum(args[1])
		return buildRange(from, to), nil
	})
	register("enumFrom", 1, func(args []Value) (Value, error) {
		// Infinite range — build lazily (for now, cap at a reasonable limit)
		from := asNum(args[0])
		return buildRange(from, from+1000), nil
	})

	// Stream operations
	register("codeOfStream", 1, func(args []Value) (Value, error) {
		v, err := ForceFFI(args[0])
		if err != nil {
			return nil, err
		}
		if sv, ok := v.(*StreamVal); ok {
			return &NumVal{N: float64(sv.ExitCode)}, nil
		}
		return &NumVal{N: 0}, nil
	})

	// Error
	register("error", 1, func(args []Value) (Value, error) {
		return nil, fmt.Errorf("error: %s", args[0].String())
	})
	env.Set("_guardError", &Thunk{
		Result: &BuiltinVal{Name: "_guardError", Arity: 0, Fn: func(args []Value) (Value, error) {
			return nil, fmt.Errorf("non-exhaustive guards")
		}},
		Forced: true,
	})

	return env
}

// PreludeFixity returns the default fixity table for built-in operators.
func PreludeFixity() *parser.FixityTable {
	ft := parser.NewFixityTable()

	ft.Register("_||_", 2, ast.InfixR)
	ft.Register("_&&_", 3, ast.InfixR)
	ft.Register("_==_", 4, ast.InfixN)
	ft.Register("_/=_", 4, ast.InfixN)
	ft.Register("_<_", 4, ast.InfixN)
	ft.Register("_>_", 4, ast.InfixN)
	ft.Register("_<=_", 4, ast.InfixN)
	ft.Register("_>=_", 4, ast.InfixN)
	ft.Register("_++_", 5, ast.InfixR)
	ft.Register("_::_", 5, ast.InfixR)
	ft.Register("_+_", 6, ast.InfixL)
	ft.Register("_-_", 6, ast.InfixL)
	ft.Register("_*_", 7, ast.InfixL)
	ft.Register("_/_", 7, ast.InfixL)
	ft.Register("_%_", 7, ast.InfixL)
	ft.Register("_|>_", 0, ast.InfixL)
	ft.Register("if_then_else_", 1, ast.Prefix)

	return ft
}

// helpers

func asNum(v Value) float64 {
	switch val := v.(type) {
	case *NumVal:
		return val.N
	case *StrVal:
		n, err := strconv.ParseFloat(val.S, 64)
		if err != nil {
			return 0
		}
		return n
	default:
		return 0
	}
}

func asStr(v Value) string {
	// Force FFI values first
	if ffi, ok := v.(*FFIVal); ok {
		result, err := ffi.Execute()
		if err != nil {
			return ""
		}
		return asStr(result)
	}
	switch val := v.(type) {
	case *StrVal:
		return val.S
	case *NumVal:
		return formatNum(val.N)
	case *StreamVal:
		return val.String()
	default:
		return v.String()
	}
}

func formatNum(n float64) string {
	if n == math.Trunc(n) {
		return strconv.FormatFloat(n, 'f', 0, 64)
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

func isBoolTrue(v Value) bool {
	if cv, ok := v.(*ConVal); ok {
		return cv.Name == "True"
	}
	return false
}

func boolVal(b bool) Value {
	if b {
		return &ConVal{Name: "True", Arity: 0}
	}
	return &ConVal{Name: "False", Arity: 0}
}

func eqOp(wantEq bool) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		// If both are strings, compare as strings
		s1, ok1 := args[0].(*StrVal)
		s2, ok2 := args[1].(*StrVal)
		if ok1 && ok2 {
			result := s1.S == s2.S
			if !wantEq {
				result = !result
			}
			return boolVal(result), nil
		}
		// If both are constructors (e.g., True == True), compare names and args
		c1, cok1 := args[0].(*ConVal)
		c2, cok2 := args[1].(*ConVal)
		if cok1 && cok2 {
			result := c1.Name == c2.Name && len(c1.Args) == len(c2.Args)
			if !wantEq {
				result = !result
			}
			return boolVal(result), nil
		}
		// Fall back to numeric comparison
		result := asNum(args[0]) == asNum(args[1])
		if !wantEq {
			result = !result
		}
		return boolVal(result), nil
	}
}

func numBinOp(op func(float64, float64) float64) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		return &NumVal{N: op(asNum(args[0]), asNum(args[1]))}, nil
	}
}

func cmpOp(cmp func(float64, float64) bool) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		if cmp(asNum(args[0]), asNum(args[1])) {
			return &ConVal{Name: "True", Arity: 0}, nil
		}
		return &ConVal{Name: "False", Arity: 0}, nil
	}
}

func mapList(fn, list Value) (Value, error) {
	cv, ok := list.(*ConVal)
	if !ok || cv.Name == "Nil" {
		return &ConVal{Name: "Nil", Arity: 0}, nil
	}
	if cv.Name != "Cons" {
		return nil, fmt.Errorf("map: expected list, got %s", list.String())
	}
	mapped, err := applyValue(fn, cv.Args[0])
	if err != nil {
		return nil, err
	}
	rest, err := mapList(fn, cv.Args[1])
	if err != nil {
		return nil, err
	}
	return &ConVal{Name: "Cons", Args: []Value{mapped, rest}, Arity: 2}, nil
}

func flatMapList(list, fn Value) (Value, error) {
	cv, ok := list.(*ConVal)
	if !ok || cv.Name == "Nil" {
		return &ConVal{Name: "Nil", Arity: 0}, nil
	}
	if cv.Name != "Cons" {
		return nil, fmt.Errorf("flatMap: expected list, got %s", list.String())
	}
	mapped, err := applyValue(fn, cv.Args[0])
	if err != nil {
		return nil, err
	}
	rest, err := flatMapList(cv.Args[1], fn)
	if err != nil {
		return nil, err
	}
	return appendLists(mapped, rest)
}

func filterList(fn, list Value) (Value, error) {
	cv, ok := list.(*ConVal)
	if !ok || cv.Name == "Nil" {
		return &ConVal{Name: "Nil", Arity: 0}, nil
	}
	if cv.Name != "Cons" {
		return nil, fmt.Errorf("filter: expected list, got %s", list.String())
	}
	cond, err := applyValue(fn, cv.Args[0])
	if err != nil {
		return nil, err
	}
	rest, err := filterList(fn, cv.Args[1])
	if err != nil {
		return nil, err
	}
	if isBoolTrue(cond) {
		return &ConVal{Name: "Cons", Args: []Value{cv.Args[0], rest}, Arity: 2}, nil
	}
	return rest, nil
}

func applyValue(fn, arg Value) (Value, error) {
	switch f := fn.(type) {
	case *LamVal:
		argThunk := &Thunk{Result: arg, Forced: true}
		env, err := bindValPat(f.Env, f.Param, argThunk)
		if err != nil {
			return nil, err
		}
		return Eval(env, f.Body)
	case *BuiltinVal:
		return f.Apply(arg)
	case *FFIVal:
		return f.Apply(arg), nil
	default:
		return nil, fmt.Errorf("cannot apply %T as function", fn)
	}
}

func bindValPat(env *Env, pat ast.Pat, thunk *Thunk) (*Env, error) {
	switch p := pat.(type) {
	case *ast.PatVar:
		return env.Extend(p.Name, thunk), nil
	case *ast.PatWild:
		return env, nil
	default:
		return env.Extend("_", thunk), nil
	}
}

func appendLists(a, b Value) (Value, error) {
	cv, ok := a.(*ConVal)
	if !ok || cv.Name == "Nil" {
		return b, nil
	}
	if cv.Name != "Cons" {
		return nil, fmt.Errorf("appendLists: expected list, got %s", a.String())
	}
	rest, err := appendLists(cv.Args[1], b)
	if err != nil {
		return nil, err
	}
	return &ConVal{Name: "Cons", Args: []Value{cv.Args[0], rest}, Arity: 2}, nil
}

func reverseList(v Value) (Value, error) {
	var result Value = &ConVal{Name: "Nil", Arity: 0}
	cur := v
	for {
		cv, ok := cur.(*ConVal)
		if !ok || cv.Name != "Cons" {
			break
		}
		result = &ConVal{Name: "Cons", Args: []Value{cv.Args[0], result}, Arity: 2}
		cur = cv.Args[1]
	}
	return result, nil
}

func buildRange(from, to float64) Value {
	if from > to {
		return &ConVal{Name: "Nil", Arity: 0}
	}
	return &ConVal{
		Name:  "Cons",
		Args:  []Value{&NumVal{N: from}, buildRange(from+1, to)},
		Arity: 2,
	}
}

// ForceFFI executes any pending FFI call, returning the resulting value.
func ForceFFI(v Value) (Value, error) {
	if ffi, ok := v.(*FFIVal); ok {
		return ffi.Execute()
	}
	return v, nil
}

// FormatValue formats a value for display.
func FormatValue(v Value) string {
	// Execute pending FFI calls
	if ffi, ok := v.(*FFIVal); ok {
		result, err := ffi.Execute()
		if err != nil {
			return fmt.Sprintf("<ffi error: %v>", err)
		}
		return FormatValue(result)
	}
	switch val := v.(type) {
	case *NumVal:
		return formatNum(val.N)
	case *StrVal:
		return val.S
	case *StreamVal:
		return val.String()
	case *ConVal:
		if val.Name == "Cons" {
			return formatList(v)
		}
		return val.String()
	default:
		return v.String()
	}
}

func formatList(v Value) string {
	var elems []string
	cur := v
	for {
		cv, ok := cur.(*ConVal)
		if !ok || cv.Name != "Cons" {
			break
		}
		elems = append(elems, FormatValue(cv.Args[0]))
		cur = cv.Args[1]
	}
	return "[" + strings.Join(elems, ", ") + "]"
}
