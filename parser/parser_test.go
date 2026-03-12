package parser

import (
	"testing"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

func mustParse(t *testing.T, input string) *ast.Program {
	t.Helper()
	result, err := Parse("test", []byte(input))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	prog, ok := result.(*ast.Program)
	if !ok {
		t.Fatalf("expected *ast.Program, got %T", result)
	}
	return prog
}

func expectDef(t *testing.T, prog *ast.Program, idx int) *ast.Def {
	t.Helper()
	if idx >= len(prog.Decls) {
		t.Fatalf("expected at least %d decls, got %d", idx+1, len(prog.Decls))
	}
	def, ok := prog.Decls[idx].Node.(*ast.Def)
	if !ok {
		t.Fatalf("decl[%d]: expected *ast.Def, got %T", idx, prog.Decls[idx].Node)
	}
	return def
}

func TestParseSimpleDef(t *testing.T) {
	prog := mustParse(t, "x = 42")
	def := expectDef(t, prog, 0)
	if def.Name != "x" {
		t.Fatalf("expected name 'x', got %q", def.Name)
	}
	lit, ok := def.Body.(*ast.Lit)
	if !ok {
		t.Fatalf("expected Lit body, got %T", def.Body)
	}
	if lit.Value != float64(42) {
		t.Fatalf("expected 42, got %v", lit.Value)
	}
}

func TestParseDefWithParams(t *testing.T) {
	prog := mustParse(t, "f x y = x")
	def := expectDef(t, prog, 0)
	if def.Name != "f" {
		t.Fatalf("expected name 'f', got %q", def.Name)
	}
	if len(def.Params) != 2 {
		t.Fatalf("expected 2 params, got %d", len(def.Params))
	}
}

func TestParseLambda(t *testing.T) {
	prog := mustParse(t, `f = \x -> x`)
	def := expectDef(t, prog, 0)
	lam, ok := def.Body.(*ast.Lam)
	if !ok {
		t.Fatalf("expected Lam, got %T", def.Body)
	}
	pv, ok := lam.Param.(*ast.PatVar)
	if !ok {
		t.Fatalf("expected PatVar param, got %T", lam.Param)
	}
	if pv.Name != "x" {
		t.Fatalf("expected param 'x', got %q", pv.Name)
	}
}

func TestParseMultiParamLambda(t *testing.T) {
	prog := mustParse(t, `f = \x y -> x`)
	def := expectDef(t, prog, 0)
	lam, ok := def.Body.(*ast.Lam)
	if !ok {
		t.Fatalf("expected outer Lam, got %T", def.Body)
	}
	_, ok = lam.Body.(*ast.Lam)
	if !ok {
		t.Fatalf("expected inner Lam, got %T", lam.Body)
	}
}

func TestParseLet(t *testing.T) {
	prog := mustParse(t, "f = let { x = 1 } in x")
	def := expectDef(t, prog, 0)
	letExpr, ok := def.Body.(*ast.Let)
	if !ok {
		t.Fatalf("expected Let, got %T", def.Body)
	}
	if len(letExpr.Defs) != 1 {
		t.Fatalf("expected 1 let def, got %d", len(letExpr.Defs))
	}
	if letExpr.Defs[0].Name != "x" {
		t.Fatalf("expected let def 'x', got %q", letExpr.Defs[0].Name)
	}
}

func TestParseLetMultiple(t *testing.T) {
	prog := mustParse(t, "f = let { x = 1 ; y = 2 } in x")
	def := expectDef(t, prog, 0)
	letExpr := def.Body.(*ast.Let)
	if len(letExpr.Defs) != 2 {
		t.Fatalf("expected 2 let defs, got %d", len(letExpr.Defs))
	}
}

func TestParseCase(t *testing.T) {
	prog := mustParse(t, `f x = case x of { True -> 1 ; False -> 0 }`)
	def := expectDef(t, prog, 0)
	caseExpr, ok := def.Body.(*ast.Case)
	if !ok {
		t.Fatalf("expected Case, got %T", def.Body)
	}
	if len(caseExpr.Alts) != 2 {
		t.Fatalf("expected 2 alts, got %d", len(caseExpr.Alts))
	}
}

func TestParseCaseWild(t *testing.T) {
	prog := mustParse(t, `f x = case x of { _ -> 0 }`)
	def := expectDef(t, prog, 0)
	caseExpr := def.Body.(*ast.Case)
	_, ok := caseExpr.Alts[0].Pat.(*ast.PatWild)
	if !ok {
		t.Fatalf("expected PatWild, got %T", caseExpr.Alts[0].Pat)
	}
}

func TestParseString(t *testing.T) {
	prog := mustParse(t, `x = "hello world"`)
	def := expectDef(t, prog, 0)
	lit, ok := def.Body.(*ast.Lit)
	if !ok {
		t.Fatalf("expected Lit, got %T", def.Body)
	}
	if lit.Value != "hello world" {
		t.Fatalf("expected 'hello world', got %v", lit.Value)
	}
}

func TestParseMultilineString(t *testing.T) {
	prog := mustParse(t, `x = """hello
world"""`)
	def := expectDef(t, prog, 0)
	lit := def.Body.(*ast.Lit)
	if lit.Value != "hello\nworld" {
		t.Fatalf("expected multiline string, got %q", lit.Value)
	}
}

func TestParseNegativeNumber(t *testing.T) {
	prog := mustParse(t, "x = -42")
	def := expectDef(t, prog, 0)
	lit := def.Body.(*ast.Lit)
	if lit.Value != float64(-42) {
		t.Fatalf("expected -42, got %v", lit.Value)
	}
}

func TestParseFloat(t *testing.T) {
	prog := mustParse(t, "x = 3.14")
	def := expectDef(t, prog, 0)
	lit := def.Body.(*ast.Lit)
	if lit.Value != 3.14 {
		t.Fatalf("expected 3.14, got %v", lit.Value)
	}
}

func TestParseEmptyList(t *testing.T) {
	prog := mustParse(t, "x = []")
	def := expectDef(t, prog, 0)
	ll, ok := def.Body.(*ast.ListLit)
	if !ok {
		t.Fatalf("expected ListLit, got %T", def.Body)
	}
	if len(ll.Elems) != 0 {
		t.Fatalf("expected empty list, got %d elems", len(ll.Elems))
	}
}

func TestParseList(t *testing.T) {
	prog := mustParse(t, "x = [1, 2, 3]")
	def := expectDef(t, prog, 0)
	ll, ok := def.Body.(*ast.ListLit)
	if !ok {
		t.Fatalf("expected ListLit, got %T", def.Body)
	}
	if len(ll.Elems) != 3 {
		t.Fatalf("expected 3 elems, got %d", len(ll.Elems))
	}
}

func TestParseRecord(t *testing.T) {
	prog := mustParse(t, "x = { a = 1, b = 2 }")
	def := expectDef(t, prog, 0)
	rec, ok := def.Body.(*ast.RecordLit)
	if !ok {
		t.Fatalf("expected RecordLit, got %T", def.Body)
	}
	if len(rec.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(rec.Fields))
	}
}

