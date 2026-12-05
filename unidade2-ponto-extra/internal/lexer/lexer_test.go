package lexer

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// validCase descreve uma entrada que DEVE ser aceita pelo reconhecedor.
type validCase struct {
	name        string
	input       string
	wantAuthors []string
	wantEtAl    bool
}

// invalidCase descreve uma entrada que DEVE ser rejeitada pelo reconhecedor.
// wantReason é opcional: quando preenchido, deve ser substring do diagnóstico.
type invalidCase struct {
	name       string
	input      string
	wantReason string
}

func TestValidate_EntradasValidas(t *testing.T) {
	tests := []validCase{
		// Autor simples
		{name: "autor simples com uma inicial", input: "SILVA, A.", wantAuthors: []string{"SILVA, A."}},
		{name: "autor simples com duas iniciais", input: "SILVA, A. B.", wantAuthors: []string{"SILVA, A. B."}},
		{name: "autor simples com varias iniciais", input: "SILVA, A. B. C. D.", wantAuthors: []string{"SILVA, A. B. C. D."}},
		{name: "sobrenome com exatamente duas letras", input: "XU, J.", wantAuthors: []string{"XU, J."}},
		{name: "sobrenome acentuado de duas letras", input: "SÁ, J.", wantAuthors: []string{"SÁ, J."}},
		{name: "sobrenome e inicial acentuados", input: "ÁVILA, É.", wantAuthors: []string{"ÁVILA, É."}},
		{name: "sobrenome com til e cedilha", input: "GONÇALVES, J.", wantAuthors: []string{"GONÇALVES, J."}},
		{name: "sobrenome com til", input: "SÃO, J.", wantAuthors: []string{"SÃO, J."}},
		{name: "inicial acentuada", input: "SILVA, Á.", wantAuthors: []string{"SILVA, Á."}},

		// Sufixos
		{name: "sufixo FILHO", input: "ALVES FILHO, S.", wantAuthors: []string{"ALVES FILHO, S."}},
		{name: "sufixo FILHA", input: "ALVES FILHA, S.", wantAuthors: []string{"ALVES FILHA, S."}},
		{name: "sufixo NETO", input: "COSTA NETO, M.", wantAuthors: []string{"COSTA NETO, M."}},
		{name: "sufixo NETA", input: "COSTA NETA, M.", wantAuthors: []string{"COSTA NETA, M."}},
		{name: "sufixo JÚNIOR acentuado", input: "LIMA JÚNIOR, R.", wantAuthors: []string{"LIMA JÚNIOR, R."}},
		{name: "sufixo JUNIOR sem acento", input: "LIMA JUNIOR, R.", wantAuthors: []string{"LIMA JUNIOR, R."}},
		{name: "sufixo SOBRINHO", input: "REIS SOBRINHO, P.", wantAuthors: []string{"REIS SOBRINHO, P."}},
		{name: "sufixo SOBRINHA", input: "REIS SOBRINHA, P.", wantAuthors: []string{"REIS SOBRINHA, P."}},
		{name: "sufixo SEGUNDO", input: "LUZ SEGUNDO, T.", wantAuthors: []string{"LUZ SEGUNDO, T."}},
		{name: "sufixo TERCEIRO", input: "LUZ TERCEIRO, T.", wantAuthors: []string{"LUZ TERCEIRO, T."}},
		{name: "sufixo com varias iniciais", input: "ALVES FILHO, S. M. R.", wantAuthors: []string{"ALVES FILHO, S. M. R."}},

		// Infixos (com e sem ponto na inicial que antecede o infixo final)
		{name: "infixo final sem ponto na inicial (enunciado)", input: "SOUZA, J. da S e.", wantAuthors: []string{"SOUZA, J. da S e."}},
		{name: "infixo final com ponto na inicial", input: "SOUZA, J. da S. e.", wantAuthors: []string{"SOUZA, J. da S. e."}},
		{name: "infixo entre iniciais com de", input: "SILVA, J. de S.", wantAuthors: []string{"SILVA, J. de S."}},
		{name: "infixo entre iniciais com da", input: "SOUZA, J. da S.", wantAuthors: []string{"SOUZA, J. da S."}},
		{name: "infixo entre iniciais com do", input: "SOUZA, J. do S.", wantAuthors: []string{"SOUZA, J. do S."}},
		{name: "infixo entre iniciais com das", input: "SOUZA, J. das S.", wantAuthors: []string{"SOUZA, J. das S."}},
		{name: "infixo entre iniciais com dos", input: "SOUZA, J. dos S.", wantAuthors: []string{"SOUZA, J. dos S."}},
		{name: "infixo entre iniciais com e", input: "SILVA, J. e S.", wantAuthors: []string{"SILVA, J. e S."}},
		{name: "infixo isolado com ponto ao final", input: "SILVA, J. e.", wantAuthors: []string{"SILVA, J. e."}},
		{name: "infixo isolado de com ponto ao final", input: "SILVA, J. de.", wantAuthors: []string{"SILVA, J. de."}},
		{name: "infixo final com ponto apos varias iniciais", input: "SOUZA, J. M. da S. e.", wantAuthors: []string{"SOUZA, J. M. da S. e."}},

		// Múltiplos autores
		{name: "dois autores simples", input: "SILVA, J. SOUZA, M.", wantAuthors: []string{"SILVA, J.", "SOUZA, M."}},
		{name: "tres autores simples", input: "SILVA, J. SOUZA, M. LIMA, R.", wantAuthors: []string{"SILVA, J.", "SOUZA, M.", "LIMA, R."}},
		{
			name:        "multiplos autores com sufixos NETA e JÚNIOR",
			input:       "COSTA NETA, M. C. LIMA JÚNIOR, R.",
			wantAuthors: []string{"COSTA NETA, M. C.", "LIMA JÚNIOR, R."},
		},
		{
			name:        "multiplos autores com infixos",
			input:       "SOUZA, J. da S. e. LIMA, R. de.",
			wantAuthors: []string{"SOUZA, J. da S. e.", "LIMA, R. de."},
		},
		{
			name:        "enunciado: sufixo no primeiro e infixo final no segundo",
			input:       "ALVES FILHO, S. SOUZA, J. da S e.",
			wantAuthors: []string{"ALVES FILHO, S.", "SOUZA, J. da S e."},
		},

		// Autor único com et al.
		{name: "autor unico com et al.", input: "SILVA, J. et al.", wantAuthors: []string{"SILVA, J."}, wantEtAl: true},
		{name: "autor com sufixo e et al.", input: "ALVES FILHO, S. et al.", wantAuthors: []string{"ALVES FILHO, S."}, wantEtAl: true},
		{name: "autor com varias iniciais e et al.", input: "SILVA, A. B. C. et al.", wantAuthors: []string{"SILVA, A. B. C."}, wantEtAl: true},
		{name: "autor com infixo final e et al.", input: "SOUZA, J. da S. e. et al.", wantAuthors: []string{"SOUZA, J. da S. e."}, wantEtAl: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := Validate(tc.input)

			if !res.Valid {
				t.Fatalf("Validate(%q) rejeitou entrada válida: %s", tc.input, res.Reason)
			}
			if res.Input != tc.input {
				t.Errorf("Validate(%q).Input = %q, esperado a própria entrada", tc.input, res.Input)
			}
			if res.HasEtAl != tc.wantEtAl {
				t.Errorf("Validate(%q).HasEtAl = %v, esperado %v", tc.input, res.HasEtAl, tc.wantEtAl)
			}
			if !reflect.DeepEqual(res.Authors, tc.wantAuthors) {
				t.Errorf("Validate(%q).Authors = %q, esperado %q", tc.input, res.Authors, tc.wantAuthors)
			}
			if !strings.HasPrefix(res.Reason, "aceita:") {
				t.Errorf("Validate(%q).Reason = %q, esperado prefixo %q", tc.input, res.Reason, "aceita:")
			}
		})
	}
}

