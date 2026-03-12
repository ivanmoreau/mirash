package eval

import (
	"fmt"
	"os/exec"
	"strings"
)

// FFICall executes a shell command eagerly and returns a StreamVal.
// cmdName is the command, args are string-coerced arguments.
// If stdin is non-nil, it's piped as stdin to the process.
func FFICall(cmdName string, args []Value, stdin *string) (Value, error) {
	strArgs := make([]string, len(args))
	for i, arg := range args {
		strArgs[i] = coerceToString(arg)
	}

	cmd := exec.Command(cmdName, strArgs...)
	if stdin != nil {
		cmd.Stdin = strings.NewReader(*stdin)
	}

	out, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, fmt.Errorf("ffi: %s: %w", cmdName, err)
		}
	}

	output := string(out)
	// Trim trailing newline
	output = strings.TrimRight(output, "\n")

	var lines []string
	if output != "" {
		lines = strings.Split(output, "\n")
	}

	return &StreamVal{Lines: lines, ExitCode: exitCode}, nil
}

// FFIVal represents an unbound function that will be executed as a shell command.
// It accumulates arguments until forced.
type FFIVal struct {
	Name  string
	Args  []Value
	Stdin *string // set by @arg
}

func (v *FFIVal) Tag() Tag       { return TagStream }
func (v *FFIVal) String() string { return fmt.Sprintf("<ffi:%s>", v.Name) }

// Apply adds an argument to the FFI call.
func (v *FFIVal) Apply(arg Value) *FFIVal {
	newArgs := make([]Value, len(v.Args)+1)
	copy(newArgs, v.Args)
	newArgs[len(v.Args)] = arg
	return &FFIVal{Name: v.Name, Args: newArgs, Stdin: v.Stdin}
}

// ApplyStdin sets the stdin pipe for the FFI call.
func (v *FFIVal) ApplyStdin(stdinVal Value) *FFIVal {
	s := coerceToString(stdinVal)
	return &FFIVal{Name: v.Name, Args: v.Args, Stdin: &s}
}

// Execute runs the FFI command eagerly.
func (v *FFIVal) Execute() (Value, error) {
	return FFICall(v.Name, v.Args, v.Stdin)
}

func coerceToString(v Value) string {
	switch val := v.(type) {
	case *StrVal:
		return val.S
	case *NumVal:
		return formatNum(val.N)
	case *StreamVal:
		return val.String()
	case *FFIVal:
		result, err := val.Execute()
		if err != nil {
			return ""
		}
		return coerceToString(result)
	default:
		return v.String()
	}
}
