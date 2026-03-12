// Package eval implements the Mirash evaluator.
package eval

import (
	"fmt"
	"strings"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

// Value is a Mirash value in WHNF.
type Value interface {
	Tag() Tag
	String() string
}

// Tag identifies the runtime type of a value.
type Tag int

const (
	TagNumber Tag = iota
	TagString
	TagRecord
	TagList
	TagStream
	TagLambda
	TagCon
)

// NumVal is a number value.
type NumVal struct {
	N float64
}

func (v *NumVal) Tag() Tag       { return TagNumber }
func (v *NumVal) String() string { return fmt.Sprintf("%g", v.N) }

// StrVal is a string value.
type StrVal struct {
	S string
}

func (v *StrVal) Tag() Tag       { return TagString }
func (v *StrVal) String() string { return v.S }

// RecVal is a record value.
type RecVal struct {
	ConName string // constructor name, if any
	Fields  map[string]Value
}

func (v *RecVal) Tag() Tag { return TagRecord }
func (v *RecVal) String() string {
	parts := make([]string, 0, len(v.Fields))
	for k, val := range v.Fields {
		parts = append(parts, fmt.Sprintf("%s = %s", k, val.String()))
	}
	if v.ConName != "" {
		return fmt.Sprintf("%s {%s}", v.ConName, strings.Join(parts, ", "))
	}
	return fmt.Sprintf("{%s}", strings.Join(parts, ", "))
}

// LamVal is a lambda/closure value.
type LamVal struct {
	Param ast.Pat
	Body  ast.Expr
	Env   *Env
}

func (v *LamVal) Tag() Tag       { return TagLambda }
func (v *LamVal) String() string { return "<lambda>" }

// ConVal is a constructor value (positional, possibly partially applied).
type ConVal struct {
	Name     string
	Args     []Value
	Arity    int // total expected args; len(Args) < Arity means partial application
}

func (v *ConVal) Tag() Tag { return TagCon }
func (v *ConVal) String() string {
	if len(v.Args) == 0 {
		return v.Name
	}
	parts := make([]string, len(v.Args))
	for i, a := range v.Args {
		parts[i] = a.String()
	}
	return fmt.Sprintf("%s %s", v.Name, strings.Join(parts, " "))
}

// BuiltinVal wraps a Go function as a Mirash value.
type BuiltinVal struct {
	Name  string
	Arity int
	Args  []Value // partially applied args
	Fn    func([]Value) (Value, error)
}

func (v *BuiltinVal) Tag() Tag       { return TagLambda }
func (v *BuiltinVal) String() string { return fmt.Sprintf("<builtin:%s>", v.Name) }

// Apply applies one argument to a builtin, returning a new partial or the result.
func (v *BuiltinVal) Apply(arg Value) (Value, error) {
	args := append(append([]Value{}, v.Args...), arg)
	if len(args) < v.Arity {
		return &BuiltinVal{Name: v.Name, Arity: v.Arity, Args: args, Fn: v.Fn}, nil
	}
	return v.Fn(args)
}

// Thunk represents a lazy, memoized computation.
type Thunk struct {
	Expr   ast.Expr
	Env    *Env
	Result Value
	Forced bool
}
