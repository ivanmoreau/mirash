package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ivanmolinarebolledo/mirash/ast"
	"github.com/ivanmolinarebolledo/mirash/desugar"
	"github.com/ivanmolinarebolledo/mirash/eval"
	"github.com/ivanmolinarebolledo/mirash/module"
	"github.com/ivanmolinarebolledo/mirash/native"
	"github.com/ivanmolinarebolledo/mirash/parser"
)

func main() {
	parseOnly := flag.Bool("parse-only", false, "parse and print AST, do not evaluate")
	evalExpr := flag.String("e", "", "evaluate an expression")
	flag.Parse()

	var src []byte
	var filename string
	var err error

	if *evalExpr != "" {
		src = []byte(*evalExpr)
		filename = "<expr>"
	} else if flag.NArg() > 0 {
		filename = flag.Arg(0)
		src, err = os.ReadFile(filename)
		if err != nil {
			fatal(err)
		}
	} else {
		filename = "<stdin>"
		src, err = io.ReadAll(os.Stdin)
		if err != nil {
			fatal(err)
		}
	}

	result, err := run(filename, src, *parseOnly)
	if err != nil {
		fatal(err)
	}
	if result != "" {
		fmt.Println(result)
	}
}

func run(filename string, src []byte, parseOnly bool) (string, error) {
	// Layout preprocessing
	src = parser.InsertLayout(src)

	// Parse
	parsed, err := parser.Parse(filename, src)
	if err != nil {
		return "", fmt.Errorf("parse error: %w", err)
	}
	prog := parsed.(*ast.Program)

	// Resolve expressions via Pratt parser
	prog, err = parser.ResolveProgram(prog, eval.PreludeFixity())
	if err != nil {
		return "", fmt.Errorf("resolve error: %w", err)
	}

	if parseOnly {
		return fmt.Sprintf("%+v", prog), nil
	}

	// Desugar
	prog, err = desugar.Desugar(prog)
	if err != nil {
		return "", fmt.Errorf("desugar error: %w", err)
	}

	// Evaluate
	env := eval.Prelude()
	topEnv := eval.NewTopEnv(env)

	// Load imported modules
	resolver := module.NewResolver(filename)
	if err := loadImports(prog, topEnv, resolver); err != nil {
		return "", err
	}

	// First pass: register all declarations (so top-level exprs can reference them)
	for _, decl := range prog.Decls {
		topEnv.RegisterDecl(decl.Node)
	}

	// Second pass: evaluate top-level expressions in order
	var results []string
	for _, decl := range prog.Decls {
		te, ok := decl.Node.(*ast.TopExpr)
		if !ok {
			continue
		}
		thunk := &eval.Thunk{Expr: te.Expr, Env: topEnv.Env}
		val, err := eval.Force(thunk)
		if err != nil {
			return "", fmt.Errorf("runtime error: %w", err)
		}
		results = append(results, eval.FormatValue(val))
	}

	return strings.Join(results, "\n"), nil
}

// loadImports processes import declarations and loads module sources.
func loadImports(prog *ast.Program, topEnv *eval.TopEnv, resolver *module.Resolver) error {
	for _, decl := range prog.Decls {
		imp, ok := decl.Node.(*ast.ImportDecl)
		if !ok {
			continue
		}

		// Check for native (Go-implemented) module first
		modKey := strings.Join(imp.Path, ".")
		if mod, ok := native.Modules[modKey]; ok {
			mod.Register(topEnv.Env)
			resolver.MarkLoaded(imp.Path)
			continue
		}

		filename, src, err := resolver.Resolve(imp.Path)
		if err != nil {
			return fmt.Errorf("import error: %w", err)
		}

		// Parse the imported module
		src = parser.InsertLayout(src)
		parsed, err := parser.Parse(filename, src)
		if err != nil {
			return fmt.Errorf("import %s: parse error: %w", filename, err)
		}
		modProg := parsed.(*ast.Program)

		modProg, err = parser.ResolveProgram(modProg, eval.PreludeFixity())
		if err != nil {
			return fmt.Errorf("import %s: resolve error: %w", filename, err)
		}

		modProg, err = desugar.Desugar(modProg)
		if err != nil {
			return fmt.Errorf("import %s: desugar error: %w", filename, err)
		}

		// Recursively load imports from the module
		if err := loadImports(modProg, topEnv, resolver); err != nil {
			return err
		}

		// Register module declarations
		// TODO: handle qualified imports, selective imports, and export filtering
		for _, modDecl := range modProg.Decls {
			topEnv.RegisterDecl(modDecl.Node)
		}
	}
	return nil
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "mirash: %v\n", err)
	os.Exit(1)
}
