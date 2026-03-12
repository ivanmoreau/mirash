package parser

import (
	"fmt"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

const appPrec = 100 // function application precedence (highest)

// PrattParser resolves a flat ExprAtomSeq into a proper expression tree.
type PrattParser struct {
	atoms  []ast.ExprAtom
	pos    int
	fixity *FixityTable
	stops  map[string]bool // parts that should stop expression parsing (for mixfix)
}

// Resolve resolves an ExprAtomSeq using the fixity table.
func Resolve(seq *ast.ExprAtomSeq, fixity *FixityTable) (ast.Expr, error) {
	p := &PrattParser{atoms: seq.Atoms, fixity: fixity}
	expr, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.atoms) {
		return nil, fmt.Errorf("unexpected token at position %d: %v", p.pos, p.atoms[p.pos])
	}
	return expr, nil
}

func (p *PrattParser) peek() ast.ExprAtom {
	if p.pos >= len(p.atoms) {
		return nil
	}
	return p.atoms[p.pos]
}

func (p *PrattParser) advance() ast.ExprAtom {
	atom := p.atoms[p.pos]
	p.pos++
	return atom
}

// isStopPart checks if the next atom is a stop part for the current mixfix context.
func (p *PrattParser) isStopPart(atom ast.ExprAtom) bool {
	if p.stops == nil {
		return false
	}
	if name, ok := atomPartName(atom); ok {
		return p.stops[name]
	}
	return false
}

// atomPartName extracts the operator-part name from an atom, if any.
func atomPartName(atom ast.ExprAtom) (string, bool) {
	switch a := atom.(type) {
	case *ast.NamePartAtom:
		return a.Part, true
	case *ast.AtomExpr:
		if v, ok := a.Expr.(*ast.Var); ok {
			return v.Name, true
		}
	}
	return "", false
}

// parseExpr is the main Pratt parsing loop.
func (p *PrattParser) parseExpr(minPrec int) (ast.Expr, error) {
	left, err := p.parsePrefix()
	if err != nil {
		return nil, err
	}

	for {
		next := p.peek()
		if next == nil {
			break
		}

		// Stop at mixfix delimiter parts
		if p.isStopPart(next) {
			break
		}

		// Check for infix/postfix operator (by name part)
		if part, ok := atomPartName(next); ok {
			entries := p.fixity.LookupInfix(part)
			if len(entries) > 0 {
				entry := p.bestMatch(entries, minPrec)
				if entry != nil {
					resolved, err := p.parseInfixOp(left, entry)
					if err != nil {
						return nil, err
					}
					left = resolved
					continue
				}
			}
			// If it's a symbol NamePartAtom that's not a recognized operator, stop
			if _, isNP := next.(*ast.NamePartAtom); isNP {
				break
			}
		}

		// Check for stream arg
		if _, ok := next.(*ast.StreamArgAtom); ok {
			if minPrec > appPrec {
				break
			}
			sa := p.advance().(*ast.StreamArgAtom)
			resolved, err := resolveNested(sa.Arg, p.fixity)
			if err != nil {
				return nil, err
			}
			left = &ast.App{
				Position: left.Pos(),
				Func:     left,
				Arg:      &ast.StreamArg{Position: sa.Position, Arg: resolved},
			}
			continue
		}

		// Otherwise, it's function application (juxtaposition)
		if minPrec > appPrec {
			break
		}
		arg, err := p.parseAtom()
		if err != nil {
			break // no more arguments
		}
		left = &ast.App{Position: left.Pos(), Func: left, Arg: arg}
	}

	return left, nil
}

// parsePrefix handles prefix operators and atoms at the start of an expression.
func (p *PrattParser) parsePrefix() (ast.Expr, error) {
	next := p.peek()
	if next == nil {
		return nil, fmt.Errorf("unexpected end of expression")
	}

	// Check for prefix/closed operator
	if part, ok := atomPartName(next); ok {
		entries := p.fixity.LookupPrefix(part)
		if len(entries) > 0 {
			return p.parsePrefixOp(entries)
		}
	}

	// If it's a pure NamePartAtom with no matching operator, error
	if np, ok := next.(*ast.NamePartAtom); ok {
		return nil, fmt.Errorf("unexpected operator part %q at %v", np.Part, np.Pos())
	}

	return p.parseAtom()
}

// parseAtom parses a single atom expression.
func (p *PrattParser) parseAtom() (ast.Expr, error) {
	next := p.peek()
	if next == nil {
		return nil, fmt.Errorf("unexpected end of expression")
	}

	switch a := next.(type) {
	case *ast.AtomExpr:
		p.advance()
		return resolveNested(a.Expr, p.fixity)
	case *ast.StreamArgAtom:
		p.advance()
		resolved, err := resolveNested(a.Arg, p.fixity)
		if err != nil {
			return nil, err
		}
		return &ast.StreamArg{Position: a.Position, Arg: resolved}, nil
	default:
		return nil, fmt.Errorf("expected atom, got %T at %v", next, next.Pos())
	}
}

