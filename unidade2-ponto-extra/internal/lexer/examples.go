package lexer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Example representa um caso de teste curado para a validação léxica da lista de autores.
type Example struct {
	ID          int
	Category    string
	Input       string
	Expected    bool
	Description string
}

// Evaluation agrupa um exemplo curado com o resultado obtido pelo validador léxico.
type Evaluation struct {
	Example Example
	Result  Result
	Matches bool
}

// ValidExamples retorna os 4 exemplos válidos exigidos pelo ponto extra,
// cobrindo autor simples, sufixos (FILHO, NETA, JÚNIOR), infixos (da, e.),
// múltiplos autores e autor único com 'et al.'.
func ValidExamples() []Example {
	return []Example{
		{
			ID:          1,
			Category:    "Autor simples",
			Input:       "SILVA, A. B.",
			Expected:    true,
			Description: "Forma base: sobrenome (>=2 maiúsculas), vírgula e iniciais com ponto",
		},
		{
			ID:          2,
			Category:    "Infixos (da / e.)",
			Input:       "SOUZA, J. da S e.",
			Expected:    true,
			Description: "Infixo entre iniciais e infixo final com ponto (exemplo do enunciado)",
		},
		{
			ID:          3,
			Category:    "Múltiplos + sufixos",
			Input:       "COSTA NETA, M. C. LIMA JÚNIOR, R.",
			Expected:    true,
			Description: "Múltiplos autores separados por espaço com sufixos NETA e JÚNIOR",
		},
		{
			ID:          4,
			Category:    "Sufixo + et al.",
			Input:       "ALVES FILHO, S. et al.",
			Expected:    true,
			Description: "Autor único com sufixo FILHO seguido de 'et al.'",
		},
	}
}

// InvalidExamples retorna os 4 exemplos inválidos exigidos pelo ponto extra,
// cada um violando uma regra distinta definida no enunciado.
func InvalidExamples() []Example {
	return []Example{
		{
			ID:          5,
			Category:    "Sobrenome curto",
			Input:       "S, J. M.",
			Expected:    false,
			Description: "Sobrenome com menos de duas letras maiúsculas",
		},
		{
			ID:          6,
			Category:    "Caixa baixa",
			Input:       "Silva, j.",
			Expected:    false,
			Description: "Sobrenome e inicial em minúsculas (exige letras maiúsculas)",
		},
		{
			ID:          7,
			Category:    "Sem vírgula",
			Input:       "ALVES FILHO S. et al.",
			Expected:    false,
			Description: "Vírgula obrigatória ausente após o sobrenome",
		},
		{
			ID:          8,
			Category:    "et al. >1 autor",
			Input:       "SILVA, J. SOUZA, M. et al.",
			Expected:    false,
			Description: "'et al.' só é permitido após um único autor",
		},
	}
}

// DefaultExamples retorna os 8 exemplos curados (4 válidos + 4 inválidos) na ordem canônica.
func DefaultExamples() []Example {
	valid := ValidExamples()
	invalid := InvalidExamples()
	all := make([]Example, 0, len(valid)+len(invalid))
	all = append(all, valid...)
	all = append(all, invalid...)
	return all
}

// EvaluateExamples executa Validate sobre cada exemplo e verifica conformidade com o esperado.
func EvaluateExamples(examples []Example) []Evaluation {
	evals := make([]Evaluation, 0, len(examples))
	for _, ex := range examples {
		res := Validate(ex.Input)
		evals = append(evals, Evaluation{
			Example: ex,
			Result:  res,
			Matches: res.Valid == ex.Expected,
		})
	}
	return evals
}

// FormatExamplesTable formata as avaliações em uma tabela alinhada por runas UTF-8 para terminal.
func FormatExamplesTable(evals []Evaluation) string {
	if len(evals) == 0 {
		return "Nenhum exemplo fornecido para avaliação.\n"
	}

	headers := []string{"#", "Esperado", "Obtido", "OK", "Categoria", "Entrada", "Diagnóstico"}
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}

	rows := make([][]string, 0, len(evals))
	validCount := 0
	invalidCount := 0
	matchCount := 0

	for i, ev := range evals {
		id := ev.Example.ID
		if id <= 0 {
			id = i + 1
		}
		if ev.Result.Valid {
			validCount++
		} else {
			invalidCount++
		}
		if ev.Matches {
			matchCount++
		}

		row := []string{
			strconv.Itoa(id),
			validityLabel(ev.Example.Expected),
			validityLabel(ev.Result.Valid),
			matchLabel(ev.Matches),
			ev.Example.Category,
			ev.Example.Input,
			ev.Result.Reason,
		}
		for col, val := range row {
			if w := utf8.RuneCountInString(val); w > widths[col] {
				widths[col] = w
			}
		}
		rows = append(rows, row)
	}

	sep := buildSeparator(widths)

	var b strings.Builder
	writeRow(&b, headers, widths)
	b.WriteString(sep)
	b.WriteByte('\n')
	for _, row := range rows {
		writeRow(&b, row, widths)
	}
	b.WriteString(sep)
	b.WriteByte('\n')
	fmt.Fprintf(&b, "Resumo: %d exemplos | %d válidas | %d inválidas | Conformidade: %d/%d\n",
		len(evals), validCount, invalidCount, matchCount, len(evals))

	return b.String()
}

// FormatDefaultReport avalia os 8 exemplos curados e retorna o relatório tabular pronto para exibição.
func FormatDefaultReport() string {
	return FormatExamplesTable(EvaluateExamples(DefaultExamples()))
}

func validityLabel(valid bool) string {
	if valid {
		return "VÁLIDA"
	}
	return "INVÁLIDA"
}

func matchLabel(matches bool) string {
	if matches {
		return "SIM"
	}
	return "NÃO"
}

func padRight(s string, width int) string {
	runeLen := utf8.RuneCountInString(s)
	if runeLen >= width {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + (width - runeLen))
	b.WriteString(s)
	for i := runeLen; i < width; i++ {
		b.WriteByte(' ')
	}
	return b.String()
}

func buildSeparator(widths []int) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = strings.Repeat("-", w)
	}
	return strings.Join(parts, "-+-")
}

func writeRow(b *strings.Builder, cols []string, widths []int) {
	for i, col := range cols {
		if i > 0 {
			b.WriteString(" | ")
		}
		b.WriteString(padRight(col, widths[i]))
	}
	b.WriteByte('\n')
}
