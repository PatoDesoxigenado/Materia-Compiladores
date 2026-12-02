package lexer

import (
	"fmt"
	"regexp"
)

// Definition representa uma definição regular nomeada usada na composição da ER final.
type Definition struct {
	Name        string
	Pattern     string
	Description string
}

const (
	// UpperLetter reconhece letras maiúsculas ASCII e acentuadas do português.
	UpperLetter = `[A-ZÁÉÍÓÚÂÊÔÃÕÇ]`

	// Surname exige ao menos duas letras maiúsculas no sobrenome.
	Surname = UpperLetter + `{2,}`

	// Suffix reconhece sufixos comuns em sobrenomes brasileiros em caixa alta.
	Suffix = `(?:FILHO|FILHA|NETO|NETA|JÚNIOR|JUNIOR|SOBRINHO|SOBRINHA|SEGUNDO|TERCEIRO)`

	// FullSurname combina o sobrenome obrigatório com um sufixo opcional.
	FullSurname = Surname + `(?: ` + Suffix + `)?`

	// Infix reconhece conectivos minúsculos entre nomes.
	Infix = `(?:de|da|do|das|dos|e)`

	// Initial reconhece uma inicial maiúscula seguida de ponto.
	Initial = UpperLetter + `\.`

	// InitialsSequence reconhece ao menos uma inicial seguida de ponto, aceitando
	// infixos entre iniciais e infixo final com ponto (ex.: "J. da S e." ou "J. da S. e.").
	InitialsSequence = Initial +
		`(?: (?:` + Infix + ` )?` + Initial + `)*` +
		`(?: (?:` + Infix + ` )?` + UpperLetter + `\.? ` + Infix + `\.| ` + Infix + `\.)?`

	// Author reconhece um único autor no formato "SOBRENOME [SUFIXO], INICIAIS".
	Author = FullSurname + `, ` + InitialsSequence

	// AuthorList reconhece uma lista indeterminada de autores separados por espaço
	// ou exatamente um autor seguido de "et al.".
	AuthorList = `^` + Author + `(?: et al\.|(?: ` + Author + `)*)$`
)

var (
	authorListRegex = regexp.MustCompile(AuthorList)
	authorRegex     = regexp.MustCompile(Author)
)

// Definitions retorna as definições regulares em ordem de construção.
func Definitions() []Definition {
	return []Definition{
		{Name: "LETRA_MAIUSCULA", Pattern: UpperLetter, Description: "Letra maiúscula (incluindo acentos PT-BR)"},
		{Name: "SOBRENOME", Pattern: Surname, Description: "Sobrenome com pelo menos duas letras maiúsculas"},
		{Name: "SUFIXO", Pattern: Suffix, Description: "Sufixos opcionais de sobrenome (FILHO, NETA, JÚNIOR etc.)"},
		{Name: "SOBRENOME_COMPLETO", Pattern: FullSurname, Description: "Sobrenome com sufixo opcional"},
		{Name: "INFIXO", Pattern: Infix, Description: "Conectivos minúsculos entre nomes (de, da, do, das, dos, e)"},
		{Name: "INICIAL", Pattern: Initial, Description: "Inicial maiúscula seguida de ponto"},
		{Name: "INICIAIS", Pattern: InitialsSequence, Description: "Sequência de iniciais (>=1) com suporte a infixos"},
		{Name: "AUTOR", Pattern: Author, Description: "Referência individual: SOBRENOME [SUFIXO], INICIAIS"},
		{Name: "LISTA_AUTORES", Pattern: AuthorList, Description: "Um ou mais autores separados por espaço, ou autor único + 'et al.'"},
	}
}

// Pattern retorna a expressão regular completa compilada pelo motor RE2 do Go.
func Pattern() string {
	return AuthorList
}

// FormatDefinitions formata as definições regulares para exibição em relatório.
func FormatDefinitions() string {
	out := ""
	for _, d := range Definitions() {
		out += fmt.Sprintf("%-18s -> %s\n", d.Name, d.Pattern)
	}
	return out
}
