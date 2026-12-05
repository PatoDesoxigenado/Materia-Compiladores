package parser

import (
	"fmt"
	"strings"
)

// Example é uma cadeia de demonstração do parser, com o resultado esperado.
type Example struct {
	Input       string
	Valid       bool
	ErrorPos    int // Posição 1-based esperada do erro (0 se Valid)
	Description string
}

// DefaultExamples retorna o catálogo de exemplos de execução do parser:
// os dois exigidos pelo enunciado (Questão 4) e casos adicionais que, juntos,
// exercitam as 10 produções da gramática (ver ProductionCoverage) e os
// principais tipos de erro.
func DefaultExamples() []Example {
	return []Example{
		// ---- Válidas ----
		{
			Input: "a[c:c][c]", Valid: true,
			Description: "Cadeia aceita exigida pelo enunciado (≥ 8 caracteres): duas listas `[...]`, a primeira com `c : c`.",
		},
		{
			Input: "a[a[c]][:c]", Valid: true,
			Description: "Aninhamento via `A -> S` e uso de `C -> λ` antes de `:` (lado esquerdo do `:` vazio).",
		},
		{
			Input: "a[]", Valid: true,
			Description: "Menor cadeia da linguagem: `A -> B -> C B'` derivando apenas λ.",
		},
		{
			Input: "a[:][c:]", Valid: true,
			Description: "`C -> λ` nos dois lados do `:` (primeira lista) e à direita do `:` (segunda lista).",
		},
		// ---- Inválidas ----
		{
			Input: "a[c:c:c]", Valid: false, ErrorPos: 6,
			Description: "Cadeia rejeitada exigida pelo enunciado (≥ 8 caracteres): erro no 6º caractere, pois `B` admite no máximo um `:`.",
		},
		{
			Input: "[c:c][c]", Valid: false, ErrorPos: 1,
			Description: "Não começa com `a`: a linha de `S` não tem produção para `[` (célula vazia).",
		},
		{
			Input: "a[c:c", Valid: false, ErrorPos: 6,
			Description: "Entrada termina antes do `]` de fechamento: o topo `]` encontra `$`.",
		},
		{
			Input: "a[c]c", Valid: false, ErrorPos: 5,
			Description: "Símbolo extra após a lista: `M[S', c]` é uma célula vazia (só `[`, `]` ou `$` podem seguir).",
		},
		{
			Input: "a[cc]", Valid: false, ErrorPos: 4,
			Description: "Dois `c` seguidos: após `C -> c`, `M[B', c]` é uma célula vazia.",
		},
		{
			Input: "a[x]", Valid: false, ErrorPos: 3,
			Description: "Símbolo fora do alfabeto da gramática: `M[A, x]` não existe.",
		},
	}
}

// ProductionUse indica em quais exemplos (índices 1-based do catálogo) uma
// produção da gramática é aplicada pelo parser.
type ProductionUse struct {
	Production Production
	Examples   []int
}

// ProductionCoverage executa o parser preditivo sobre cada exemplo e devolve,
// para cada produção da gramática (na ordem de g.Productions), os exemplos em
// que ela foi aplicada. Produções aplicadas antes de um erro também contam.
func ProductionCoverage(g Grammar, examples []Example) []ProductionUse {
	analysis := AnalyzeLL1(g)
	uses := make([]ProductionUse, len(g.Productions))
	index := make(map[string]int, len(g.Productions))
	for i, p := range g.Productions {
		uses[i].Production = p
		index[p.String()] = i
	}
	for n, ex := range examples {
		seen := make(map[int]bool)
		for _, step := range ParseTraceWith(analysis, ex.Input).Steps {
			if step.Kind != TraceExpand {
				continue
			}
			if i, ok := index[step.Production.String()]; ok && !seen[i] {
				seen[i] = true
				uses[i].Examples = append(uses[i].Examples, n+1)
			}
		}
	}
	return uses
}

// UncoveredProductions lista as produções que nenhum exemplo aplica.
func UncoveredProductions(uses []ProductionUse) []Production {
	var out []Production
	for _, u := range uses {
		if len(u.Examples) == 0 {
			out = append(out, u.Production)
		}
	}
	return out
}

func joinIndexes(idx []int) string {
	parts := make([]string, len(idx))
	for i, n := range idx {
		parts[i] = fmt.Sprintf("%02d", n)
	}
	return strings.Join(parts, ", ")
}

// FormatCoverageText formata a cobertura das produções para o terminal.
func FormatCoverageText(uses []ProductionUse) string {
	rows := make([][]string, len(uses))
	for i, u := range uses {
		rows[i] = []string{u.Production.String(), joinIndexes(u.Examples)}
	}
	var b strings.Builder
	b.WriteString(formatTextTable([]string{"Produção", "Exemplos que a aplicam"}, rows))
	fmt.Fprintf(&b, "\n  Cobertura: %d/%d produções exercitadas.\n", len(uses)-len(UncoveredProductions(uses)), len(uses))
	return b.String()
}

// FormatCoverageMarkdown formata a cobertura das produções como tabela Markdown.
func FormatCoverageMarkdown(uses []ProductionUse) string {
	var b strings.Builder
	b.WriteString("| Produção | Exemplos que a aplicam |\n| :--- | :--- |\n")
	for _, u := range uses {
		fmt.Fprintf(&b, "| `%s` | %s |\n", u.Production.String(), joinIndexes(u.Examples))
	}
	return b.String()
}