func TestParseFixityDecl(t *testing.T) {
	prog := mustParse(t, "infixl 6 _+_ _-_")
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	fd, ok := prog.Decls[0].Node.(*ast.FixityDecl)
	if !ok {
		t.Fatalf("expected FixityDecl, got %T", prog.Decls[0].Node)
	}
	if fd.Fixity != ast.InfixL {
		t.Fatalf("expected InfixL, got %v", fd.Fixity)
	}
	if fd.Precedence != 6 {
		t.Fatalf("expected precedence 6, got %d", fd.Precedence)
	}
	if len(fd.Operators) != 2 {
		t.Fatalf("expected 2 operators, got %d", len(fd.Operators))
	}
	if fd.Operators[0] != "_+_" {
		t.Fatalf("expected '_+_', got %q", fd.Operators[0])
	}
}

func TestParseDataDecl(t *testing.T) {
	prog := mustParse(t, "data Just _ | Nothing")
	dd, ok := prog.Decls[0].Node.(*ast.DataDecl)
	if !ok {
		t.Fatalf("expected DataDecl, got %T", prog.Decls[0].Node)
	}
	if len(dd.Constructors) != 2 {
		t.Fatalf("expected 2 constructors, got %d", len(dd.Constructors))
	}
	if dd.Constructors[0].Name != "Just" {
		t.Fatalf("expected 'Just', got %q", dd.Constructors[0].Name)
	}
	if dd.Constructors[0].Arity != 1 {
		t.Fatalf("expected arity 1, got %d", dd.Constructors[0].Arity)
	}
	if dd.Constructors[1].Name != "Nothing" {
		t.Fatalf("expected 'Nothing', got %q", dd.Constructors[1].Name)
	}
}

