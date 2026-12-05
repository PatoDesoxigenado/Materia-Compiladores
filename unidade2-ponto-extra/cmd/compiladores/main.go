package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/PatoDesoxigenado/Materia-Compiladores/unidade2-ponto-extra/internal/lexer"
	"github.com/PatoDesoxigenado/Materia-Compiladores/unidade2-ponto-extra/internal/parser"
)

func main() {
	mode := flag.String("mode", "all", "Modo de execução: lexica | sintatica | tabela-ll1 | traco | cobertura | all")
	input := flag.String("input", "", "Cadeia customizada para validar (usada nos modos lexica, sintatica ou traco)")
	trace := flag.Bool("trace", false, "Exibe os passos (Passo | Regra | Lookahead | Restante | Ação) do descendente recursivo no modo sintatica")
	format := flag.String("format", "text", "Formato da saída dos modos traco e cobertura: text | markdown")
	engine := flag.String("engine", "pilha", "Traço do modo traco: pilha (tabela LL(1) com pilha) | recursivo (StepObserver do descendente recursivo)")
	flag.Parse()

	switch *mode {
	case "lexica":
		runLexica(*input)
	case "tabela-ll1":
		runTabelaLL1()
	case "sintatica":
		runSintatica(*input, *trace)
	case "traco", "cobertura":
		if *format != "text" && *format != "markdown" {
			fmt.Fprintf(os.Stderr, "formato inválido %q: use text ou markdown\n", *format)
			os.Exit(1)
		}
		if *engine != "pilha" && *engine != "recursivo" {
			fmt.Fprintf(os.Stderr, "engine inválido %q: use pilha ou recursivo\n", *engine)
			os.Exit(1)
		}
		if *mode == "cobertura" {
			runCobertura(*format)
		} else {
			runTraco(*input, *format, *engine)
		}
	case "all":
		runLexica("")
		fmt.Println()
		runTabelaLL1()
		fmt.Println()
		runSintatica("", *trace)
	default:
		fmt.Fprintf(os.Stderr, "modo inválido %q: use lexica, sintatica, tabela-ll1, traco, cobertura ou all\n", *mode)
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
	var res parser.ParseResult
	if showTrace {
		// Consumidor de StepObserver: Passo | Regra | Lookahead | Restante | Ação.
		tr := parser.TraceRecursive(input)
		fmt.Printf("\n--- Traço de %q ---\n", input)
		fmt.Print(tr.FormatText())
		fmt.Println()
		res = tr.Result
	} else {
		res = parser.Parse(input)
	}

	status := "REJEITADA"
	if res.Accepted {
		status = "ACEITA   "
	}
	fmt.Printf("[%s] %-15q (len=%d) -> %s\n", status, res.Input, len(res.Input), res.Message)
}

// runTraco imprime o traço passo a passo. Com -engine pilha (padrão), usa o
// parser preditivo com pilha explícita (Pilha | Entrada | Ação); com
// -engine recursivo, usa o consumidor de StepObserver do descendente recursivo
// (Passo | Regra | Lookahead | Restante | Ação). Sem -input, roda o catálogo de
// exemplos válidos e inválidos (incluindo os dois exigidos pelo enunciado).
func runTraco(customInput, format, engine string) {
	examples := parser.DefaultExamples()
	if customInput != "" {
		examples = []parser.Example{{Input: customInput, Description: "Cadeia informada via -input."}}
	}

	analysis := parser.AnalyzeLL1(parser.DefaultGrammar())
	if format == "text" {
		title := "TRAÇO DO PARSER LL(1) (PILHA)"
		if engine == "recursivo" {
			title = "TRAÇO DO DESCENDENTE RECURSIVO (STEPOBSERVER)"
		}
		fmt.Println("========================================")
		fmt.Println("PONTO EXTRA 2 — " + title)
		fmt.Println("========================================")
		if engine == "pilha" && !analysis.IsLL1 {
			fmt.Println("A gramática não é LL(1); traço indisponível.")
			return
		}
	}

	accepted := 0
	for i, ex := range examples {
		var (
			ok       bool
			markdown string
			text     string
			size     int
		)
		if engine == "recursivo" {
			tr := parser.TraceRecursive(ex.Input)
			ok, size = tr.Result.Accepted, len(tr.Events)
			markdown, text = tr.FormatExampleMarkdown(i+1, ex), tr.FormatText()
			if !ok {
				text += "\n  Resultado: REJEITADA — " + tr.Result.Message + "\n"
			} else {
				text += fmt.Sprintf("\n  Resultado: ACEITA em %d passos.\n", size)
			}
		} else {
			res := parser.ParseTraceWith(analysis, ex.Input)
			ok, size = res.Accepted, len(res.Steps)
			ex.Valid = ok // o resultado real do parser prevalece sobre o esperado
			markdown, text = parser.FormatExampleMarkdown(i+1, ex, res), parser.FormatTraceText(res)
		}
		if ok {
			accepted++
		}

		if format == "markdown" {
			if i > 0 {
				fmt.Println()
			}
			fmt.Print(markdown)
			continue
		}
		fmt.Printf("\n--- Exemplo %02d: %q (%d símbolos) ---\n", i+1, ex.Input, len([]rune(strings.ReplaceAll(ex.Input, " ", ""))))
		fmt.Printf("  %s\n\n", ex.Description)
		fmt.Print(text)
	}

	if format == "text" {
		fmt.Printf("\nResumo: %d aceita(s), %d rejeitada(s) de %d cadeia(s).\n",
			accepted, len(examples)-accepted, len(examples))
	}
}

// runCobertura mostra quais exemplos do catálogo aplicam cada produção.
func runCobertura(format string) {
	uses := parser.ProductionCoverage(parser.DefaultGrammar(), parser.DefaultExamples())
	if format == "markdown" {
		fmt.Print(parser.FormatCoverageMarkdown(uses))
		return
	}
	fmt.Println("========================================")
	fmt.Println("PONTO EXTRA 2 — COBERTURA DAS PRODUÇÕES")
	fmt.Println("========================================")
	fmt.Print(parser.FormatCoverageText(uses))
}
