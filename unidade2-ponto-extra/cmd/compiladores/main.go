package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/PatoDesoxigenado/Materia-Compiladores/unidade2-ponto-extra/internal/lexer"
	"github.com/PatoDesoxigenado/Materia-Compiladores/unidade2-ponto-extra/internal/parser"
)

func main() {
	mode := flag.String("mode", "all", "Modo de execução: lexica | sintatica | tabela-ll1 | traco | all")
	input := flag.String("input", "", "Cadeia customizada para validar (usada nos modos lexica, sintatica ou traco)")
	trace := flag.Bool("trace", false, "Exibe os passos da derivação no modo sintatica")
	format := flag.String("format", "text", "Formato da saída do modo traco: text | markdown")
	flag.Parse()

	switch *mode {
	case "lexica":
		runLexica(*input)
	case "tabela-ll1":
		runTabelaLL1()
	case "sintatica":
		runSintatica(*input, *trace)
	case "traco":
		if *format != "text" && *format != "markdown" {
			fmt.Fprintf(os.Stderr, "formato inválido %q: use text ou markdown\n", *format)
			os.Exit(1)
		}
		runTraco(*input, *format)
	case "all":
		runLexica("")
		fmt.Println()
		runTabelaLL1()
		fmt.Println()
		runSintatica("", *trace)
	default:
		fmt.Fprintf(os.Stderr, "modo inválido %q: use lexica, sintatica, tabela-ll1, traco ou all\n", *mode)
		os.Exit(1)
	}
}

func runLexica(customInput string) {
	fmt.Println("========================================")
	fmt.Println("PONTO EXTRA 1 — ANÁLISE LÉXICA (GO RE2)")
	fmt.Println("========================================")
	fmt.Println(lexer.FormatDefinitions())
	fmt.Printf("Regex final:\n%s\n\n", lexer.Pattern())

	if customInput != "" {
		printLexerResult(lexer.Validate(customInput))
		return
	}

	fmt.Print(lexer.FormatDefaultReport())
}

func printLexerResult(res lexer.Result) {
	status := "INVÁLIDA"
	if res.Valid {
		status = "VÁLIDA  "
	}
	fmt.Printf("[%s] %-35q -> %s\n", status, res.Input, res.Reason)
}

func runTabelaLL1() {
	fmt.Println("========================================")
	fmt.Println("PONTO EXTRA 2 — VALIDAÇÃO LL(1)")
	fmt.Println("========================================")
	analysis := parser.AnalyzeLL1(parser.DefaultGrammar())
	fmt.Print(analysis.FormatReport())
}

func runSintatica(customInput string, showTrace bool) {
	fmt.Println("========================================")
	fmt.Println("PONTO EXTRA 2 — PARSER DESCENDENTE LL(1)")
	fmt.Println("========================================")

	if customInput != "" {
		runSingleParse(customInput, showTrace)
		return
	}

	samples := []string{
		"a[c:c][c]",
		"a[c:c:c]",
	}
	for _, s := range samples {
		runSingleParse(s, showTrace)
	}
}

func runSingleParse(input string, showTrace bool) {
	var observer parser.StepObserver
	if showTrace {
		fmt.Printf("\n--- Traço de %q ---\n", input)
		observer = func(ev parser.StepEvent) {
			fmt.Printf("  #%02d | NT=%-2s | lookahead=%-2s | restante=%-14s | %s\n",
				ev.Index, ev.NonTerminal, ev.Lookahead, ev.Remaining, ev.Action)
		}
	}

	res := parser.ParseWithObserver(input, observer)
	status := "REJEITADA"
	if res.Accepted {
		status = "ACEITA   "
	}
	fmt.Printf("[%s] %-15q (len=%d) -> %s\n", status, res.Input, len(res.Input), res.Message)
}

// runTraco executa o parser preditivo LL(1) com pilha explícita e imprime o
// traço passo a passo (Pilha | Entrada | Ação). Sem -input, roda o catálogo de
// exemplos válidos e inválidos (incluindo os dois exigidos pelo enunciado).
func runTraco(customInput, format string) {
	examples := parser.DefaultExamples()
	if customInput != "" {
		examples = []parser.Example{{Input: customInput, Description: "Cadeia informada via -input."}}
	}

	analysis := parser.AnalyzeLL1(parser.DefaultGrammar())
	if format == "text" {
		fmt.Println("========================================")
		fmt.Println("PONTO EXTRA 2 — TRAÇO DO PARSER LL(1) (PILHA)")
		fmt.Println("========================================")
		if !analysis.IsLL1 {
			fmt.Println("A gramática não é LL(1); traço indisponível.")
			return
		}
	}

	accepted := 0
	for i, ex := range examples {
		res := parser.ParseTraceWith(analysis, ex.Input)
		if res.Accepted {
			accepted++
		}
		ex.Valid = res.Accepted // o resultado real do parser prevalece sobre o esperado
		if format == "markdown" {
			if i > 0 {
				fmt.Println()
			}
			fmt.Print(parser.FormatExampleMarkdown(i+1, ex, res))
			continue
		}
		fmt.Printf("\n--- Exemplo %02d: %q (%d símbolos) ---\n", i+1, ex.Input, len([]rune(res.Cleaned)))
		fmt.Printf("  %s\n\n", ex.Description)
		fmt.Print(parser.FormatTraceText(res))
	}

	if format == "text" {
		fmt.Printf("\nResumo: %d aceita(s), %d rejeitada(s) de %d cadeia(s).\n",
			accepted, len(examples)-accepted, len(examples))
	}
}