func TestValidate_MotivoDeAceitacao(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantReason string
	}{
		{name: "autor unico", input: "SILVA, J.", wantReason: "aceita: referência de autor único válida"},
		{name: "multiplos autores", input: "SILVA, J. SOUZA, M.", wantReason: "aceita: lista de múltiplos autores válida"},
		{name: "autor unico com et al.", input: "SILVA, J. et al.", wantReason: "aceita: autor único seguido de 'et al.'"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Validate(tc.input).Reason; got != tc.wantReason {
				t.Errorf("Validate(%q).Reason = %q, esperado %q", tc.input, got, tc.wantReason)
			}
		})
	}
}

func TestValidate_EntradasInvalidas(t *testing.T) {
	tests := []invalidCase{
		// Entrada vazia
		{name: "string vazia", input: "", wantReason: "entrada vazia"},
		{name: "apenas espacos", input: "   ", wantReason: "entrada vazia"},
		{name: "apenas tabulacao e quebra de linha", input: "\t\n", wantReason: "entrada vazia"},

		// Acentos (fora do alfabeto definido, minúsculos ou decompostos)
		{name: "sobrenome com trema fora do alfabeto", input: "ÜBER, K."},
		{name: "inicial com trema fora do alfabeto", input: "SILVA, Ü."},
		{name: "sobrenome acentuado em minusculas", input: "ávila, É."},
		{name: "sobrenome misto com acento minusculo", input: "SILVá, J."},
		{name: "inicial acentuada em minuscula", input: "SILVA, é."},
		{name: "infixo acentuado", input: "SILVA, J. dá S."},
		{name: "acento decomposto (combining)", input: "SILVA\u0301, J."},
		{name: "sufixo JUNIOR com acento errado", input: "LIMA JÚNIÓR, R."},
		{name: "sobrenome com hifen", input: "SILVA-SOUZA, J."},
		{name: "sobrenome com apostrofo", input: "D'ÁVILA, J."},

		// Espaços extras e má formatação de separadores
		{name: "espaco no inicio", input: " SILVA, A.", wantReason: "espaços extras no início ou no fim"},
		{name: "espaco no fim", input: "SILVA, A. ", wantReason: "espaços extras no início ou no fim"},
		{name: "espacos nas duas pontas", input: " SILVA, A. ", wantReason: "espaços extras no início ou no fim"},
		{name: "espaco duplo entre iniciais", input: "SILVA, A.  B.", wantReason: "múltiplos espaços consecutivos"},
		{name: "espaco duplo apos a virgula", input: "SILVA,  A.", wantReason: "múltiplos espaços consecutivos"},
		{name: "espaco duplo entre autores", input: "SILVA, J.  SOUZA, M.", wantReason: "múltiplos espaços consecutivos"},
		{name: "espaco duplo antes de et al.", input: "SILVA, J.  et al.", wantReason: "múltiplos espaços consecutivos"},
		{name: "espaco antes da virgula", input: "SILVA , A."},
		{name: "sem espaco apos a virgula", input: "SILVA,A."},
		{name: "sem espaco entre iniciais", input: "SILVA, A.B."},
		{name: "sem espaco entre autores", input: "SILVA, J.SOUZA, M."},
		{name: "tabulacao no lugar do espaco", input: "SILVA,\tA."},
		{name: "quebra de linha ao final", input: "SILVA, J.\n"},
		{name: "espaco nao separavel", input: "SILVA,\u00a0A."},
		{name: "sobrenome com espaco interno sem sufixo", input: "DA SILVA, J."},

		// Ausência de vírgula
		{name: "sem virgula autor simples", input: "SILVA A.", wantReason: "vírgula obrigatória ausente"},
		{name: "sem virgula com sufixo e et al. (enunciado)", input: "ALVES FILHO S. et al.", wantReason: "vírgula obrigatória ausente"},
		{name: "sem virgula apenas sobrenome", input: "SILVA", wantReason: "vírgula obrigatória ausente"},
		{name: "ponto no lugar da virgula", input: "SILVA. A.", wantReason: "vírgula obrigatória ausente"},
		{name: "ponto e virgula no lugar da virgula", input: "SILVA; A."},
		{name: "virgula sem iniciais", input: "SILVA,"},
		{name: "virgula e espaco sem iniciais", input: "SILVA, "},

		// et al. com mais de um autor ou em posição indevida
		{name: "et al. apos dois autores (enunciado)", input: "SILVA, J. SOUZA, M. et al.", wantReason: "'et al.' só é permitido após um único autor"},
		{name: "et al. apos tres autores", input: "SILVA, J. SOUZA, M. LIMA, R. et al.", wantReason: "'et al.' só é permitido após um único autor"},
		{name: "et al. apos dois autores com sufixo", input: "ALVES FILHO, S. COSTA NETA, M. et al.", wantReason: "'et al.' só é permitido após um único autor"},
		{name: "et al. no meio da lista", input: "SILVA, J. et al. SOUZA, M.", wantReason: "'et al.' só é permitido após um único autor"},
		{name: "et al. duplicado", input: "SILVA, J. et al. et al."},
		{name: "et al. sem ponto final", input: "SILVA, J. et al"},
		{name: "et al. sem espaco antes", input: "SILVA, J.et al.", wantReason: "'et al.' deve aparecer apenas ao final"},
		{name: "et al. sem espaco apos autor multiplo", input: "SILVA, J. SOUZA, M.et al.", wantReason: "'et al.' só é permitido após um único autor"},
		{name: "et al. em maiusculas", input: "SILVA, J. ET AL."},
		{name: "et al. capitalizado", input: "SILVA, J. Et al."},
		{name: "et al. sozinho", input: "et al."},
		{name: "et al. sem autor antes da virgula", input: "SILVA et al."},

		// Sobrenome com menos de 2 letras
		{name: "sobrenome de uma letra (enunciado)", input: "S, J. M.", wantReason: "fora da especificação"},
		{name: "sobrenome de uma letra acentuada", input: "Á, J."},
		{name: "sobrenome vazio", input: ", J."},
		{name: "segundo autor com sobrenome de uma letra", input: "SILVA, J. S, M."},
		{name: "sobrenome de uma letra com et al.", input: "S, J. et al."},

		// Caixa e formato de sobrenome/iniciais/sufixo
		{name: "tudo em minusculas", input: "silva, j."},
		{name: "capitalizado (enunciado)", input: "Silva, j.", wantReason: "fora da especificação"},
		{name: "sobrenome capitalizado com inicial correta", input: "Silva, J."},
		{name: "sobrenome minusculo", input: "silva, J."},
		{name: "inicial minuscula", input: "SILVA, j."},
		{name: "inicial sem ponto", input: "SILVA, J"},
		{name: "segunda inicial sem ponto", input: "SILVA, A. B"},
		{name: "inicial com duas letras", input: "SILVA, JO."},
		{name: "sufixo em minusculas", input: "SILVA filho, J."},
		{name: "sufixo desconhecido", input: "SILVA MESTRE, J."},
		{name: "dois sufixos seguidos", input: "SILVA NETA FILHO, J."},
		{name: "sufixo depois da virgula", input: "SILVA, J. FILHO"},
		{name: "sobrenome sem iniciais no segundo autor", input: "SILVA, J. SOUZA"},
		{name: "infixo maiusculo", input: "SILVA, J. DA S."},
		{name: "infixo desconhecido", input: "SILVA, J. von S."},
		{name: "infixo sem ponto ao final", input: "SILVA, J. de"},
		{name: "infixo antes de inicial sem ponto no final", input: "SILVA, J. e. S."},
		{name: "infixo no inicio do nome", input: "da SILVA, J."},
		{name: "numeros no sobrenome", input: "SILVA2, J."},
		{name: "numero no lugar da inicial", input: "SILVA, 1."},
		{name: "ponto final ausente na lista", input: "SILVA, J. SOUZA, M"},
		{name: "texto arbitrario", input: "lorem ipsum"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := Validate(tc.input)

			if res.Valid {
				t.Fatalf("Validate(%q) aceitou entrada inválida: %s", tc.input, res.Reason)
			}
			if res.Input != tc.input {
				t.Errorf("Validate(%q).Input = %q, esperado a própria entrada", tc.input, res.Input)
			}
			if res.HasEtAl {
				t.Errorf("Validate(%q).HasEtAl = true em entrada rejeitada", tc.input)
			}
			if len(res.Authors) != 0 {
				t.Errorf("Validate(%q).Authors = %q, esperado vazio em entrada rejeitada", tc.input, res.Authors)
			}
			if !strings.HasPrefix(res.Reason, "rejeitada:") && res.Reason != "entrada vazia" {
				t.Errorf("Validate(%q).Reason = %q, esperado prefixo %q ou %q", tc.input, res.Reason, "rejeitada:", "entrada vazia")
			}
			if tc.wantReason != "" && !strings.Contains(res.Reason, tc.wantReason) {
				t.Errorf("Validate(%q).Reason = %q, esperado conter %q", tc.input, res.Reason, tc.wantReason)
			}
		})
	}
}

