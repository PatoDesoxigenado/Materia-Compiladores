package parser

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestParseTraceExamples(t *testing.T) {
	for _, ex := range DefaultExamples() {
		t.Run(ex.Input, func(t *testing.T) {
			res := ParseTrace(ex.Input)
			if res.Accepted != ex.Valid {
				t.Fatalf("Accepted = %v, esperado %v (%s)", res.Accepted, ex.Valid, res.Message)
			}
			if res.ErrorPos != ex.ErrorPos {
				t.Fatalf("ErrorPos = %d, esperado %d (%s)", res.ErrorPos, ex.ErrorPos, res.Message)
			}
			last := res.Steps[len(res.Steps)-1]
			if ex.Valid && last.Kind != TraceAccept {
				t.Errorf("último passo = %s, esperado ACEITA", last.Kind)
			}
			if !ex.Valid && last.Kind != TraceError {
				t.Errorf("último passo = %s, esperado ERRO", last.Kind)
			}
		})
	}
}

// As duas cadeias exigidas pelo enunciado (Questão 4): ≥ 8 caracteres, uma
// aceita e outra com erro exatamente no 6º caractere.
func TestEnunciadoQuestao4(t *testing.T) {
	ok := ParseTrace("a[c:c][c]")
	if !ok.Accepted || len(ok.Steps) != 22 || len([]rune(ok.Cleaned)) < 8 {
		t.Fatalf("a[c:c][c]: accepted=%v passos=%d", ok.Accepted, len(ok.Steps))
	}

	bad := ParseTrace("a[c:c:c]")
	if bad.Accepted || len(bad.Steps) != 12 || len([]rune(bad.Cleaned)) < 8 {
		t.Fatalf("a[c:c:c]: accepted=%v passos=%d", bad.Accepted, len(bad.Steps))
	}
	if bad.ErrorPos != 6 || bad.Found != ":" || !reflect.DeepEqual(bad.Expected, []string{"]"}) {
		t.Errorf("diagnóstico incorreto: pos=%d found=%q expected=%v", bad.ErrorPos, bad.Found, bad.Expected)
	}
	if got := bad.Steps[len(bad.Steps)-1].StackString(); got != "] S' $" {
		t.Errorf("pilha no erro = %q, esperado %q", got, "] S' $")
	}
}

func TestTraceInitialAndFinalState(t *testing.T) {
	res := ParseTrace("a[]")
	first, last := res.Steps[0], res.Steps[len(res.Steps)-1]
	if first.StackString() != "S $" || first.Input != "a[]$" || first.Number != 1 {
		t.Errorf("estado inicial incorreto: %+v", first)
	}
	if last.StackString() != "$" || last.Input != "$" {
		t.Errorf("estado final incorreto: %+v", last)
	}
}

func TestTraceDiagnostics(t *testing.T) {
	tests := []struct {
		input    string
		pos      int
		found    string
		expected []string
		contains string
	}{
		{"[c:c][c]", 1, "[", []string{"a"}, "`M[S, []` está vazia"},
		{"a[c:c", 6, "$", []string{"]"}, "topo da pilha espera `]`"},
		{"a[c]c", 5, "c", []string{"[", "]", "$"}, "`M[S', c]` está vazia"},
		{"a[cc]", 4, "c", []string{"]", ":"}, "`M[B', c]` está vazia"},
		{"a[x]", 3, "x", []string{"a", "c", "]", ":"}, "fora do alfabeto"},
		{"a[c]]", 5, "]", []string{"$"}, "topo da pilha espera `$`"},
	}
	for _, tc := range tests {
		res := ParseTrace(tc.input)
		if res.Accepted {
			t.Errorf("%q: deveria ser rejeitada", tc.input)
			continue
		}
		if res.ErrorPos != tc.pos || res.Found != tc.found || !reflect.DeepEqual(res.Expected, tc.expected) {
			t.Errorf("%q: pos=%d found=%q expected=%v; esperado pos=%d found=%q expected=%v",
				tc.input, res.ErrorPos, res.Found, res.Expected, tc.pos, tc.found, tc.expected)
		}
		if !strings.Contains(res.Message, tc.contains) {
			t.Errorf("%q: mensagem %q não contém %q", tc.input, res.Message, tc.contains)
		}
	}
}

