package eval

import (
	"fmt"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

// ClassTable holds class declarations (name → arity).
type ClassTable struct {
	classes map[string]int // class name → method arity
}

// NewClassTable creates an empty class table.
func NewClassTable() *ClassTable {
	return &ClassTable{classes: make(map[string]int)}
}

// Register registers a class with its arity.
func (ct *ClassTable) Register(name string, arity int) {
	ct.classes[name] = arity
}

// Lookup returns the arity for a class, or -1 if not found.
func (ct *ClassTable) Lookup(name string) (int, bool) {
	a, ok := ct.classes[name]
	return a, ok
}

// InstanceTable maps (class name, dispatch tag) → implementation function.
type InstanceTable struct {
	instances map[instanceKey]*Thunk
}

type instanceKey struct {
	className   string
	dispatchTag string
}

// NewInstanceTable creates an empty instance table.
func NewInstanceTable() *InstanceTable {
	return &InstanceTable{instances: make(map[instanceKey]*Thunk)}
}

// Register registers an instance implementation.
func (it *InstanceTable) Register(className, tag string, impl *Thunk) {
	it.instances[instanceKey{className, tag}] = impl
}

// Lookup finds an instance implementation for a class and dispatch tag.
func (it *InstanceTable) Lookup(className, tag string) (*Thunk, bool) {
	t, ok := it.instances[instanceKey{className, tag}]
	return t, ok
}

// dispatchTagOf returns the dispatch tag string for a runtime value.
func dispatchTagOf(v Value) string {
	switch v := v.(type) {
	case *NumVal:
		return "Number"
	case *StrVal:
		return "String"
	case *RecVal:
		return "Record"
	case *ConVal:
		if v.Name == "Cons" || v.Name == "Nil" {
			return "List"
		}
		return v.Name
	case *LamVal, *BuiltinVal:
		return "Lambda"
	default:
		return "Unknown"
	}
}

// MakeDispatchBuiltin creates a builtin that dispatches on the first argument's tag.
func MakeDispatchBuiltin(className string, arity int, instances *InstanceTable) *BuiltinVal {
	return &BuiltinVal{
		Name:  className,
		Arity: arity,
		Fn: func(args []Value) (Value, error) {
			if len(args) == 0 {
				return nil, fmt.Errorf("class %s: no arguments for dispatch", className)
			}
			// Dispatch on the first argument's tag
			tag := dispatchTagOf(args[0])
			impl, ok := instances.Lookup(className, tag)
			if !ok {
				return nil, fmt.Errorf("no instance of %s for %s", className, tag)
			}
			implVal, err := Force(impl)
			if err != nil {
				return nil, err
			}
			// Apply all arguments to the implementation
			var result Value = implVal
			for _, arg := range args {
				result, err = applyValue(result, arg)
				if err != nil {
					return nil, err
				}
			}
			return result, nil
		},
	}
}

// RegisterDataDecl registers constructors from a data declaration into the environment.
func RegisterDataDecl(env *Env, decl *ast.DataDecl) {
	for _, con := range decl.Constructors {
		if len(con.Fields) > 0 {
			// Record constructor: creates a RecVal with named fields
			registerRecordCon(env, con)
		} else if con.Arity == 0 {
			// Zero-arity constructor
			env.Set(con.Name, &Thunk{
				Result: &ConVal{Name: con.Name, Arity: 0},
				Forced: true,
			})
		} else {
			// Positional constructor with arity > 0
			registerPositionalCon(env, con.Name, con.Arity)
		}
	}
}

func registerPositionalCon(env *Env, name string, arity int) {
	env.Set(name, &Thunk{
		Result: &BuiltinVal{
			Name:  name,
			Arity: arity,
			Fn: func(args []Value) (Value, error) {
				return &ConVal{Name: name, Args: args, Arity: arity}, nil
			},
		},
		Forced: true,
	})
}

func registerRecordCon(env *Env, con ast.DataCon) {
	fields := make([]string, len(con.Fields))
	copy(fields, con.Fields)
	name := con.Name
	arity := len(fields)

	env.Set(name, &Thunk{
		Result: &BuiltinVal{
			Name:  name,
			Arity: arity,
			Fn: func(args []Value) (Value, error) {
				fieldMap := make(map[string]Value, len(fields))
				for i, f := range fields {
					fieldMap[f] = args[i]
				}
				return &RecVal{ConName: name, Fields: fieldMap}, nil
			},
		},
		Forced: true,
	})
}

// RegisterInstanceDecl registers an instance declaration's methods.
// For single-method classes (arity matches the instance def), the def body
// becomes the dispatch implementation directly.
func RegisterInstanceDecl(env *Env, instances *InstanceTable, decl *ast.InstanceDecl) {
	for i := range decl.Defs {
		def := &decl.Defs[i]
		var expr ast.Expr
		if len(def.Params) == 0 {
			expr = def.Body
		} else {
			expr = wrapLambdas(def.Params, def.Body)
		}
		instances.Register(decl.ClassName, decl.DispatchTag, &Thunk{Expr: expr, Env: env})
	}
}
