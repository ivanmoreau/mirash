package parser

import (
	"fmt"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

// ResolveProgram collects fixity declarations and resolves all ExprAtomSeq
// nodes in the program into proper expression trees.
func ResolveProgram(prog *ast.Program, baseFixity *FixityTable) (*ast.Program, error) {
	ft := NewFixityTable()
	// Copy base fixity entries
	if baseFixity != nil {
		for _, e := range baseFixity.entries {
			ft.Register(e.Pattern.Raw, e.Prec, e.Assoc)
		}
	}

	// First pass: collect all fixity declarations
	for _, decl := range prog.Decls {
		if fd, ok := decl.Node.(*ast.FixityDecl); ok {
			for _, op := range fd.Operators {
				ft.Register(op, fd.Precedence, fd.Fixity)
			}
		}
	}

	// Second pass: resolve all expressions
	for i, decl := range prog.Decls {
		resolved, err := resolveTopDecl(decl.Node, ft)
		if err != nil {
			return nil, err
		}
		prog.Decls[i].Node = resolved
	}

	return prog, nil
}

func resolveTopDecl(node ast.Node, ft *FixityTable) (ast.Node, error) {
	switch n := node.(type) {
	case *ast.Def:
		return resolveDef(n, ft)
	case *ast.InstanceDecl:
		for i, d := range n.Defs {
			rd, err := resolveDef(&d, ft)
			if err != nil {
				return nil, err
			}
			n.Defs[i] = *rd
		}
		return n, nil
	case *ast.TopExpr:
		r, err := resolveExpr(n.Expr, ft)
		if err != nil {
			return nil, err
		}
		n.Expr = r
		return n, nil
	default:
		return node, nil
	}
}

func resolveDef(d *ast.Def, ft *FixityTable) (*ast.Def, error) {
	if d.Body != nil {
		resolved, err := resolveExpr(d.Body, ft)
		if err != nil {
			return nil, fmt.Errorf("in definition %q: %w", d.Name, err)
		}
		d.Body = resolved
	}

	for i, g := range d.Guards {
		cond, err := resolveExpr(g.Cond, ft)
		if err != nil {
			return nil, err
		}
		body, err := resolveExpr(g.Body, ft)
		if err != nil {
			return nil, err
		}
		d.Guards[i].Cond = cond
		d.Guards[i].Body = body
	}

	for i, wd := range d.WhereDefs {
		rd, err := resolveDef(&wd, ft)
		if err != nil {
			return nil, err
		}
		d.WhereDefs[i] = *rd
	}

	return d, nil
}

func resolveExpr(expr ast.Expr, ft *FixityTable) (ast.Expr, error) {
	switch e := expr.(type) {
	case *ast.ExprAtomSeq:
		return Resolve(e, ft)

	case *ast.App:
		fn, err := resolveExpr(e.Func, ft)
		if err != nil {
			return nil, err
		}
		arg, err := resolveExpr(e.Arg, ft)
		if err != nil {
			return nil, err
		}
		e.Func = fn
		e.Arg = arg
		return e, nil

	case *ast.Lam:
		body, err := resolveExpr(e.Body, ft)
		if err != nil {
			return nil, err
		}
		e.Body = body
		return e, nil

	case *ast.Let:
		for i, d := range e.Defs {
			rd, err := resolveDef(&d, ft)
			if err != nil {
				return nil, err
			}
			e.Defs[i] = *rd
		}
		body, err := resolveExpr(e.Body, ft)
		if err != nil {
			return nil, err
		}
		e.Body = body
		return e, nil

	case *ast.Case:
		scrut, err := resolveExpr(e.Scrutinee, ft)
		if err != nil {
			return nil, err
		}
		e.Scrutinee = scrut
		for i, alt := range e.Alts {
			if alt.Body != nil {
				body, err := resolveExpr(alt.Body, ft)
				if err != nil {
					return nil, err
				}
				e.Alts[i].Body = body
			}
			for j, g := range alt.Guards {
				cond, err := resolveExpr(g.Cond, ft)
				if err != nil {
					return nil, err
				}
				body, err := resolveExpr(g.Body, ft)
				if err != nil {
					return nil, err
				}
				e.Alts[i].Guards[j].Cond = cond
				e.Alts[i].Guards[j].Body = body
			}
		}
		return e, nil

	case *ast.ListLit:
		for i, elem := range e.Elems {
			r, err := resolveExpr(elem, ft)
			if err != nil {
				return nil, err
			}
			e.Elems[i] = r
		}
		return e, nil

	case *ast.ListRange:
		from, err := resolveExpr(e.From, ft)
		if err != nil {
			return nil, err
		}
		e.From = from
		if e.To != nil {
			to, err := resolveExpr(e.To, ft)
			if err != nil {
				return nil, err
			}
			e.To = to
		}
		return e, nil

	case *ast.ListComp:
		body, err := resolveExpr(e.Body, ft)
		if err != nil {
			return nil, err
		}
		e.Body = body
		for i, q := range e.Quals {
			r, err := resolveExpr(q.Expr, ft)
			if err != nil {
				return nil, err
			}
			e.Quals[i].Expr = r
		}
		return e, nil

	case *ast.DoExpr:
		for i, s := range e.Stmts {
			if s.Expr != nil {
				r, err := resolveExpr(s.Expr, ft)
				if err != nil {
					return nil, err
				}
				e.Stmts[i].Expr = r
			}
			for j, d := range s.Defs {
				rd, err := resolveDef(&d, ft)
				if err != nil {
					return nil, err
				}
				e.Stmts[i].Defs[j] = *rd
			}
		}
		return e, nil

	case *ast.RecordLit:
		for i, f := range e.Fields {
			r, err := resolveExpr(f.Val, ft)
			if err != nil {
				return nil, err
			}
			e.Fields[i].Val = r
		}
		return e, nil

	case *ast.StreamArg:
		arg, err := resolveExpr(e.Arg, ft)
		if err != nil {
			return nil, err
		}
		e.Arg = arg
		return e, nil

	default:
		// Lit, Var, Con, etc. — already resolved
		return expr, nil
	}
}
