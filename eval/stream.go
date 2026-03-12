package eval

import (
	"strings"
)

// StreamVal wraps the output of a shell command as a lazy stream of lines.
type StreamVal struct {
	Lines    []string // output lines
	ExitCode int
}

func (v *StreamVal) Tag() Tag       { return TagStream }
func (v *StreamVal) String() string { return strings.Join(v.Lines, "\n") }

// ToList converts a stream to a Cons/Nil list of string values.
func (v *StreamVal) ToList() Value {
	var result Value = &ConVal{Name: "Nil", Arity: 0}
	for i := len(v.Lines) - 1; i >= 0; i-- {
		result = &ConVal{
			Name:  "Cons",
			Args:  []Value{&StrVal{S: v.Lines[i]}, result},
			Arity: 2,
		}
	}
	return result
}
