package parser

import "testing"

// Verifica se a gramática padrão pode ser analisada como LL(1),
// sem conflitos na tabela preditiva.
func TestDefaultGrammarIsLL1(t *testing.T) {
	analysis := AnalyzeLL1(DefaultGrammar())

	if !analysis.IsLL1 {
		t.Errorf(
			"gramática deveria ser LL(1), mas foram encontrados %d conflitos: %v",
			len(analysis.Conflicts),
			analysis.Conflicts,
		)
	}

	if len(analysis.Conflicts) != 0 {
		t.Errorf(
			"esperados zero conflitos, encontrados %d",
			len(analysis.Conflicts),
		)
	}
}

// Testa o parser descendente recursivo usando o catálogo padrão
// de exemplos válidos e inválidos.
func TestParse(t *testing.T) {
	for _, ex := range DefaultExamples() {
		t.Run(ex.Input, func(t *testing.T) {
			result := Parse(ex.Input)

			// Verifica se o parser aceitou ou rejeitou a cadeia
			// conforme o esperado.
			if result.Accepted != ex.Valid {
				t.Errorf(
					"Accepted = %v, esperado %v. Mensagem: %s",
					result.Accepted,
					ex.Valid,
					result.Message,
				)
			}

			// Verifica a posição do erro (baseada em 1).
			if result.ErrorPos != ex.ErrorPos {
				t.Errorf(
					"ErrorPos = %d, esperado %d. Mensagem: %s",
					result.ErrorPos,
					ex.ErrorPos,
					result.Message,
				)
			}
		})
	}
}
