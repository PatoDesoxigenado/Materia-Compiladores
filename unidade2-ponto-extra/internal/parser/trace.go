package parser

import (
	"fmt"
	"strings"
)

// TraceKind classifica a operação realizada em um passo do traço.
type TraceKind string

const (
	// TraceExpand: topo da pilha é não-terminal e M[X, a] fornece uma produção.
	TraceExpand TraceKind = "EXPANDE"
	// TraceMatch: topo da pilha é terminal igual ao símbolo de entrada.
	TraceMatch TraceKind = "CONSOME"
	// TraceAccept: topo da pilha e entrada são ambos '$'.
	TraceAccept TraceKind = "ACEITA"
	// TraceError: célula vazia na tabela ou terminal diferente do esperado.
	TraceError TraceKind = "ERRO"
)

// maxTraceSteps protege contra laços infinitos caso uma gramática inválida
// (com recursão à esquerda) seja fornecida ao parser.
const maxTraceSteps = 100000

// TraceStep é uma linha do traço no formato Pilha | Entrada | Ação.
// O estado registrado é o ANTES de a ação do passo ser executada.
type TraceStep struct {
	Number     int         // Número do passo (1-based)
	Stack      []string    // Pilha com o topo no índice 0 (o último símbolo é '$')
	Input      string      // Entrada restante, já com o marcador '$'
	Kind       TraceKind   // Tipo da ação
	Top        string      // Símbolo no topo da pilha
	Lookahead  string      // Próximo símbolo da entrada
	Production *Production // Produção aplicada (apenas em TraceExpand)
	Message    string      // Diagnóstico detalhado (apenas em TraceError)
}

// StackString formata a pilha com o topo à esquerda, ex.: "A ] S' $".
func (s TraceStep) StackString() string {
	return strings.Join(s.Stack, " ")
}

// Action descreve a ação do passo em texto simples.
func (s TraceStep) Action() string {
	switch s.Kind {
	case TraceExpand:
		return "Aplicar " + s.Production.String()
	case TraceMatch:
		return "Consome " + s.Lookahead
	case TraceAccept:
		return "ACEITA"
	default:
		return "ERRO: " + s.Message
	}
}

// TraceResult é o resultado do reconhecimento com o traço completo.
type TraceResult struct {
	Input    string      // Cadeia original informada
	Cleaned  string      // Cadeia sem espaços (é nela que as posições são contadas)
	Accepted bool        // true se a cadeia pertence à linguagem
	Steps    []TraceStep // Traço passo a passo
	ErrorPos int         // Posição 1-based do erro (0 se aceita)
	Found    string      // Símbolo encontrado no erro ('$' indica fim da entrada)
	Expected []string    // Terminais que a tabela LL(1) aceitaria naquele ponto
	Message  string      // Diagnóstico final
}

// ParseTrace reconhece a cadeia com o parser preditivo LL(1) da gramática
// padrão da 2ª unidade, registrando cada passo da pilha.
func ParseTrace(input string) TraceResult {
	return ParseTraceWith(AnalyzeLL1(DefaultGrammar()), input)
}

// ParseTraceWith executa o algoritmo de análise preditiva descendente dirigida
// por tabela (pilha inicial "S $"):
//
//  1. topo == '$' e entrada == '$'          -> ACEITA;
//  2. topo é terminal igual à entrada        -> consome e avança;
//  3. topo é terminal diferente da entrada   -> ERRO;
//  4. topo é não-terminal X e M[X, a] vazia  -> ERRO;
//  5. topo é não-terminal X e M[X, a] = X→α  -> desempilha X, empilha α invertido.
func ParseTraceWith(a LL1Analysis, input string) TraceResult {
	cleaned := strings.ReplaceAll(input, " ", "")
	res := TraceResult{Input: input, Cleaned: cleaned}

	if !a.IsLL1 {
		res.Message = fmt.Sprintf("a gramática não é LL(1) (%d conflito(s)); parser preditivo indisponível", len(a.Conflicts))
		return res
	}

	symbols := []rune(cleaned)
	pos := 0
	stack := []string{a.Grammar.Start, EOF}

	lookahead := func() string {
		if pos >= len(symbols) {
			return EOF
		}
		return string(symbols[pos])
	}
	remaining := func() string {
		if pos >= len(symbols) {
			return EOF
		}
		return string(symbols[pos:]) + EOF
	}

	for len(res.Steps) < maxTraceSteps {
		top, look := stack[0], lookahead()
		step := TraceStep{
			Number:    len(res.Steps) + 1,
			Stack:     append([]string(nil), stack...),
			Input:     remaining(),
			Top:       top,
			Lookahead: look,
		}

		switch {
		case top == EOF && look == EOF:
			step.Kind = TraceAccept
			res.Steps = append(res.Steps, step)
			res.Accepted = true
			res.Message = "cadeia aceita pela gramática LL(1)"
			return res

		case a.Grammar.IsNonTerminal(top):
			prods := a.Table[top][look]
			if len(prods) == 0 {
				expected := expectedTerminals(a, top)
				detail := fmt.Sprintf("`M[%s, %s]` está vazia: esperado %s", top, look, joinOr(expected))
				if look != EOF && !a.Grammar.IsTerminal(look) {
					detail += fmt.Sprintf(" (símbolo `%s` fora do alfabeto %s)", look, joinOr(a.Grammar.Terminals))
				}
				return failTrace(res, step, pos, expected, detail)
			}
			prod := prods[0]
			step.Kind = TraceExpand
			step.Production = &prod
			stack = append(append([]string(nil), prod.RHS...), stack[1:]...)

		case top == look:
			step.Kind = TraceMatch
			stack = stack[1:]
			pos++

		default:
			detail := fmt.Sprintf("topo da pilha espera `%s`, mas o símbolo de entrada é `%s`", top, look)
			if look != EOF && !a.Grammar.IsTerminal(look) {
				detail += fmt.Sprintf(" (símbolo `%s` fora do alfabeto %s)", look, joinOr(a.Grammar.Terminals))
			}
			return failTrace(res, step, pos, []string{top}, detail)
		}
		res.Steps = append(res.Steps, step)
	}

	res.Message = "limite de passos excedido (gramática possivelmente recursiva à esquerda)"
	return res
}

// expectedTerminals lista, na ordem das colunas da tabela, os terminais (e '$')
// para os quais a linha do não-terminal possui produção.
func expectedTerminals(a LL1Analysis, nt string) []string {
	var out []string
	for _, t := range append(append([]string{}, a.Grammar.Terminals...), EOF) {
		if len(a.Table[nt][t]) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// joinOr formata símbolos como "`a`, `b` ou `c`".
func joinOr(items []string) string {
	q := make([]string, len(items))
	for i, it := range items {
		q[i] = "`" + it + "`"
	}
	if len(q) <= 1 {
		return strings.Join(q, "")
	}
	return strings.Join(q[:len(q)-1], ", ") + " ou " + q[len(q)-1]
}

// failTrace registra o passo de erro e preenche o diagnóstico do resultado.
func failTrace(res TraceResult, step TraceStep, pos int, expected []string, detail string) TraceResult {
	step.Kind = TraceError
	step.Message = detail
	res.Steps = append(res.Steps, step)
	res.ErrorPos = pos + 1
	res.Found = step.Lookahead
	res.Expected = expected
	res.Message = fmt.Sprintf("erro sintático na posição %d: %s", res.ErrorPos, detail)
	return res
}
