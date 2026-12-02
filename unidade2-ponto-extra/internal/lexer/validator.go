package lexer

import (
	"strings"
)

// Result representa o resultado da validação léxica de uma lista de autores.
type Result struct {
	Input   string
	Valid   bool
	HasEtAl bool
	Authors []string
	Reason  string
}

// Validate verifica se a cadeia de entrada pertence à linguagem definida pela
// expressão regular de referências bibliográficas (Questão 1 / Ponto Extra 1).
func Validate(input string) Result {
	res := Result{
		Input: input,
	}

	if strings.TrimSpace(input) == "" {
		res.Reason = "entrada vazia"
		return res
	}

	if authorListRegex.MatchString(input) {
		res.Valid = true
		res.HasEtAl = strings.HasSuffix(input, " et al.")
		trimmed := strings.TrimSuffix(input, " et al.")
		res.Authors = authorRegex.FindAllString(trimmed, -1)
		if res.HasEtAl {
			res.Reason = "aceita: autor único seguido de 'et al.'"
		} else if len(res.Authors) == 1 {
			res.Reason = "aceita: referência de autor único válida"
		} else {
			res.Reason = "aceita: lista de múltiplos autores válida"
		}
		return res
	}

	res.Reason = diagnoseFailure(input)
	return res
}

func diagnoseFailure(input string) string {
	if strings.HasPrefix(input, " ") || strings.HasSuffix(input, " ") {
		return "rejeitada: contém espaços extras no início ou no fim"
	}
	if strings.Contains(input, "  ") {
		return "rejeitada: contém múltiplos espaços consecutivos"
	}
	if !strings.Contains(input, ",") {
		return "rejeitada: vírgula obrigatória ausente após o sobrenome"
	}
	if strings.Contains(input, "et al.") {
		withoutEtAl := strings.TrimSuffix(input, " et al.")
		authors := authorRegex.FindAllString(withoutEtAl, -1)
		if len(authors) > 1 {
			return "rejeitada: 'et al.' só é permitido após um único autor"
		}
		if !strings.HasSuffix(input, " et al.") {
			return "rejeitada: 'et al.' deve aparecer apenas ao final da lista"
		}
	}
	return "rejeitada: cadeia fora da especificação de sobrenome, iniciais, sufixos ou infixos"
}
