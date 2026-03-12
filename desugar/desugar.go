// Package desugar transforms a resolved Mirash AST into core form.
package desugar

import (
	"github.com/ivanmolinarebolledo/mirash/ast"
)

// Desugar transforms a program into core form:
// - where clauses -> let-in
// - do notation -> flatMap chains
// - guards in definitions -> if_then_else_ chains
// - list comprehensions -> flatMap/filter chains
// - list ranges -> enumFromTo/enumFrom
func Desugar(prog *ast.Program) (*ast.Program, error) {
	for i, decl := range prog.Decls {
		d, err := desugarTopDecl(decl.Node)
		if err != nil {
			return nil, err
		}
		prog.Decls[i].Node = d
	}
	return prog, nil
}

func desugarTopDecl(node ast.Node) (ast.Node, error) {
	switch n := node.(type) {
	case *ast.Def:
		return desugarDef(n)
	case *ast.InstanceDecl:
		for i, d := range n.Defs {
			dd, err := desugarDef(&d)
			if err != nil {
				return nil, err
			}
			n.Defs[i] = *dd
		}
		return n, nil
	case *ast.TopExpr:
		e, err := desugarExpr(n.Expr)
		if err != nil {
			return nil, err
		}
		n.Expr = e
		return n, nil
	default:
		return node, nil
	}
}

func desugarDef(d *ast.Def) (*ast.Def, error) {
	// Desugar guarded RHS: | g1 = e1 | g2 = e2 -> if_then_else_ g1 e1 (if_then_else_ g2 e2 (error ...))
	if len(d.Guards) > 0 && d.Body == nil {
		d.Body = desugarGuards(d.Guards)
		d.Guards = nil
	}

	// Desugar where clause: body where { defs } -> let { defs } in body
	if len(d.WhereDefs) > 0 && d.Body != nil {
		desugaredWhereDefs := make([]ast.Def, len(d.WhereDefs))
		for i, wd := range d.WhereDefs {
			dd, err := desugarDef(&wd)
			if err != nil {
				return nil, err
			}
			desugaredWhereDefs[i] = *dd
		}
		d.Body = &ast.Let{
			Position: d.Body.Pos(),
			Defs:     desugaredWhereDefs,
			Body:     d.Body,
		}
		d.WhereDefs = nil
	}

	// Desugar body expression
	if d.Body != nil {
		body, err := desugarExpr(d.Body)
		if err != nil {
			return nil, err
		}
		d.Body = body
	}

	return d, nil
}

func desugarGuards(guards []ast.Guard) ast.Expr {
	if len(guards) == 0 {
		// Runtime error for non-exhaustive guards
		return &ast.Var{Name: "_guardError"}
	}
	g := guards[0]
	// if_then_else_ cond body (rest...)
	return mkApp3(
		&ast.Var{Name: "if_then_else_"},
		g.Cond,
		g.Body,
		desugarGuards(guards[1:]),
	)
}

