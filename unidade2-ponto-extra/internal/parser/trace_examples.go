package parser

// Example é uma cadeia de demonstração do parser, com o resultado esperado.
type Example struct {
	Input       string
	Valid       bool
	ErrorPos    int // Posição 1-based esperada do erro (0 se Valid)
	Description string
}

// DefaultExamples retorna o catálogo de exemplos de execução do parser:
// os dois exigidos pelo enunciado (Questão 4) e casos adicionais que cobrem
// produções λ, aninhamento (A -> S) e os principais tipos de erro.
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
