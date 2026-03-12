// Package ast defines the abstract syntax tree for Mirash.
package ast

// Position represents a source location.
type Position struct {
	File   string
	Line   int
	Col    int
	Offset int
}

// Node is the interface implemented by all AST nodes.
type Node interface {
	Pos() Position
}

// ---------- Expressions ----------

type Expr interface {
	Node
	exprNode()
}

// Lit represents a literal value (number or string).
type Lit struct {
	Position Position
	Value    any // float64 or string
}

// Var represents a variable reference.
type Var struct {
	Position Position
	Name     string
}

// App represents function application (always binary/curried).
type App struct {
	Position Position
	Func     Expr
	Arg      Expr
}

// Lam represents a lambda expression: \pat -> body
type Lam struct {
	Position Position
	Param    Pat
	Body     Expr
}

// Let represents let { defs } in body
type Let struct {
	Position Position
	Defs     []Def
	Body     Expr
}

// Case represents case expr of { alts }
type Case struct {
	Position Position
	Scrutinee Expr
	Alts      []Alt
}

// Alt is a case alternative: pattern -> expr, or pattern | guard -> expr
type Alt struct {
	Position Position
	Pat      Pat
	Guards   []Guard // empty means unguarded
	Body     Expr    // used when unguarded
}

// Guard is a guarded expression: | cond -> body
type Guard struct {
	Cond Expr
	Body Expr
}

// Con represents a constructor expression.
type Con struct {
	Position Position
	Name     string
	Args     []Expr
}

// RecordLit represents { field = expr, ... }
type RecordLit struct {
	Position Position
	Fields   []FieldAssign
}

// FieldAssign is a field = expr in a record literal.
type FieldAssign struct {
	Name string
	Val  Expr
}

// ListLit represents [e1, e2, ...]
type ListLit struct {
	Position Position
	Elems    []Expr
}

// ListRange represents [from..to] or [from..]
type ListRange struct {
	Position Position
	From     Expr
	To       Expr // nil for infinite range
}

// ListComp represents [expr | qualifiers]
type ListComp struct {
	Position Position
	Body     Expr
	Quals    []Qual
}

// Qual is a qualifier in a list comprehension.
type Qual struct {
	Pat  Pat  // nil for filter (expr-only)
	Expr Expr // generator expr or filter condition
}

// DoExpr represents do { stmts }
type DoExpr struct {
	Position Position
	Stmts    []DoStmt
}

// DoStmt is a statement in do notation.
type DoStmt struct {
	Position Position
	Pat      Pat  // nil for bare expression
	Expr     Expr
	Defs     []Def // non-nil for let statements
}

// StreamArg represents @expr
type StreamArg struct {
	Position Position
	Arg      Expr
}

// ExprAtomSeq is a flat sequence of expr-atoms, pre-Pratt resolution.
type ExprAtomSeq struct {
	Position Position
	Atoms    []ExprAtom
}

// ExprAtom is an element of an expr-atom sequence.
type ExprAtom interface {
	Node
	exprAtomNode()
}

// AtomExpr wraps a full expression as an atom (literal, var, parens, etc.)
type AtomExpr struct {
	Position Position
	Expr     Expr
}

// NamePartAtom is an operator name-part chunk.
type NamePartAtom struct {
	Position Position
	Part     string
}

// StreamArgAtom is @atom in an expr-atom sequence.
type StreamArgAtom struct {
	Position Position
	Arg      Expr
}

// ---------- Patterns ----------

type Pat interface {
	Node
	patNode()
}

// PatWild is the _ wildcard pattern.
type PatWild struct{ Position Position }

// PatVar binds a variable.
type PatVar struct {
	Position Position
	Name     string
}

// PatAs is name@pat.
type PatAs struct {
	Position Position
	Name     string
	Pat      Pat
}

// PatCon matches a constructor with sub-patterns.
type PatCon struct {
	Position Position
	Name     string
	Args     []Pat
}

// PatLit matches a literal value.
type PatLit struct {
	Position Position
	Value    any // float64 or string
}

// PatList matches [p1, p2, ...].
type PatList struct {
	Position Position
	Elems    []Pat
}

// ---------- Declarations ----------

// Def is a function/value definition: name pats rhs where?
type Def struct {
	Position    Position
	Name        string
	Params      []Pat
	Body        Expr    // used for unguarded rhs (= expr)
	Guards      []Guard // used for guarded rhs (| cond = expr)
	WhereDefs   []Def
}

// DataDecl: data Con1 _ _ | Con2 { fields }
type DataDecl struct {
	Position     Position
	Constructors []DataCon
}