func TestParseDataDeclRecord(t *testing.T) {
	prog := mustParse(t, "data Point { x, y }")
	dd := prog.Decls[0].Node.(*ast.DataDecl)
	if len(dd.Constructors[0].Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(dd.Constructors[0].Fields))
	}
}

func TestParseImport(t *testing.T) {
	prog := mustParse(t, `import Core.B.Component (function)`)
	id, ok := prog.Decls[0].Node.(*ast.ImportDecl)
	if !ok {
		t.Fatalf("expected ImportDecl, got %T", prog.Decls[0].Node)
	}
	if len(id.Path) != 3 || id.Path[0] != "Core" {
		t.Fatalf("unexpected path: %v", id.Path)
	}
	if len(id.Items) != 1 || id.Items[0] != "function" {
		t.Fatalf("unexpected items: %v", id.Items)
	}
}

func TestParseImportQualified(t *testing.T) {
	prog := mustParse(t, `import qualified Data.Map as Map`)
	id := prog.Decls[0].Node.(*ast.ImportDecl)
	if !id.Qualified {
		t.Fatal("expected qualified")
	}
	if id.Alias != "Map" {
		t.Fatalf("expected alias 'Map', got %q", id.Alias)
	}
}

func TestParseModuleDecl(t *testing.T) {
	prog := mustParse(t, `module Library.A.Component (foo, bar)`)
	md, ok := prog.Decls[0].Node.(*ast.ModuleDecl)
	if !ok {
		t.Fatalf("expected ModuleDecl, got %T", prog.Decls[0].Node)
	}
	if len(md.Path) != 3 {
		t.Fatalf("expected 3-part path, got %v", md.Path)
	}
	if len(md.Exports) != 2 {
		t.Fatalf("expected 2 exports, got %d", len(md.Exports))
	}
}

func TestParseClassDecl(t *testing.T) {
	prog := mustParse(t, "class show 1")
	cd, ok := prog.Decls[0].Node.(*ast.ClassDecl)
	if !ok {
		t.Fatalf("expected ClassDecl, got %T", prog.Decls[0].Node)
	}
	if cd.Name != "show" {
		t.Fatalf("expected 'show', got %q", cd.Name)
	}
	if cd.Arity != 1 {
		t.Fatalf("expected arity 1, got %d", cd.Arity)
	}
}

func TestParseInstanceDecl(t *testing.T) {
	prog := mustParse(t, `instance show Number where { show x = x }`)
	id, ok := prog.Decls[0].Node.(*ast.InstanceDecl)
	if !ok {
		t.Fatalf("expected InstanceDecl, got %T", prog.Decls[0].Node)
	}
	if id.ClassName != "show" {
		t.Fatalf("expected class 'show', got %q", id.ClassName)
	}
	if id.DispatchTag != "Number" {
		t.Fatalf("expected tag 'Number', got %q", id.DispatchTag)
	}
	if len(id.Defs) != 1 {
		t.Fatalf("expected 1 def, got %d", len(id.Defs))
	}
}

func TestParseExprAtomSeq(t *testing.T) {
	// f x y produces an ExprAtomSeq with 3 atoms
	prog := mustParse(t, "z = f x y")
	def := expectDef(t, prog, 0)
	seq, ok := def.Body.(*ast.ExprAtomSeq)
	if !ok {
		t.Fatalf("expected ExprAtomSeq, got %T", def.Body)
	}
	if len(seq.Atoms) != 3 {
		t.Fatalf("expected 3 atoms, got %d", len(seq.Atoms))
	}
}

func TestParseExprWithOperator(t *testing.T) {
	// 1 + 2 produces ExprAtomSeq with 3 atoms: Lit(1), NamePart(+), Lit(2)
	prog := mustParse(t, "x = 1 + 2")
	def := expectDef(t, prog, 0)
	seq, ok := def.Body.(*ast.ExprAtomSeq)
	if !ok {
		t.Fatalf("expected ExprAtomSeq, got %T", def.Body)
	}
	if len(seq.Atoms) != 3 {
		t.Fatalf("expected 3 atoms, got %d", len(seq.Atoms))
	}
	_, ok = seq.Atoms[1].(*ast.NamePartAtom)
	if !ok {
		t.Fatalf("expected NamePartAtom for '+', got %T", seq.Atoms[1])
	}
}

