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

// formatTextTable renderiza uma tabela de texto indentada para o terminal.
// Todas as colunas, exceto a última, têm largura fixa (a maior célula).
func formatTextTable(headers []string, rows [][]string) string {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, r := range rows {
		for c := 0; c < len(headers)-1; c++ {
			if n := utf8.RuneCountInString(r[c]); n > widths[c] {
				widths[c] = n
			}
		}
	}

	var b strings.Builder
	line := func(cols []string) {
		b.WriteString(" ")
		for c, cell := range cols {
			if c < len(cols)-1 {
				b.WriteString(" " + padRight(cell, widths[c]) + " |")
			} else {
				b.WriteString(" " + cell + "\n")
			}
		}
	}
	line(headers)
	total := 0
	for c := 0; c < len(headers)-1; c++ {
		total += widths[c] + 3
	}
	total += utf8.RuneCountInString(headers[len(headers)-1]) + 1
	fmt.Fprintf(&b, "  %s\n", strings.Repeat("-", total))
	for _, r := range rows {
		line(r)
	}
	return b.String()
}

// FormatTraceText gera o traço da pilha em tabela de texto para o terminal:
// Passo | Pilha (topo à esquerda) | Entrada restante | Ação.
func FormatTraceText(res TraceResult) string {
	var b strings.Builder

	rows := make([][]string, len(res.Steps))
	for i, s := range res.Steps {
		rows[i] = []string{fmt.Sprintf("%02d", s.Number), s.StackString(), s.Input, s.Action()}
	}
	b.WriteString(formatTextTable(
		[]string{"Passo", "Pilha (topo à esquerda)", "Entrada restante", "Ação / Produção"}, rows))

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

// FormatTraceMarkdownTable gera apenas a tabela Markdown do traço da pilha, no
// mesmo formato usado em 02-analise-sintatica-ll1.md.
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

// exampleHeading gera o título Markdown de um exemplo.
func exampleHeading(n int, ex Example, accepted bool, cleaned string) string {
	veredito := "Aceita"
	if !accepted {
		veredito = "Rejeitada"
	}
	return fmt.Sprintf("### Exemplo %02d — %s: `%s` (%d caracteres)\n\n%s\n\n",
		n, veredito, ex.Input, utf8.RuneCountInString(cleaned), ex.Description)
}

// expectedPhrase formata a conclusão de erro compartilhada pelos dois traços.
func expectedPhrase(pos int, found string, expected []string) string {
	if found == EOF {
		return fmt.Sprintf("cadeia rejeitada na posição %d (fim da entrada); a tabela esperava %s.", pos, joinOr(expected))
	}
	return fmt.Sprintf("cadeia rejeitada no %dº caractere (`%s`); a tabela esperava %s.", pos, found, joinOr(expected))
}

// FormatExampleMarkdown gera a seção Markdown completa de um exemplo no traço
// da pilha (título, descrição, tabela do traço e conclusão).
func FormatExampleMarkdown(n int, ex Example, res TraceResult) string {
	var b strings.Builder
	b.WriteString(exampleHeading(n, ex, ex.Valid, res.Cleaned))
	b.WriteString(FormatTraceMarkdownTable(res))
	b.WriteString("\n")
	if res.Accepted {
		fmt.Fprintf(&b, "**Conclusão:** cadeia aceita em %d passos.\n", len(res.Steps))
	} else {
		fmt.Fprintf(&b, "**Conclusão:** %s\n", expectedPhrase(res.ErrorPos, res.Found, res.Expected))
	}
	return b.String()
}