// parsePrefixOp handles a prefix or closed mixfix operator.
func (p *PrattParser) parsePrefixOp(entries []FixityEntry) (ast.Expr, error) {
	for _, entry := range sortByLength(entries) {
		if result, err := p.tryMixfix(&entry); err == nil {
			return result, nil
		}
	}
	return nil, fmt.Errorf("no matching prefix operator at %v", p.peek().Pos())
}

// parseInfixOp handles an infix operator (pattern starts with hole).
func (p *PrattParser) parseInfixOp(left ast.Expr, entry *FixityEntry) (ast.Expr, error) {
	pat := entry.Pattern
	pieces := pat.Pieces

	// First piece is a hole (already filled by 'left')
	args := []ast.Expr{left}

	// Collect the remaining non-hole parts as stop words for sub-expressions
	remainingParts := collectParts(pieces[1:])

	for i := 1; i < len(pieces); i++ {
		piece := pieces[i]
		if piece.IsHole {
			nextPrec := entry.Prec
			if entry.Assoc == ast.InfixL {
				nextPrec = entry.Prec + 1
			}
			// Set stop parts for this hole (parts that follow it)
			futureParts := collectParts(pieces[i+1:])
			arg, err := p.withStops(futureParts, func() (ast.Expr, error) {
				return p.parseExpr(nextPrec)
			})
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
		} else {
			if !p.matchPart(piece.Part) {
				return nil, fmt.Errorf("expected %q in operator %s", piece.Part, pat.Raw)
			}
			// Remove this part from remaining
			delete(remainingParts, piece.Part)
		}
	}

	result := ast.Expr(&ast.Var{Position: left.Pos(), Name: pat.Raw})
	for _, arg := range args {
		result = &ast.App{Position: left.Pos(), Func: result, Arg: arg}
	}
	return result, nil
}

// tryMixfix tries to match a complete mixfix pattern starting from current position.
func (p *PrattParser) tryMixfix(entry *FixityEntry) (ast.Expr, error) {
	save := p.pos
	pat := entry.Pattern
	var args []ast.Expr

	for i, piece := range pat.Pieces {
		if piece.IsHole {
			// Set stop parts: all non-hole parts that come after this hole
			futureParts := collectParts(pat.Pieces[i+1:])
			arg, err := p.withStops(futureParts, func() (ast.Expr, error) {
				return p.parseExpr(entry.Prec + 1)
			})
			if err != nil {
				p.pos = save
				return nil, err
			}
			args = append(args, arg)
		} else {
			if !p.matchPart(piece.Part) {
				p.pos = save
				return nil, fmt.Errorf("expected %q", piece.Part)
			}
		}
	}

	startPos := p.atoms[save].Pos()
	result := ast.Expr(&ast.Var{Position: startPos, Name: pat.Raw})
	for _, arg := range args {
		result = &ast.App{Position: startPos, Func: result, Arg: arg}
	}
	return result, nil
}

// withStops runs a parsing function with additional stop parts.
func (p *PrattParser) withStops(parts map[string]bool, fn func() (ast.Expr, error)) (ast.Expr, error) {
	if len(parts) == 0 {
		return fn()
	}
	oldStops := p.stops
	newStops := make(map[string]bool)
	for k, v := range oldStops {
		newStops[k] = v
	}
	for k, v := range parts {
		newStops[k] = v
	}
	p.stops = newStops
	result, err := fn()
	p.stops = oldStops
	return result, err
}

// collectParts extracts all non-hole part names from a slice of pieces.
func collectParts(pieces []MixfixPiece) map[string]bool {
	parts := make(map[string]bool)
	for _, p := range pieces {
		if !p.IsHole {
			parts[p.Part] = true
		}
	}
	return parts
}

// matchPart checks if the next atom matches the given operator part, and advances.
func (p *PrattParser) matchPart(part string) bool {
	next := p.peek()
	if next == nil {
		return false
	}
	if name, ok := atomPartName(next); ok && name == part {
		p.advance()
		return true
	}
	return false
}

// bestMatch finds the best matching infix entry at or above minPrec.
func (p *PrattParser) bestMatch(entries []FixityEntry, minPrec int) *FixityEntry {
	for i := range entries {
		if entries[i].Prec >= minPrec {
			return &entries[i]
		}
	}
	return nil
}

// sortByLength sorts entries by number of pieces (longest first) for greedy matching.
func sortByLength(entries []FixityEntry) []FixityEntry {
	sorted := make([]FixityEntry, len(entries))
	copy(sorted, entries)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && len(sorted[j].Pattern.Pieces) > len(sorted[j-1].Pattern.Pieces); j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	return sorted
}

// resolveNested resolves any unresolved expressions nested inside an atom.
func resolveNested(expr ast.Expr, fixity *FixityTable) (ast.Expr, error) {
	return resolveExpr(expr, fixity)
}