func TestParseLineComment(t *testing.T) {
	prog := mustParse(t, "-- this is a comment\nx = 1")
	def := expectDef(t, prog, 0)
	if def.Name != "x" {
		t.Fatalf("expected 'x', got %q", def.Name)
	}
}

func TestParseBlockComment(t *testing.T) {
	prog := mustParse(t, "{- comment -} x = 1")
	def := expectDef(t, prog, 0)
	if def.Name != "x" {
		t.Fatalf("expected 'x', got %q", def.Name)
	}
}

func TestParseNestedComment(t *testing.T) {
	prog := mustParse(t, "{- {- nested -} -} x = 1")
	def := expectDef(t, prog, 0)
	if def.Name != "x" {
		t.Fatalf("expected 'x', got %q", def.Name)
	}
}

func TestParseDoExpr(t *testing.T) {
	prog := mustParse(t, `f = do { x <- a ; pure x }`)
	def := expectDef(t, prog, 0)
	doExpr, ok := def.Body.(*ast.DoExpr)
	if !ok {
		t.Fatalf("expected DoExpr, got %T", def.Body)
	}
	if len(doExpr.Stmts) != 2 {
		t.Fatalf("expected 2 stmts, got %d", len(doExpr.Stmts))
	}
	// First stmt is a bind
	if doExpr.Stmts[0].Pat == nil {
		t.Fatal("expected first stmt to be a bind (have Pat)")
	}
}

func TestParseStreamArg(t *testing.T) {
	// grep "pattern" @input
	prog := mustParse(t, `x = grep "pattern" @input`)
	def := expectDef(t, prog, 0)
	seq, ok := def.Body.(*ast.ExprAtomSeq)
	if !ok {
		t.Fatalf("expected ExprAtomSeq, got %T", def.Body)
	}
	// Should have: grep, "pattern", @input
	if len(seq.Atoms) != 3 {
		t.Fatalf("expected 3 atoms, got %d", len(seq.Atoms))
	}
	_, ok = seq.Atoms[2].(*ast.StreamArgAtom)
	if !ok {
		t.Fatalf("expected StreamArgAtom, got %T", seq.Atoms[2])
	}
}

func TestParseMultipleDecls(t *testing.T) {
	prog := mustParse(t, `x = 1 ; y = 2 ; f a = a`)
	if len(prog.Decls) != 3 {
		t.Fatalf("expected 3 decls, got %d", len(prog.Decls))
	}
}

func TestParseWhere(t *testing.T) {
	prog := mustParse(t, `f x = y where { y = x }`)
	def := expectDef(t, prog, 0)
	if len(def.WhereDefs) != 1 {
		t.Fatalf("expected 1 where def, got %d", len(def.WhereDefs))
	}
	if def.WhereDefs[0].Name != "y" {
		t.Fatalf("expected where def 'y', got %q", def.WhereDefs[0].Name)
	}
}

func TestParseConstructorPattern(t *testing.T) {
	prog := mustParse(t, `f = case x of { Just y -> y ; Nothing -> 0 }`)
	def := expectDef(t, prog, 0)
	caseExpr := def.Body.(*ast.Case)
	pc, ok := caseExpr.Alts[0].Pat.(*ast.PatCon)
	if !ok {
		t.Fatalf("expected PatCon, got %T", caseExpr.Alts[0].Pat)
	}
	if pc.Name != "Just" {
		t.Fatalf("expected 'Just', got %q", pc.Name)
	}
}

func TestParseListRange(t *testing.T) {
	prog := mustParse(t, "x = [1..10]")
	def := expectDef(t, prog, 0)
	lr, ok := def.Body.(*ast.ListRange)
	if !ok {
		t.Fatalf("expected ListRange, got %T", def.Body)
	}
	if lr.To == nil {
		t.Fatal("expected To expr")
	}
}

func TestParseListRangeInfinite(t *testing.T) {
	prog := mustParse(t, "x = [1..]")
	def := expectDef(t, prog, 0)
	lr, ok := def.Body.(*ast.ListRange)
	if !ok {
		t.Fatalf("expected ListRange, got %T", def.Body)
	}
	if lr.To != nil {
		t.Fatal("expected infinite range (To == nil)")
	}
}

func TestParseError(t *testing.T) {
	_, err := Parse("test", []byte(") broken"))
	if err == nil {
		t.Fatal("expected parse error")
	}
}
