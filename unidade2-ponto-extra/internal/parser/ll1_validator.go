package parser

import (
	"fmt"
	"sort"
	"strings"
)

// Conflict representa um conflito na célula M[NonTerminal, Terminal] da tabela LL(1).
type Conflict struct {
	NonTerminal string
	Terminal    string
	Productions []Production
}

// LL1Analysis agrupa os conjuntos NULLABLE, FIRST, FOLLOW e a tabela LL(1).
type LL1Analysis struct {
	Grammar   Grammar
	Nullable  map[string]bool
	First     map[string]map[string]bool
	Follow    map[string]map[string]bool
	Table     map[string]map[string][]Production
	Conflicts []Conflict
	IsLL1     bool
}

// AnalyzeLL1 calcula NULLABLE, FIRST, FOLLOW e constrói a tabela LL(1)
// usando algoritmo de ponto fixo, verificando se existem conflitos.
func AnalyzeLL1(g Grammar) LL1Analysis {
	nullable := computeNullable(g)
	first := computeFirst(g, nullable)
	follow := computeFollow(g, nullable, first)
	table, conflicts := buildLL1Table(g, nullable, first, follow)

	return LL1Analysis{
		Grammar:   g,
		Nullable:  nullable,
		First:     first,
		Follow:    follow,
		Table:     table,
		Conflicts: conflicts,
		IsLL1:     len(conflicts) == 0,
	}
}

func computeNullable(g Grammar) map[string]bool {
	nullable := make(map[string]bool, len(g.NonTerminals))
	for _, nt := range g.NonTerminals {
		nullable[nt] = false
	}

	changed := true
	for changed {
		changed = false
		for _, p := range g.Productions {
			if nullable[p.LHS] {
				continue
			}
			allNullable := true
			for _, sym := range p.RHS {
				if g.IsTerminal(sym) || !nullable[sym] {
					allNullable = false
					break
				}
			}
			if allNullable {
				nullable[p.LHS] = true
				changed = true
			}
		}
	}
	return nullable
}

func computeFirst(g Grammar, nullable map[string]bool) map[string]map[string]bool {
	first := make(map[string]map[string]bool, len(g.NonTerminals))
	for _, nt := range g.NonTerminals {
		first[nt] = make(map[string]bool)
		if nullable[nt] {
			first[nt][Epsilon] = true
		}
	}

	changed := true
	for changed {
		changed = false
		for _, p := range g.Productions {
			for _, sym := range p.RHS {
				if g.IsTerminal(sym) {
					if !first[p.LHS][sym] {
						first[p.LHS][sym] = true
						changed = true
					}
					break
				}
				for t := range first[sym] {
					if t == Epsilon {
						continue
					}
					if !first[p.LHS][t] {
						first[p.LHS][t] = true
						changed = true
					}
				}
				if !nullable[sym] {
					break
				}
			}
		}
	}
	return first
}

func computeFollow(g Grammar, nullable map[string]bool, first map[string]map[string]bool) map[string]map[string]bool {
	follow := make(map[string]map[string]bool, len(g.NonTerminals))
	for _, nt := range g.NonTerminals {
		follow[nt] = make(map[string]bool)
	}
	follow[g.Start][EOF] = true

	changed := true
	for changed {
		changed = false
		for _, p := range g.Productions {
			for i, sym := range p.RHS {
				if !g.IsNonTerminal(sym) {
					continue
				}
				beta := p.RHS[i+1:]
				betaFirst, betaNullable := firstOfSequence(g, beta, nullable, first)

				for t := range betaFirst {
					if !follow[sym][t] {
						follow[sym][t] = true
						changed = true
					}
				}
				if betaNullable {
					for t := range follow[p.LHS] {
						if !follow[sym][t] {
							follow[sym][t] = true
							changed = true
						}
					}
				}
			}
		}
	}
	return follow
}

func firstOfSequence(
	g Grammar,
	seq []string,
	nullable map[string]bool,
	first map[string]map[string]bool,
) (map[string]bool, bool) {
	result := make(map[string]bool)
	for _, sym := range seq {
		if g.IsTerminal(sym) {
			result[sym] = true
			return result, false
		}
		for t := range first[sym] {
			if t != Epsilon {
				result[t] = true
			}
		}
		if !nullable[sym] {
			return result, false
		}
	}
	return result, true
}

func buildLL1Table(
	g Grammar,
	nullable map[string]bool,
	first map[string]map[string]bool,
	follow map[string]map[string]bool,
) (map[string]map[string][]Production, []Conflict) {
	table := make(map[string]map[string][]Production, len(g.NonTerminals))
	for _, nt := range g.NonTerminals {
		table[nt] = make(map[string][]Production)
	}

	addEntry := func(nt, term string, p Production) {
		for _, existing := range table[nt][term] {
			if existing.String() == p.String() {
				return
			}
		}
		table[nt][term] = append(table[nt][term], p)
	}

	for _, p := range g.Productions {
		seqFirst, seqNullable := firstOfSequence(g, p.RHS, nullable, first)
		for t := range seqFirst {
			addEntry(p.LHS, t, p)
		}
		if seqNullable {
			for t := range follow[p.LHS] {
				addEntry(p.LHS, t, p)
			}
		}
	}

	columns := append(append([]string{}, g.Terminals...), EOF)
	var conflicts []Conflict
	for _, nt := range g.NonTerminals {
		for _, t := range columns {
			if len(table[nt][t]) > 1 {
				conflicts = append(conflicts, Conflict{
					NonTerminal: nt,
					Terminal:    t,
					Productions: table[nt][t],
				})
			}
		}
	}

	return table, conflicts
}

// SortedKeys retorna as chaves de um conjunto de símbolos em ordem determinística.
func SortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// FormatReport gera um relatório legível de NULLABLE, FIRST, FOLLOW e Tabela LL(1).
func (a LL1Analysis) FormatReport() string {
	var b strings.Builder

	b.WriteString("=== Conjuntos NULLABLE, FIRST e FOLLOW ===\n")
	for _, nt := range a.Grammar.NonTerminals {
		fmt.Fprintf(&b, "%-3s | NULLABLE=%-5t | FIRST={ %s } | FOLLOW={ %s }\n",
			nt,
			a.Nullable[nt],
			strings.Join(SortedKeys(a.First[nt]), ", "),
			strings.Join(SortedKeys(a.Follow[nt]), ", "),
		)
	}

	columns := append(append([]string{}, a.Grammar.Terminals...), EOF)
	b.WriteString("\n=== Tabela LL(1) ===\n")
	fmt.Fprintf(&b, "%-4s", "NT")
	for _, col := range columns {
		fmt.Fprintf(&b, " | %-16s", col)
	}
	b.WriteString("\n")
	b.WriteString(strings.Repeat("-", 4+len(columns)*19))
	b.WriteString("\n")

	for _, nt := range a.Grammar.NonTerminals {
		fmt.Fprintf(&b, "%-4s", nt)
		for _, col := range columns {
			prods := a.Table[nt][col]
			cell := "-"
			if len(prods) > 0 {
				parts := make([]string, len(prods))
				for i, p := range prods {
					parts[i] = p.String()
				}
				cell = strings.Join(parts, " / ")
			}
			fmt.Fprintf(&b, " | %-16s", cell)
		}
		b.WriteString("\n")
	}

	if a.IsLL1 {
		b.WriteString("\nResultado: A gramática É LL(1) (0 conflitos).\n")
	} else {
		fmt.Fprintf(&b, "\nResultado: A gramática NÃO é LL(1) (%d conflito(s)).\n", len(a.Conflicts))
	}

	return b.String()
}