func TestValidate_Deterministico(t *testing.T) {
	inputs := []string{"SILVA, A. B.", "SILVA, J. SOUZA, M. et al.", ""}
	for _, in := range inputs {
		first := Validate(in)
		second := Validate(in)
		if !reflect.DeepEqual(first, second) {
			t.Errorf("Validate(%q) não é determinístico: %+v != %+v", in, first, second)
		}
	}
}

func TestValidate_NaoAceitaPrefixoOuSufixoSolto(t *testing.T) {
	// A ER é ancorada (^...$): lixo antes ou depois de uma referência válida deve invalidar.
	tests := []struct {
		name  string
		input string
	}{
		{name: "lixo antes", input: "x SILVA, A."},
		{name: "lixo depois", input: "SILVA, A. x"},
		{name: "lixo depois de et al.", input: "SILVA, A. et al. x"},
		{name: "duas referencias separadas por virgula", input: "SILVA, A., SOUZA, B."},
		{name: "duas referencias separadas por quebra de linha", input: "SILVA, A.\nSOUZA, B."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if res := Validate(tc.input); res.Valid {
				t.Errorf("Validate(%q) aceitou entrada com texto extra: %s", tc.input, res.Reason)
			}
		})
	}
}

func TestDefinitions(t *testing.T) {
	defs := Definitions()

	wantNames := []string{
		"LETRA_MAIUSCULA", "SOBRENOME", "SUFIXO", "SOBRENOME_COMPLETO", "INFIXO",
		"INICIAL", "INICIAIS", "AUTOR", "LISTA_AUTORES",
	}
	if len(defs) != len(wantNames) {
		t.Fatalf("Definitions() retornou %d definições, esperado %d", len(defs), len(wantNames))
	}

	for i, d := range defs {
		t.Run(d.Name, func(t *testing.T) {
			if d.Name != wantNames[i] {
				t.Errorf("Definitions()[%d].Name = %q, esperado %q", i, d.Name, wantNames[i])
			}
			if d.Description == "" {
				t.Errorf("definição %q sem descrição", d.Name)
			}
			if _, err := regexp.Compile(d.Pattern); err != nil {
				t.Errorf("definição %q não compila em RE2: %v", d.Name, err)
			}
		})
	}

	last := defs[len(defs)-1]
	if last.Pattern != Pattern() {
		t.Errorf("última definição (%s) deve coincidir com Pattern()", last.Name)
	}
}

