package parser

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// padRight preenche com espaços à direita contando runas (λ, ' ocupam 1 coluna).
func padRight(s string, width int) string {
	if n := utf8.RuneCountInString(s); n < width {
		return s + strings.Repeat(" ", width-n)
	}
	return s
}

// FormatTraceText gera o traço em tabela de texto para o terminal:
// Passo | Pilha (topo à esquerda) | Entrada restante | Ação.
func FormatTraceText(res TraceResult) string {
	var b strings.Builder

	headers := [4]string{"Passo", "Pilha (topo à esquerda)", "Entrada restante", "Ação / Produção"}
	rows := make([][4]string, len(res.Steps))
	widths := [4]int{}
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for i, s := range res.Steps {
		rows[i] = [4]string{fmt.Sprintf("%02d", s.Number), s.StackString(), s.Input, s.Action()}
		for c := 0; c < 3; c++ { // a última coluna não precisa de largura fixa
			if n := utf8.RuneCountInString(rows[i][c]); n > widths[c] {
				widths[c] = n
			}
		}
	}

	line := func(cols [4]string) {
		fmt.Fprintf(&b, "  %s | %s | %s | %s\n",
			padRight(cols[0], widths[0]), padRight(cols[1], widths[1]),
			padRight(cols[2], widths[2]), cols[3])
	}
	line(headers)
	fmt.Fprintf(&b, "  %s\n", strings.Repeat("-", widths[0]+widths[1]+widths[2]+len(headers[3])+9))
	for _, r := range rows {
		line(r)
	}

	if res.Accepted {
		fmt.Fprintf(&b, "\n  Resultado: ACEITA em %d passos.\n", len(res.Steps))
		return b.String()
	}
	fmt.Fprintf(&b, "\n  Resultado: REJEITADA — %s\n", res.Message)
	if res.ErrorPos > 0 {
		fmt.Fprintf(&b, "  %s\n", res.Cleaned)
		fmt.Fprintf(&b, "  %s^ posição %d\n", strings.Repeat(" ", res.ErrorPos-1), res.ErrorPos)
	}
	return b.String()
}

// markdownAction formata a coluna de ação exatamente como na resolução teórica
// (unidade2-teorica/02-analise-sintatica-ll1.md, Questão 4).
func markdownAction(s TraceStep, res TraceResult) string {
	switch s.Kind {
	case TraceExpand:
		return fmt.Sprintf("Aplicar `%s`", s.Production.String())
	case TraceMatch:
		return fmt.Sprintf("Consome `%s`", s.Lookahead)
	case TraceAccept:
		return "**ACEITA**"
	default:
		if s.Lookahead == EOF {
			return fmt.Sprintf("**ERRO SINTÁTICO na posição %d (fim da entrada):** %s", res.ErrorPos, s.Message)
		}
		return fmt.Sprintf("**ERRO SINTÁTICO no %dº caractere:** %s", res.ErrorPos, s.Message)
	}
}

// FormatTraceMarkdownTable gera apenas a tabela Markdown do traço, no mesmo
// formato usado em 02-analise-sintatica-ll1.md.
func FormatTraceMarkdownTable(res TraceResult) string {
	var b strings.Builder
	b.WriteString("| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |\n")
	b.WriteString("| :---: | :--- | :--- | :--- |\n")
	for _, s := range res.Steps {
		fmt.Fprintf(&b, "| %02d | `%s` | `%s` | %s |\n",
			s.Number, s.StackString(), s.Input, markdownAction(s, res))
	}
	return b.String()
}

// FormatExampleMarkdown gera a seção Markdown completa de um exemplo
// (título, descrição, tabela do traço e conclusão).
func FormatExampleMarkdown(n int, ex Example, res TraceResult) string {
	var b strings.Builder
	veredito := "Aceita"
	if !ex.Valid {
		veredito = "Rejeitada"
	}
	fmt.Fprintf(&b, "### Exemplo %02d — %s: `%s` (%d caracteres)\n\n", n, veredito, ex.Input, utf8.RuneCountInString(res.Cleaned))
	fmt.Fprintf(&b, "%s\n\n", ex.Description)
	b.WriteString(FormatTraceMarkdownTable(res))
	b.WriteString("\n")
	if res.Accepted {
		fmt.Fprintf(&b, "**Conclusão:** cadeia aceita em %d passos.\n", len(res.Steps))
	} else if res.Found == EOF {
		fmt.Fprintf(&b, "**Conclusão:** cadeia rejeitada na posição %d (fim da entrada); a tabela esperava %s.\n",
			res.ErrorPos, joinOr(res.Expected))
	} else {
		fmt.Fprintf(&b, "**Conclusão:** cadeia rejeitada no %dº caractere (`%s`); a tabela esperava %s.\n",
			res.ErrorPos, res.Found, joinOr(res.Expected))
	}
	return b.String()
}
