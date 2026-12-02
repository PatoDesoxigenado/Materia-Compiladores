package parser

import (
	"fmt"
	"strings"
)

const (
	// Epsilon representa a cadeia vazia (λ).
	Epsilon = "λ"
	// EOF representa o marcador de fim de entrada ($).
	EOF = "$"
)

// Production representa uma produção livre de contexto LHS -> RHS.
// Um slice RHS vazio representa a produção vazia (λ).
type Production struct {
	LHS string
	RHS []string
}

// String formata a produção no padrão "A -> α".
func (p Production) String() string {
	if len(p.RHS) == 0 {
		return fmt.Sprintf("%s -> %s", p.LHS, Epsilon)
	}
	return fmt.Sprintf("%s -> %s", p.LHS, strings.Join(p.RHS, " "))
}

// Grammar representa uma gramática livre de contexto.
type Grammar struct {
	Start        string
	NonTerminals []string
	Terminals    []string
	Productions  []Production
}

// IsNonTerminal informa se o símbolo pertence ao conjunto de não-terminais.
func (g Grammar) IsNonTerminal(sym string) bool {
	for _, nt := range g.NonTerminals {
		if nt == sym {
			return true
		}
	}
	return false
}

// IsTerminal informa se o símbolo pertence ao conjunto de terminais.
func (g Grammar) IsTerminal(sym string) bool {
	for _, t := range g.Terminals {
		if t == sym {
			return true
		}
	}
	return false
}

// DefaultGrammar retorna a gramática da 2ª unidade já transformada
// (sem recursão à esquerda em S e fatorada à esquerda em B).
//
// Gramática original:
//
//	S -> S [ A ] | a [ A ]
//	A -> B | S
//	B -> C : C | C
//	C -> c | λ
//
// Gramática transformada:
//
//	S  -> a [ A ] S'
//	S' -> [ A ] S' | λ
//	A  -> B | S
//	B  -> C B'
//	B' -> : C | λ
//	C  -> c | λ
func DefaultGrammar() Grammar {
	return Grammar{
		Start:        "S",
		NonTerminals: []string{"S", "S'", "A", "B", "B'", "C"},
		Terminals:    []string{"a", "c", "[", "]", ":"},
		Productions: []Production{
			{LHS: "S", RHS: []string{"a", "[", "A", "]", "S'"}},
			{LHS: "S'", RHS: []string{"[", "A", "]", "S'"}},
			{LHS: "S'", RHS: []string{}},
			{LHS: "A", RHS: []string{"B"}},
			{LHS: "A", RHS: []string{"S"}},
			{LHS: "B", RHS: []string{"C", "B'"}},
			{LHS: "B'", RHS: []string{":", "C"}},
			{LHS: "B'", RHS: []string{}},
			{LHS: "C", RHS: []string{"c"}},
			{LHS: "C", RHS: []string{}},
		},
	}
}
