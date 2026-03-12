package eval

import "github.com/ivanmolinarebolledo/mirash/ast"

// TopEnv manages top-level definitions with mutual recursion support.
type TopEnv struct {
	Env       *Env
	Classes   *ClassTable
	Instances *InstanceTable
}

// NewTopEnv creates a TopEnv with initialized tables.
func NewTopEnv(env *Env) *TopEnv {
	return &TopEnv{
		Env:       env,
		Classes:   NewClassTable(),
		Instances: NewInstanceTable(),
	}
}

// RegisterDef adds a top-level definition to the environment.
// Multi-param defs are wrapped in nested lambdas.
func (te *TopEnv) RegisterDef(def *ast.Def) {
	var expr ast.Expr
	if len(def.Params) == 0 {
		expr = def.Body
	} else {
		expr = wrapLambdas(def.Params, def.Body)
	}
	te.Env.Set(def.Name, &Thunk{Expr: expr, Env: te.Env})
}

// RegisterDataDecl registers all constructors from a data declaration.
func (te *TopEnv) RegisterDataDecl(decl *ast.DataDecl) {
	RegisterDataDecl(te.Env, decl)
}

// RegisterClassDecl registers a class and creates a dispatch builtin.
func (te *TopEnv) RegisterClassDecl(decl *ast.ClassDecl) {
	te.Classes.Register(decl.Name, decl.Arity)
	// Create a dispatch builtin that will resolve at call time
	builtin := MakeDispatchBuiltin(decl.Name, decl.Arity, te.Instances)
	te.Env.Set(decl.Name, &Thunk{Result: builtin, Forced: true})
}

// RegisterInstanceDecl registers instance methods for dispatch.
func (te *TopEnv) RegisterInstanceDecl(decl *ast.InstanceDecl) {
	RegisterInstanceDecl(te.Env, te.Instances, decl)
}

// RegisterDecl registers any top-level declaration.
func (te *TopEnv) RegisterDecl(node ast.Node) {
	switch d := node.(type) {
	case *ast.Def:
		te.RegisterDef(d)
	case *ast.DataDecl:
		te.RegisterDataDecl(d)
	case *ast.ClassDecl:
		te.RegisterClassDecl(d)
	case *ast.InstanceDecl:
		te.RegisterInstanceDecl(d)
	case *ast.TopExpr:
		// Top-level expressions are handled by the runner, not registered
	// FixityDecl, ImportDecl, ModuleDecl are handled elsewhere
	}
}