func TestPattern_CompilaEEhAncorada(t *testing.T) {
	p := Pattern()
	if _, err := regexp.Compile(p); err != nil {
		t.Fatalf("Pattern() não compila em RE2: %v", err)
	}
	if !strings.HasPrefix(p, "^") || !strings.HasSuffix(p, "$") {
		t.Errorf("Pattern() deve ser ancorada com ^ e $: %q", p)
	}
}

func TestFormatDefinitions(t *testing.T) {
	out := FormatDefinitions()
	for _, d := range Definitions() {
		if !strings.Contains(out, d.Name) || !strings.Contains(out, d.Pattern) {
			t.Errorf("FormatDefinitions() não contém a definição %q", d.Name)
		}
	}
}

func TestExemplosCurados(t *testing.T) {
	t.Run("quantidade", func(t *testing.T) {
		if got := len(ValidExamples()); got != 4 {
			t.Errorf("ValidExamples() = %d exemplos, esperado 4", got)
		}
		if got := len(InvalidExamples()); got != 4 {
			t.Errorf("InvalidExamples() = %d exemplos, esperado 4", got)
		}
		if got := len(DefaultExamples()); got != 8 {
			t.Errorf("DefaultExamples() = %d exemplos, esperado 8", got)
		}
	})

	t.Run("expectativas coerentes com a categoria", func(t *testing.T) {
		for _, ex := range ValidExamples() {
			if !ex.Expected {
				t.Errorf("exemplo válido #%d (%q) com Expected=false", ex.ID, ex.Input)
			}
		}
		for _, ex := range InvalidExamples() {
			if ex.Expected {
				t.Errorf("exemplo inválido #%d (%q) com Expected=true", ex.ID, ex.Input)
			}
		}
	})

	t.Run("IDs unicos e sequenciais", func(t *testing.T) {
		for i, ex := range DefaultExamples() {
			if ex.ID != i+1 {
				t.Errorf("DefaultExamples()[%d].ID = %d, esperado %d", i, ex.ID, i+1)
			}
		}
	})

	t.Run("validador concorda com todos os exemplos", func(t *testing.T) {
		for _, ev := range EvaluateExamples(DefaultExamples()) {
			if !ev.Matches {
				t.Errorf("exemplo #%d (%q): esperado Valid=%v, obtido %v (%s)",
					ev.Example.ID, ev.Example.Input, ev.Example.Expected, ev.Result.Valid, ev.Result.Reason)
			}
		}
	})
}