func TestTraceIgnoresSpaces(t *testing.T) {
	a, b := ParseTrace("a [ c : c ]"), ParseTrace("a[c:c]")
	if !a.Accepted || len(a.Steps) != len(b.Steps) {
		t.Fatalf("espaços deveriam ser ignorados: %v vs %v", a.Accepted, b.Accepted)
	}
}

func TestTraceEmptyInputRejected(t *testing.T) {
	res := ParseTrace("")
	if res.Accepted || res.ErrorPos != 1 || res.Found != EOF {
		t.Fatalf("cadeia vazia: accepted=%v pos=%d found=%q", res.Accepted, res.ErrorPos, res.Found)
	}
}

func TestTraceRequiresLL1(t *testing.T) {
	// Gramática ambígua: S -> a | a  não gera tabela LL(1) sem conflitos.
	g := Grammar{
		Start:        "S",
		NonTerminals: []string{"S"},
		Terminals:    []string{"a", "b"},
		Productions: []Production{
			{LHS: "S", RHS: []string{"a"}},
			{LHS: "S", RHS: []string{"a", "b"}},
		},
	}
	res := ParseTraceWith(AnalyzeLL1(g), "a")
	if res.Accepted || len(res.Steps) != 0 || !strings.Contains(res.Message, "não é LL(1)") {
		t.Fatalf("esperado recusa por gramática não-LL(1), obtido: %+v", res)
	}
}

// Valida o parser com pilha contra o descendente recursivo (que usa a mesma
// tabela) em TODAS as cadeias de até 7 símbolos sobre o alfabeto da gramática.
func TestTraceAgreesWithRecursiveDescent(t *testing.T) {
	alphabet := DefaultGrammar().Terminals
	var gen func(prefix string, left int)
	count := 0
	gen = func(prefix string, left int) {
		tr, rd := ParseTrace(prefix), Parse(prefix)
		count++
		if tr.Accepted != rd.Accepted || tr.ErrorPos != rd.ErrorPos || tr.Found != rd.Found {
			t.Fatalf("divergência em %q: pilha{acc=%v pos=%d found=%q} rec{acc=%v pos=%d found=%q}",
				prefix, tr.Accepted, tr.ErrorPos, tr.Found, rd.Accepted, rd.ErrorPos, rd.Found)
		}
		if left == 0 {
			return
		}
		for _, s := range alphabet {
			gen(prefix+s, left-1)
		}
	}
	gen("", 7)
	if count < 90000 {
		t.Fatalf("enumeração incompleta: %d cadeias", count)
	}
}

func TestFormatTraceText(t *testing.T) {
	out := FormatTraceText(ParseTrace("a[c:c:c]"))
	for _, want := range []string{"Passo", "Pilha (topo à esquerda)", "Aplicar S -> a [ A ] S'", "REJEITADA", "^ posição 6"} {
		if !strings.Contains(out, want) {
			t.Errorf("saída de texto sem %q:\n%s", want, out)
		}
	}
	if !strings.Contains(FormatTraceText(ParseTrace("a[]")), "ACEITA em 10 passos") {
		t.Error("resumo de aceitação ausente")
	}
}

// Garante que as tabelas da resolução teórica (Questão 4) e do documento
// docs/traco-parser-ll1.md são exatamente as geradas pelo código.
func TestDocsMatchGeneratedTrace(t *testing.T) {
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Skipf("documento %s indisponível: %v", path, err)
		}
		return strings.ReplaceAll(string(data), "\r\n", "\n")
	}

	teorica := read("../../../unidade2-teorica/02-analise-sintatica-ll1.md")
	for _, input := range []string{"a[c:c][c]", "a[c:c:c]"} {
		table := FormatTraceMarkdownTable(ParseTrace(input))
		// A tabela teórica tem o mesmo corpo de linhas (a partir do passo 01).
		if !strings.Contains(teorica, table) {
			t.Errorf("02-analise-sintatica-ll1.md diverge do traço gerado para %q:\n%s", input, table)
		}
	}

	docs := read("../../docs/traco-parser-ll1.md")
	for i, ex := range DefaultExamples() {
		res := ParseTrace(ex.Input)
		ex.Valid = res.Accepted
		if section := FormatExampleMarkdown(i+1, ex, res); !strings.Contains(docs, section) {
			t.Errorf("docs/traco-parser-ll1.md desatualizado para o exemplo %d (%q); regenere com -mode traco -format markdown", i+1, ex.Input)
		}
	}
}
