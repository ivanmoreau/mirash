// Package native provides Go-implemented modules for Mirash.
package native

import "github.com/ivanmolinarebolledo/mirash/eval"

// Module is a Go-implemented module that registers directly into the environment.
type Module struct {
	Register func(env *eval.Env)
}

// Modules maps dotted module paths to their native implementations.
var Modules = map[string]*Module{
	"Core.Data.Json": {Register: RegisterJson},
	"Core.Data.Yaml": {Register: RegisterYaml},
}

// --- Shared helpers for building Mirash values ---

var ValNil = &eval.ConVal{Name: "Nil", Arity: 0}

// BuildList converts a Go slice of Values to a Cons/Nil list.
func BuildList(elems []eval.Value) eval.Value {
	var result eval.Value = ValNil
	for i := len(elems) - 1; i >= 0; i-- {
		result = &eval.ConVal{Name: "Cons", Args: []eval.Value{elems[i], result}, Arity: 2}
	}
	return result
}

// CollectList walks a Cons/Nil list and returns a Go slice.
func CollectList(v eval.Value) []eval.Value {
	var result []eval.Value
	current := v
	for {
		cv, ok := current.(*eval.ConVal)
		if !ok || cv.Name != "Cons" || len(cv.Args) != 2 {
			break
		}
		result = append(result, cv.Args[0])
		current = cv.Args[1]
	}
	return result
}

// Reg is a helper to register a builtin function into an environment.
func Reg(env *eval.Env, name string, arity int, fn func([]eval.Value) (eval.Value, error)) {
	env.Set(name, &eval.Thunk{
		Result: &eval.BuiltinVal{Name: name, Arity: arity, Fn: fn},
		Forced: true,
	})
}

// RegCon registers a positional data constructor.
func RegCon(env *eval.Env, name string, arity int) {
	if arity == 0 {
		env.Set(name, &eval.Thunk{
			Result: &eval.ConVal{Name: name, Arity: 0},
			Forced: true,
		})
		return
	}
	var build func(args []eval.Value) (eval.Value, error)
	build = func(args []eval.Value) (eval.Value, error) {
		return &eval.ConVal{Name: name, Args: args, Arity: arity}, nil
	}
	env.Set(name, &eval.Thunk{
		Result: &eval.BuiltinVal{Name: name, Arity: arity, Fn: build},
		Forced: true,
	})
}

// AsNum coerces a Mirash value to a Go float64.
func AsNum(v eval.Value) float64 {
	switch val := v.(type) {
	case *eval.NumVal:
		return val.N
	default:
		return 0
	}
}

// AsStr coerces a Mirash value to a Go string.
func AsStr(v eval.Value) string {
	switch val := v.(type) {
	case *eval.StrVal:
		return val.S
	case *eval.NumVal:
		return val.String()
	case *eval.FFIVal:
		result, err := val.Execute()
		if err != nil {
			return ""
		}
		return AsStr(result)
	case *eval.StreamVal:
		return val.String()
	default:
		return v.String()
	}
}
