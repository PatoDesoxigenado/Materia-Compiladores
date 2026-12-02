package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/PatoDesoxigenado/Materia-Compiladores/unidade2-ponto-extra/internal/lexer"
	"github.com/PatoDesoxigenado/Materia-Compiladores/unidade2-ponto-extra/internal/parser"
)

func main() {
	mode := flag.String("mode", "all", "Modo de execução: lexica | sintatica | tabela-ll1 | all")
	input := flag.String("input", "", "Cadeia customizada para validar (usada nos modos lexica ou sintatica)")
	trace := flag.Bool("trace", false, "Exibe os passos da derivação no modo sintatica")
	flag.Parse()

	switch *mode {
	case "lexica":
		runLexica(*input)
	case "tabela-ll1":
		runTabelaLL1()
	case "sintatica":
		runSintatica(*input, *trace)
	case "all":
		runLexica("")
		fmt.Println()
		runTabelaLL1()
		fmt.Println()
		runSintatica("", *trace)
	default:
		fmt.Fprintf(os.Stderr, "modo inválido %q: use lexica, sintatica, tabela-ll1 ou all\n", *mode)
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

	samples := []string{
		"ALVES FILHO, S.",
		"SOUZA, J. da S e.",
		"ALVES FILHO, S. et al.",
		"SILVA, A. B. COSTA NETA, M. C.",
		"S, J. M.",
		"Silva, j.",
		"ALVES FILHO S. et al.",
		"SILVA, J. SOUZA, M. et al.",
	}
	for _, s := range samples {
		printLexerResult(lexer.Validate(s))
	}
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