// DataCon is a data constructor.
type DataCon struct {
	Position Position
	Name     string
	Arity    int      // for positional constructors (number of _)
	Fields   []string // for record constructors (field names)
}

// ClassDecl: class name arity
type ClassDecl struct {
	Position Position
	Name     string
	Arity    int
}

// InstanceDecl: instance name tag where { defs }
type InstanceDecl struct {
	Position    Position
	ClassName   string
	DispatchTag string
	Defs        []Def
}

// FixityDecl: infixl 6 _+_ _-_
type FixityDecl struct {
	Position    Position
	Fixity      Fixity
	Precedence  int
	Operators   []string
}

// Fixity represents operator associativity/position.
type Fixity int

const (
	InfixL Fixity = iota
	InfixR
	InfixN
	Prefix
	Postfix
)

// ImportDecl: import Module.Path (items) / as Alias / qualified
type ImportDecl struct {
	Position  Position
	Path      []string // e.g. ["Core", "B", "Component"]
	Qualified bool
	Alias     string   // empty if no alias
	Items     []string // empty means import all (non-qualified) or none listed
}

// ModuleDecl: module Path (exports)
type ModuleDecl struct {
	Position Position
	Path     []string
	Exports  []string // empty means export all
}

// TopExpr is a bare top-level expression (evaluated for side effects).
type TopExpr struct {
	Position Position
	Expr     Expr
}

// ---------- Top-level ----------

// TopDecl wraps any top-level declaration.
type TopDecl struct {
	Node // one of: ModuleDecl, ImportDecl, FixityDecl, DataDecl, ClassDecl, InstanceDecl, Def, TopExpr
}

// Program is a complete Mirash source file.
type Program struct {
	Decls []TopDecl
}

// ---------- Node interface implementations ----------

func (n *Lit) Pos() Position          { return n.Position }
func (n *Var) Pos() Position          { return n.Position }
func (n *App) Pos() Position          { return n.Position }
func (n *Lam) Pos() Position          { return n.Position }
func (n *Let) Pos() Position          { return n.Position }
func (n *Case) Pos() Position         { return n.Position }
func (n *Con) Pos() Position          { return n.Position }
func (n *RecordLit) Pos() Position    { return n.Position }
func (n *ListLit) Pos() Position      { return n.Position }
func (n *ListRange) Pos() Position    { return n.Position }
func (n *ListComp) Pos() Position     { return n.Position }
func (n *DoExpr) Pos() Position       { return n.Position }
func (n *StreamArg) Pos() Position    { return n.Position }
func (n *ExprAtomSeq) Pos() Position  { return n.Position }
func (n *AtomExpr) Pos() Position     { return n.Position }
func (n *NamePartAtom) Pos() Position { return n.Position }
func (n *StreamArgAtom) Pos() Position { return n.Position }

func (n *PatWild) Pos() Position { return n.Position }
func (n *PatVar) Pos() Position  { return n.Position }
func (n *PatAs) Pos() Position   { return n.Position }
func (n *PatCon) Pos() Position  { return n.Position }
func (n *PatLit) Pos() Position  { return n.Position }
func (n *PatList) Pos() Position { return n.Position }

func (n *Def) Pos() Position          { return n.Position }
func (n *DataDecl) Pos() Position     { return n.Position }
func (n *ClassDecl) Pos() Position    { return n.Position }
func (n *InstanceDecl) Pos() Position { return n.Position }
func (n *FixityDecl) Pos() Position   { return n.Position }
func (n *ImportDecl) Pos() Position   { return n.Position }
func (n *ModuleDecl) Pos() Position   { return n.Position }
func (n *TopExpr) Pos() Position      { return n.Position }

// Expr markers
func (*Lit) exprNode()         {}
func (*Var) exprNode()         {}
func (*App) exprNode()         {}
func (*Lam) exprNode()         {}
func (*Let) exprNode()         {}
func (*Case) exprNode()        {}
func (*Con) exprNode()         {}
func (*RecordLit) exprNode()   {}
func (*ListLit) exprNode()     {}
func (*ListRange) exprNode()   {}
func (*ListComp) exprNode()    {}
func (*DoExpr) exprNode()      {}
func (*StreamArg) exprNode()   {}
func (*ExprAtomSeq) exprNode() {}

// ExprAtom markers
func (*AtomExpr) exprAtomNode()      {}
func (*NamePartAtom) exprAtomNode()  {}
func (*StreamArgAtom) exprAtomNode() {}

// Pat markers
func (*PatWild) patNode() {}
func (*PatVar) patNode()  {}
func (*PatAs) patNode()   {}
func (*PatCon) patNode()  {}
func (*PatLit) patNode()  {}
func (*PatList) patNode() {}
