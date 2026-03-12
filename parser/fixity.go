package parser

import (
	"strings"

	"github.com/ivanmolinarebolledo/mirash/ast"
)

// MixfixPiece is either a name part or a hole in a mixfix operator pattern.
type MixfixPiece struct {
	IsHole bool
	Part   string // non-empty when IsHole is false
}

// MixfixPattern is a parsed mixfix operator pattern.
// e.g. "if_then_else_" -> [Part("if"), Hole, Part("then"), Hole, Part("else"), Hole]
// e.g. "_+_" -> [Hole, Part("+"), Hole]
type MixfixPattern struct {
	Raw    string
	Pieces []MixfixPiece
}

// Holes returns the number of argument holes in the pattern.
func (m *MixfixPattern) Holes() int {
	n := 0
	for _, p := range m.Pieces {
		if p.IsHole {
			n++
		}
	}
	return n
}

// StartsWithHole returns true if the pattern begins with a hole (infix/postfix).
func (m *MixfixPattern) StartsWithHole() bool {
	return len(m.Pieces) > 0 && m.Pieces[0].IsHole
}

// EndsWithHole returns true if the pattern ends with a hole.
func (m *MixfixPattern) EndsWithHole() bool {
	return len(m.Pieces) > 0 && m.Pieces[len(m.Pieces)-1].IsHole
}

// FirstPart returns the first name part, or empty string if starts with hole.
func (m *MixfixPattern) FirstPart() string {
	for _, p := range m.Pieces {
		if !p.IsHole {
			return p.Part
		}
	}
	return ""
}

// Parts returns all name parts in order.
func (m *MixfixPattern) Parts() []string {
	var parts []string
	for _, p := range m.Pieces {
		if !p.IsHole {
			parts = append(parts, p.Part)
		}
	}
	return parts
}

// ParseMixfixPattern parses a mixfix operator string into a pattern.
func ParseMixfixPattern(op string) MixfixPattern {
	pat := MixfixPattern{Raw: op}

	if op == "_" {
		pat.Pieces = []MixfixPiece{{IsHole: true}}
		return pat
	}

	// Split by underscore, treating underscores as holes
	// Leading _ = starts with hole, trailing _ = ends with hole
	// Consecutive _ = multiple holes (unusual but possible)
	parts := strings.Split(op, "_")

	for i, part := range parts {
		if i > 0 {
			// There was a _ separator, so this is a hole
			pat.Pieces = append(pat.Pieces, MixfixPiece{IsHole: true})
		}
		if part != "" {
			pat.Pieces = append(pat.Pieces, MixfixPiece{Part: part})
		}
	}

	return pat
}

// FixityEntry stores fixity info for one operator.
type FixityEntry struct {
	Pattern MixfixPattern
	Prec    int
	Assoc   ast.Fixity
}

// FixityTable maps operator patterns to their fixity info.
type FixityTable struct {
	entries []FixityEntry
	// Index: first name-part -> entries that start with that part
	byFirstPart map[string][]int
	// Index: any name-part -> entries containing that part
	byAnyPart map[string][]int
}

// NewFixityTable creates an empty fixity table.
func NewFixityTable() *FixityTable {
	return &FixityTable{
		byFirstPart: make(map[string][]int),
		byAnyPart:   make(map[string][]int),
	}
}

// Register adds an operator to the fixity table.
func (ft *FixityTable) Register(op string, prec int, assoc ast.Fixity) {
	pat := ParseMixfixPattern(op)
	idx := len(ft.entries)
	ft.entries = append(ft.entries, FixityEntry{Pattern: pat, Prec: prec, Assoc: assoc})

	// Index by first non-hole part
	if first := pat.FirstPart(); first != "" {
		ft.byFirstPart[first] = append(ft.byFirstPart[first], idx)
	}

	// Index by all parts
	for _, part := range pat.Parts() {
		ft.byAnyPart[part] = append(ft.byAnyPart[part], idx)
	}
}

// LookupPrefix returns all entries where the pattern starts with the given name part
// (no leading hole) — these are prefix or closed operators.
func (ft *FixityTable) LookupPrefix(part string) []FixityEntry {
	var result []FixityEntry
	for _, idx := range ft.byFirstPart[part] {
		e := ft.entries[idx]
		if !e.Pattern.StartsWithHole() {
			result = append(result, e)
		}
	}
	return result
}

// LookupInfix returns all entries where the pattern starts with a hole
// and the first name part matches — these are infix/postfix operators.
func (ft *FixityTable) LookupInfix(part string) []FixityEntry {
	var result []FixityEntry
	for _, idx := range ft.byAnyPart[part] {
		e := ft.entries[idx]
		if e.Pattern.StartsWithHole() && e.Pattern.FirstPart() == part {
			result = append(result, e)
		}
	}
	return result
}
