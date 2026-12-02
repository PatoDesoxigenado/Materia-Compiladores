package parser

import (
	"fmt"
	"strings"
)

// StepEvent descreve um passo executado pelo analisador descendente recursivo.
// Pode ser consumido por observadores externos (ex.: registro de traço da Issue #10).
type StepEvent struct {
	Index       int
	NonTerminal string
	Lookahead   string
	Remaining   string
	Action      string
}

// StepObserver recebe cada evento de derivação/consumo durante o parsing.
type StepObserver func(event StepEvent)

// ParseResult representa o resultado final da análise sintática descendente recursiva.
type ParseResult struct {
	Input    string
	Accepted bool
	ErrorPos int      // Posição 1-based do caractere onde ocorreu o erro (0 se aceita)
	Found    string   // Símbolo encontrado na posição do erro
	Expected []string // Símbolos esperados pela tabela LL(1)
	Message  string
}

type recursiveDescentParser struct {
	input    []rune
	pos      int
	stepIdx  int
	observer StepObserver
	errPos   int
	found    string
	expected []string
	errMsg   string
}

// Parse analisa a cadeia de entrada usando o analisador descendente recursivo
// construído diretamente a partir da tabela LL(1).
func Parse(input string) ParseResult {
	return ParseWithObserver(input, nil)
}

// ParseWithObserver executa o analisador descendente recursivo notificando o
// observador opcional a cada aplicação de produção ou consumo de terminal.
func ParseWithObserver(input string, observer StepObserver) ParseResult {
	// Remove espaços em branco eventualmente inseridos para legibilidade.
	cleaned := strings.ReplaceAll(input, " ", "")
	p := &recursiveDescentParser{
		input:    []rune(cleaned),
		observer: observer,
	}

	if ok := p.parseS(); !ok {
		return ParseResult{
			Input:    input,
			Accepted: false,
			ErrorPos: p.errPos,
			Found:    p.found,
			Expected: p.expected,
			Message:  p.errMsg,
		}
	}

	if p.lookahead() != EOF {
		p.fail("S", []string{EOF})
		return ParseResult{
			Input:    input,
			Accepted: false,
			ErrorPos: p.errPos,
			Found:    p.found,
			Expected: p.expected,
			Message:  p.errMsg,
		}
	}

	p.emit("S", "ACEITA (fim de entrada '$')")
	return ParseResult{
		Input:    input,
		Accepted: true,
		Message:  "cadeia aceita pela gramática LL(1)",
	}
}

func (p *recursiveDescentParser) lookahead() string {
	if p.pos >= len(p.input) {
		return EOF
	}
	return string(p.input[p.pos])
}

func (p *recursiveDescentParser) remaining() string {
	if p.pos >= len(p.input) {
		return EOF
	}
	return string(p.input[p.pos:]) + EOF
}

func (p *recursiveDescentParser) emit(nt, action string) {
	if p.observer == nil {
		return
	}
	p.stepIdx++
	p.observer(StepEvent{
		Index:       p.stepIdx,
		NonTerminal: nt,
		Lookahead:   p.lookahead(),
		Remaining:   p.remaining(),
		Action:      action,
	})
}

func (p *recursiveDescentParser) fail(nt string, expected []string) bool {
	p.errPos = p.pos + 1 // posição 1-based
	p.found = p.lookahead()
	p.expected = expected
	p.errMsg = fmt.Sprintf(
		"erro sintático na posição %d (regra %s): encontrado %q, esperado %s",
		p.errPos,
		nt,
		p.found,
		strings.Join(expected, " ou "),
	)
	p.emit(nt, "ERRO: "+p.errMsg)
	return false
}

func (p *recursiveDescentParser) match(nt, expected string) bool {
	if p.lookahead() != expected {
		return p.fail(nt, []string{expected})
	}
	p.emit(nt, fmt.Sprintf("match(%q)", expected))
	p.pos++
	return true
}

// S -> a [ A ] S'   (M[S, a])
func (p *recursiveDescentParser) parseS() bool {
	if p.lookahead() == "a" {
		p.emit("S", "S -> a [ A ] S'")
		if !p.match("S", "a") {
			return false
		}
		if !p.match("S", "[") {
			return false
		}
		if !p.parseA() {
			return false
		}
		if !p.match("S", "]") {
			return false
		}
		return p.parseSPrime()
	}
	return p.fail("S", []string{"a"})
}

// S' -> [ A ] S'    (M[S', [])
// S' -> λ           (M[S', ]], M[S', $])
func (p *recursiveDescentParser) parseSPrime() bool {
	switch p.lookahead() {
	case "[":
		p.emit("S'", "S' -> [ A ] S'")
		if !p.match("S'", "[") {
			return false
		}
		if !p.parseA() {
			return false
		}
		if !p.match("S'", "]") {
			return false
		}
		return p.parseSPrime()
	case "]", EOF:
		p.emit("S'", "S' -> λ")
		return true
	default:
		return p.fail("S'", []string{"[", "]", EOF})
	}
}

// A -> S            (M[A, a])
// A -> B            (M[A, c], M[A, :], M[A, ]])
func (p *recursiveDescentParser) parseA() bool {
	switch p.lookahead() {
	case "a":
		p.emit("A", "A -> S")
		return p.parseS()
	case "c", ":", "]":
		p.emit("A", "A -> B")
		return p.parseB()
	default:
		return p.fail("A", []string{"a", "c", ":", "]"})
	}
}

// B -> C B'         (M[B, c], M[B, :], M[B, ]])
func (p *recursiveDescentParser) parseB() bool {
	switch p.lookahead() {
	case "c", ":", "]":
		p.emit("B", "B -> C B'")
		if !p.parseC() {
			return false
		}
		return p.parseBPrime()
	default:
		return p.fail("B", []string{"c", ":", "]"})
	}
}

// B' -> : C         (M[B', :])
// B' -> λ           (M[B', ]])
func (p *recursiveDescentParser) parseBPrime() bool {
	switch p.lookahead() {
	case ":":
		p.emit("B'", "B' -> : C")
		if !p.match("B'", ":") {
			return false
		}
		return p.parseC()
	case "]":
		p.emit("B'", "B' -> λ")
		return true
	default:
		return p.fail("B'", []string{":", "]"})
	}
}

// C -> c            (M[C, c])
// C -> λ            (M[C, :], M[C, ]])
func (p *recursiveDescentParser) parseC() bool {
	switch p.lookahead() {
	case "c":
		p.emit("C", "C -> c")
		return p.match("C", "c")
	case ":", "]":
		p.emit("C", "C -> λ")
		return true
	default:
		return p.fail("C", []string{"c", ":", "]"})
	}
}