func TestEvaluateExamples(t *testing.T) {
	examples := []Example{
		{ID: 1, Input: "SILVA, A.", Expected: true},
		{ID: 2, Input: "silva, a.", Expected: false},
		{ID: 3, Input: "SILVA, A.", Expected: false}, // expectativa errada de propósito
	}

	evals := EvaluateExamples(examples)
	if len(evals) != len(examples) {
		t.Fatalf("EvaluateExamples retornou %d avaliações, esperado %d", len(evals), len(examples))
	}

	wantMatches := []bool{true, true, false}
	for i, ev := range evals {
		if ev.Matches != wantMatches[i] {
			t.Errorf("avaliação %d: Matches = %v, esperado %v", i, ev.Matches, wantMatches[i])
		}
		if ev.Example.Input != examples[i].Input {
			t.Errorf("avaliação %d: Example.Input = %q, esperado %q", i, ev.Example.Input, examples[i].Input)
		}
	}

	if got := EvaluateExamples(nil); len(got) != 0 {
		t.Errorf("EvaluateExamples(nil) = %d avaliações, esperado 0", len(got))
	}
}

func TestFormatExamplesTable(t *testing.T) {
	t.Run("lista vazia", func(t *testing.T) {
		got := FormatExamplesTable(nil)
		if !strings.Contains(got, "Nenhum exemplo") {
			t.Errorf("FormatExamplesTable(nil) = %q, esperado mensagem de lista vazia", got)
		}
	})

	t.Run("relatorio padrao", func(t *testing.T) {
		got := FormatDefaultReport()
		for _, want := range []string{
			"Esperado", "Obtido", "Diagnóstico",
			"VÁLIDA", "INVÁLIDA",
			"Resumo: 8 exemplos | 4 válidas | 4 inválidas | Conformidade: 8/8",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("FormatDefaultReport() não contém %q:\n%s", want, got)
			}
		}
	})

	t.Run("divergencia aparece na conformidade", func(t *testing.T) {
		got := FormatExamplesTable(EvaluateExamples([]Example{
			{ID: 1, Input: "SILVA, A.", Expected: false},
		}))
		if !strings.Contains(got, "Conformidade: 0/1") {
			t.Errorf("esperado Conformidade: 0/1 na tabela:\n%s", got)
		}
		if !strings.Contains(got, "NÃO") {
			t.Errorf("esperado coluna OK com NÃO na tabela:\n%s", got)
		}
	})

	t.Run("alinhamento por runas com acentos", func(t *testing.T) {
		got := FormatDefaultReport()
		lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
		// Linhas da tabela (cabeçalho, separador, 8 linhas e separador final) têm a mesma largura em runas.
		table := lines[:len(lines)-1]
		want := len([]rune(table[0]))
		for i, line := range table {
			if got := len([]rune(line)); got != want {
				t.Errorf("linha %d com largura %d em runas, esperado %d: %q", i, got, want, line)
			}
		}
	})
}