func desugarExpr(expr ast.Expr) (ast.Expr, error) {
	switch e := expr.(type) {
	case *ast.DoExpr:
		return desugarDo(e.Stmts)

	case *ast.ListComp:
		return desugarListComp(e)

	case *ast.ListRange:
		return desugarListRange(e)

	case *ast.App:
		fn, err := desugarExpr(e.Func)
		if err != nil {
			return nil, err
		}
		arg, err := desugarExpr(e.Arg)
		if err != nil {
			return nil, err
		}
		e.Func = fn
		e.Arg = arg
		return e, nil

	case *ast.Lam:
		body, err := desugarExpr(e.Body)
		if err != nil {
			return nil, err
		}
		e.Body = body
		return e, nil

	case *ast.Let:
		for i, d := range e.Defs {
			dd, err := desugarDef(&d)
			if err != nil {
				return nil, err
			}
			e.Defs[i] = *dd
		}
		body, err := desugarExpr(e.Body)
		if err != nil {
			return nil, err
		}
		e.Body = body
		return e, nil

	case *ast.Case:
		scrut, err := desugarExpr(e.Scrutinee)
		if err != nil {
			return nil, err
		}
		e.Scrutinee = scrut
		for i, alt := range e.Alts {
			if alt.Body != nil {
				body, err := desugarExpr(alt.Body)
				if err != nil {
					return nil, err
				}
				e.Alts[i].Body = body
			}
			for j, g := range alt.Guards {
				cond, err := desugarExpr(g.Cond)
				if err != nil {
					return nil, err
				}
				body, err := desugarExpr(g.Body)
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
			r, err := desugarExpr(elem)
			if err != nil {
				return nil, err
			}
			e.Elems[i] = r
		}
		return e, nil

	case *ast.RecordLit:
		for i, f := range e.Fields {
			r, err := desugarExpr(f.Val)
			if err != nil {
				return nil, err
			}
			e.Fields[i].Val = r
		}
		return e, nil

	default:
		return expr, nil
	}
}

// desugarDo transforms do-notation into flatMap chains:
//   do { x <- e1 ; rest } => flatMap e1 (\x -> desugar(do { rest }))
//   do { e1 ; rest }       => flatMap e1 (\_ -> desugar(do { rest }))
//   do { let { d } ; rest } => let { d } in desugar(do { rest })
//   do { e }                => e
func desugarDo(stmts []ast.DoStmt) (ast.Expr, error) {
	if len(stmts) == 0 {
		return &ast.Var{Name: "_doError"}, nil
	}

	s := stmts[0]

	// Last statement
	if len(stmts) == 1 {
		if s.Defs != nil {
			// let at end is weird but handle it
			return desugarExpr(s.Expr)
		}
		return desugarExpr(s.Expr)
	}

	rest, err := desugarDo(stmts[1:])
	if err != nil {
		return nil, err
	}

	// let statement
	if s.Defs != nil {
		for i, d := range s.Defs {
			dd, err := desugarDef(&d)
			if err != nil {
				return nil, err
			}
			s.Defs[i] = *dd
		}
		return &ast.Let{Position: s.Position, Defs: s.Defs, Body: rest}, nil
	}

	e, err := desugarExpr(s.Expr)
	if err != nil {
		return nil, err
	}

	// Bind: x <- e1 ; rest => flatMap e1 (\x -> rest)
	var param ast.Pat
	if s.Pat != nil {
		param = s.Pat
	} else {
		param = &ast.PatWild{}
	}

	return mkApp2(
		&ast.Var{Name: "flatMap"},
		e,
		&ast.Lam{Param: param, Body: rest},
	), nil
}

// desugarListComp: [e | x <- xs, p, ...] => flatMap xs (\x -> if p then [e] else [])
func desugarListComp(lc *ast.ListComp) (ast.Expr, error) {
	body, err := desugarExpr(lc.Body)
	if err != nil {
		return nil, err
	}
	return desugarQuals(body, lc.Quals)
}

func desugarQuals(body ast.Expr, quals []ast.Qual) (ast.Expr, error) {
	if len(quals) == 0 {
		return &ast.ListLit{Elems: []ast.Expr{body}}, nil
	}

	q := quals[0]
	rest, err := desugarQuals(body, quals[1:])
	if err != nil {
		return nil, err
	}

	if q.Pat != nil {
		// Generator: x <- xs => flatMap xs (\x -> rest)
		e, err := desugarExpr(q.Expr)
		if err != nil {
			return nil, err
		}
		return mkApp2(
			&ast.Var{Name: "flatMap"},
			e,
			&ast.Lam{Param: q.Pat, Body: rest},
		), nil
	}

	// Filter: p => if p then rest else []
	cond, err := desugarExpr(q.Expr)
	if err != nil {
		return nil, err
	}
	return mkApp3(
		&ast.Var{Name: "if_then_else_"},
		cond,
		rest,
		&ast.ListLit{},
	), nil
}

// desugarListRange: [a..b] -> enumFromTo a b, [a..] -> enumFrom a
func desugarListRange(lr *ast.ListRange) (ast.Expr, error) {
	from, err := desugarExpr(lr.From)
	if err != nil {
		return nil, err
	}
	if lr.To != nil {
		to, err := desugarExpr(lr.To)
		if err != nil {
			return nil, err
		}
		return mkApp2(&ast.Var{Name: "enumFromTo"}, from, to), nil
	}
	return mkApp1(&ast.Var{Name: "enumFrom"}, from), nil
}

// mkApp1 builds App(f, a)
func mkApp1(f, a ast.Expr) ast.Expr {
	return &ast.App{Func: f, Arg: a}
}

// mkApp2 builds App(App(f, a), b)
func mkApp2(f, a, b ast.Expr) ast.Expr {
	return &ast.App{Func: &ast.App{Func: f, Arg: a}, Arg: b}
}

// mkApp3 builds App(App(App(f, a), b), c)
func mkApp3(f, a, b, c ast.Expr) ast.Expr {
	return &ast.App{Func: &ast.App{Func: &ast.App{Func: f, Arg: a}, Arg: b}, Arg: c}
}
