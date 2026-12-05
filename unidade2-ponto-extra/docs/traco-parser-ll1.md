# Traço Passo a Passo do Parser LL(1) — Exemplos de Execução (Issue #10)

Este documento complementa [`02-analise-sintatica-ll1.md`](../../unidade2-teorica/02-analise-sintatica-ll1.md) (Questão 4) com a **implementação em Go** do reconhecimento dirigido por tabela e com exemplos de execução válidos e inválidos. Gramática, FIRST/FOLLOW e tabela LL(1) são **exatamente** os da resolução teórica (`parser.DefaultGrammar()` + `parser.AnalyzeLL1`).

Há **dois traços complementares**, ambos gerados pelo código:

1. **Traço da pilha** (`-engine pilha`, padrão): parser preditivo dirigido pela tabela LL(1) — colunas `Passo | Pilha | Entrada Restante | Ação`, exatamente como na Questão 4 da resolução teórica.
2. **Traço do descendente recursivo** (`-engine recursivo`): consumidor de `StepObserver` plugado em `parser.ParseWithObserver` — colunas `Passo | Regra | Lookahead | Restante | Ação`.

> As tabelas das seções de exemplos abaixo são **geradas pelo código** (`-format markdown`). O teste `TestDocsMatchGeneratedTrace` falha se este arquivo ou a Questão 4 do `.md` teórico divergirem da saída do programa.

## Como executar

```bash
cd unidade2-ponto-extra

# Catálogo completo (4 cadeias aceitas + 6 rejeitadas), traço da pilha no terminal
go run ./cmd/compiladores -mode traco

# Mesmo catálogo, traço do descendente recursivo (StepObserver)
go run ./cmd/compiladores -mode traco -engine recursivo

# Traço do descendente recursivo das duas cadeias do enunciado
go run ./cmd/compiladores -mode sintatica -trace

# Cobertura das 10 produções pelo catálogo
go run ./cmd/compiladores -mode cobertura

# Uma cadeia específica
go run ./cmd/compiladores -mode traco -input 'a[c:c:c]'

# Mesma saída em Markdown (formato idêntico ao da resolução teórica)
go run ./cmd/compiladores -mode traco -format markdown                      # (ou -engine recursivo)
go run ./cmd/compiladores -mode cobertura -format markdown

# Validação (exigida pelo CONTRIBUTING.md)
go vet ./...
go test -v ./...
```

Espaços na cadeia são ignorados (`a [ c : c ]` ≡ `a[c:c]`) e as posições de erro são contadas sobre a cadeia sem espaços.

## Algoritmo (análise preditiva com pilha)

Pilha inicial `S $` (**topo à esquerda**) e entrada `cadeia$`. A cada passo, com `X` no topo e `a` como símbolo de entrada:

| Situação | Ação registrada no traço |
| :--- | :--- |
| `X = $` e `a = $` | **ACEITA** |
| `X` terminal e `X = a` | `Consome a` (desempilha e avança a entrada) |
| `X` terminal e `X ≠ a` | **ERRO**: topo da pilha espera `X`, mas a entrada é `a` |
| `X` não-terminal e `M[X, a]` vazia | **ERRO**: célula vazia; lista os terminais esperados (linha `X` da tabela) |
| `X` não-terminal e `M[X, a] = X → α` | `Aplicar X -> α` (desempilha `X` e empilha `α` invertido, de modo que o 1º símbolo de `α` fique no topo; se `α = λ`, apenas desempilha) |

Cada linha do traço guarda o estado **antes** da ação do passo (`Pilha | Entrada restante | Ação`). No erro, o diagnóstico informa a **posição 1-based**, o símbolo encontrado e os terminais esperados (`TraceResult.ErrorPos`, `Found`, `Expected`).

## Implementação

| Arquivo | Responsabilidade |
| :--- | :--- |
| `internal/parser/recursive_descent.go` | Descendente recursivo e `StepEvent`/`StepObserver`/`ParseWithObserver` (base do traço recursivo) |
| `internal/parser/trace.go` | `ParseTrace`/`ParseTraceWith` (traço da pilha) e `ObserverRecorder`/`RecursiveTrace`/`TraceRecursive` (consumidor de `StepObserver`) |
| `internal/parser/trace_format.go` | Formatadores de texto e Markdown compartilhados |
| `internal/parser/examples.go` | `DefaultExamples()` (entradas válidas e inválidas) e `ProductionCoverage` |
| `internal/parser/trace_test.go` | Testes de ambos os traços, da cobertura e da consistência com a documentação |
| `cmd/compiladores/main.go` | Modos `traco` (`-engine`, `-format`), `cobertura` e `sintatica -trace` |

Os dois traços são validados entre si: `TestTraceAgreesWithRecursiveDescent` e `TestRecursiveTraceAgreesWithStackTrace` garantem que aceitam/rejeitam as mesmas cadeias, apontam o mesmo ponto de erro e aplicam as mesmas produções.

## Exemplos de execução — traço da pilha

Os Exemplos 01 e 05 são as duas cadeias exigidas pelo enunciado (≥ 8 caracteres; a segunda com erro no 6º caractere). Os demais cobrem produções λ, aninhamento (`A -> S`) e os outros tipos de erro (célula vazia, fim de entrada prematuro, símbolo fora do alfabeto).

### Exemplo 01 — Aceita: `a[c:c][c]` (9 caracteres)

Cadeia aceita exigida pelo enunciado (≥ 8 caracteres): duas listas `[...]`, a primeira com `c : c`.

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[c:c][c]$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[c:c][c]$` | Consome `a` |
| 03 | `[ A ] S' $` | `[c:c][c]$` | Consome `[` |
| 04 | `A ] S' $` | `c:c][c]$` | Aplicar `A -> B` |
| 05 | `B ] S' $` | `c:c][c]$` | Aplicar `B -> C B'` |
| 06 | `C B' ] S' $` | `c:c][c]$` | Aplicar `C -> c` |
| 07 | `c B' ] S' $` | `c:c][c]$` | Consome `c` |
| 08 | `B' ] S' $` | `:c][c]$` | Aplicar `B' -> : C` |
| 09 | `: C ] S' $` | `:c][c]$` | Consome `:` |
| 10 | `C ] S' $` | `c][c]$` | Aplicar `C -> c` |
| 11 | `c ] S' $` | `c][c]$` | Consome `c` |
| 12 | `] S' $` | `][c]$` | Consome `]` |
| 13 | `S' $` | `[c]$` | Aplicar `S' -> [ A ] S'` |
| 14 | `[ A ] S' $` | `[c]$` | Consome `[` |
| 15 | `A ] S' $` | `c]$` | Aplicar `A -> B` |
| 16 | `B ] S' $` | `c]$` | Aplicar `B -> C B'` |
| 17 | `C B' ] S' $` | `c]$` | Aplicar `C -> c` |
| 18 | `c B' ] S' $` | `c]$` | Consome `c` |
| 19 | `B' ] S' $` | `]$` | Aplicar `B' -> λ` |
| 20 | `] S' $` | `]$` | Consome `]` |
| 21 | `S' $` | `$` | Aplicar `S' -> λ` |
| 22 | `$` | `$` | **ACEITA** |

**Conclusão:** cadeia aceita em 22 passos.

### Exemplo 02 — Aceita: `a[a[c]][:c]` (11 caracteres)

Aninhamento via `A -> S` e uso de `C -> λ` antes de `:` (lado esquerdo do `:` vazio).

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[a[c]][:c]$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[a[c]][:c]$` | Consome `a` |
| 03 | `[ A ] S' $` | `[a[c]][:c]$` | Consome `[` |
| 04 | `A ] S' $` | `a[c]][:c]$` | Aplicar `A -> S` |
| 05 | `S ] S' $` | `a[c]][:c]$` | Aplicar `S -> a [ A ] S'` |
| 06 | `a [ A ] S' ] S' $` | `a[c]][:c]$` | Consome `a` |
| 07 | `[ A ] S' ] S' $` | `[c]][:c]$` | Consome `[` |
| 08 | `A ] S' ] S' $` | `c]][:c]$` | Aplicar `A -> B` |
| 09 | `B ] S' ] S' $` | `c]][:c]$` | Aplicar `B -> C B'` |
| 10 | `C B' ] S' ] S' $` | `c]][:c]$` | Aplicar `C -> c` |
| 11 | `c B' ] S' ] S' $` | `c]][:c]$` | Consome `c` |
| 12 | `B' ] S' ] S' $` | `]][:c]$` | Aplicar `B' -> λ` |
| 13 | `] S' ] S' $` | `]][:c]$` | Consome `]` |
| 14 | `S' ] S' $` | `][:c]$` | Aplicar `S' -> λ` |
| 15 | `] S' $` | `][:c]$` | Consome `]` |
| 16 | `S' $` | `[:c]$` | Aplicar `S' -> [ A ] S'` |
| 17 | `[ A ] S' $` | `[:c]$` | Consome `[` |
| 18 | `A ] S' $` | `:c]$` | Aplicar `A -> B` |
| 19 | `B ] S' $` | `:c]$` | Aplicar `B -> C B'` |
| 20 | `C B' ] S' $` | `:c]$` | Aplicar `C -> λ` |
| 21 | `B' ] S' $` | `:c]$` | Aplicar `B' -> : C` |
| 22 | `: C ] S' $` | `:c]$` | Consome `:` |
| 23 | `C ] S' $` | `c]$` | Aplicar `C -> c` |
| 24 | `c ] S' $` | `c]$` | Consome `c` |
| 25 | `] S' $` | `]$` | Consome `]` |
| 26 | `S' $` | `$` | Aplicar `S' -> λ` |
| 27 | `$` | `$` | **ACEITA** |

**Conclusão:** cadeia aceita em 27 passos.

### Exemplo 03 — Aceita: `a[]` (3 caracteres)

Menor cadeia da linguagem: `A -> B -> C B'` derivando apenas λ.

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[]$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[]$` | Consome `a` |
| 03 | `[ A ] S' $` | `[]$` | Consome `[` |
| 04 | `A ] S' $` | `]$` | Aplicar `A -> B` |
| 05 | `B ] S' $` | `]$` | Aplicar `B -> C B'` |
| 06 | `C B' ] S' $` | `]$` | Aplicar `C -> λ` |
| 07 | `B' ] S' $` | `]$` | Aplicar `B' -> λ` |
| 08 | `] S' $` | `]$` | Consome `]` |
| 09 | `S' $` | `$` | Aplicar `S' -> λ` |
| 10 | `$` | `$` | **ACEITA** |

**Conclusão:** cadeia aceita em 10 passos.

### Exemplo 04 — Aceita: `a[:][c:]` (8 caracteres)

`C -> λ` nos dois lados do `:` (primeira lista) e à direita do `:` (segunda lista).

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[:][c:]$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[:][c:]$` | Consome `a` |
| 03 | `[ A ] S' $` | `[:][c:]$` | Consome `[` |
| 04 | `A ] S' $` | `:][c:]$` | Aplicar `A -> B` |
| 05 | `B ] S' $` | `:][c:]$` | Aplicar `B -> C B'` |
| 06 | `C B' ] S' $` | `:][c:]$` | Aplicar `C -> λ` |
| 07 | `B' ] S' $` | `:][c:]$` | Aplicar `B' -> : C` |
| 08 | `: C ] S' $` | `:][c:]$` | Consome `:` |
| 09 | `C ] S' $` | `][c:]$` | Aplicar `C -> λ` |
| 10 | `] S' $` | `][c:]$` | Consome `]` |
| 11 | `S' $` | `[c:]$` | Aplicar `S' -> [ A ] S'` |
| 12 | `[ A ] S' $` | `[c:]$` | Consome `[` |
| 13 | `A ] S' $` | `c:]$` | Aplicar `A -> B` |
| 14 | `B ] S' $` | `c:]$` | Aplicar `B -> C B'` |
| 15 | `C B' ] S' $` | `c:]$` | Aplicar `C -> c` |
| 16 | `c B' ] S' $` | `c:]$` | Consome `c` |
| 17 | `B' ] S' $` | `:]$` | Aplicar `B' -> : C` |
| 18 | `: C ] S' $` | `:]$` | Consome `:` |
| 19 | `C ] S' $` | `]$` | Aplicar `C -> λ` |
| 20 | `] S' $` | `]$` | Consome `]` |
| 21 | `S' $` | `$` | Aplicar `S' -> λ` |
| 22 | `$` | `$` | **ACEITA** |

**Conclusão:** cadeia aceita em 22 passos.

### Exemplo 05 — Rejeitada: `a[c:c:c]` (8 caracteres)

Cadeia rejeitada exigida pelo enunciado (≥ 8 caracteres): erro no 6º caractere, pois `B` admite no máximo um `:`.

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[c:c:c]$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[c:c:c]$` | Consome `a` |
| 03 | `[ A ] S' $` | `[c:c:c]$` | Consome `[` |
| 04 | `A ] S' $` | `c:c:c]$` | Aplicar `A -> B` |
| 05 | `B ] S' $` | `c:c:c]$` | Aplicar `B -> C B'` |
| 06 | `C B' ] S' $` | `c:c:c]$` | Aplicar `C -> c` |
| 07 | `c B' ] S' $` | `c:c:c]$` | Consome `c` |
| 08 | `B' ] S' $` | `:c:c]$` | Aplicar `B' -> : C` |
| 09 | `: C ] S' $` | `:c:c]$` | Consome `:` |
| 10 | `C ] S' $` | `c:c]$` | Aplicar `C -> c` |
| 11 | `c ] S' $` | `c:c]$` | Consome `c` |
| 12 | `] S' $` | `:c]$` | **ERRO SINTÁTICO no 6º caractere:** topo da pilha espera `]`, mas o símbolo de entrada é `:` |

**Conclusão:** cadeia rejeitada no 6º caractere (`:`); a tabela esperava `]`.

### Exemplo 06 — Rejeitada: `[c:c][c]` (8 caracteres)

Não começa com `a`: a linha de `S` não tem produção para `[` (célula vazia).

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `[c:c][c]$` | **ERRO SINTÁTICO no 1º caractere:** `M[S, []` está vazia: esperado `a` |

**Conclusão:** cadeia rejeitada no 1º caractere (`[`); a tabela esperava `a`.

### Exemplo 07 — Rejeitada: `a[c:c` (5 caracteres)

Entrada termina antes do `]` de fechamento: o topo `]` encontra `$`.

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[c:c$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[c:c$` | Consome `a` |
| 03 | `[ A ] S' $` | `[c:c$` | Consome `[` |
| 04 | `A ] S' $` | `c:c$` | Aplicar `A -> B` |
| 05 | `B ] S' $` | `c:c$` | Aplicar `B -> C B'` |
| 06 | `C B' ] S' $` | `c:c$` | Aplicar `C -> c` |
| 07 | `c B' ] S' $` | `c:c$` | Consome `c` |
| 08 | `B' ] S' $` | `:c$` | Aplicar `B' -> : C` |
| 09 | `: C ] S' $` | `:c$` | Consome `:` |
| 10 | `C ] S' $` | `c$` | Aplicar `C -> c` |
| 11 | `c ] S' $` | `c$` | Consome `c` |
| 12 | `] S' $` | `$` | **ERRO SINTÁTICO na posição 6 (fim da entrada):** topo da pilha espera `]`, mas o símbolo de entrada é `$` |

**Conclusão:** cadeia rejeitada na posição 6 (fim da entrada); a tabela esperava `]`.

### Exemplo 08 — Rejeitada: `a[c]c` (5 caracteres)

Símbolo extra após a lista: `M[S', c]` é uma célula vazia (só `[`, `]` ou `$` podem seguir).

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[c]c$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[c]c$` | Consome `a` |
| 03 | `[ A ] S' $` | `[c]c$` | Consome `[` |
| 04 | `A ] S' $` | `c]c$` | Aplicar `A -> B` |
| 05 | `B ] S' $` | `c]c$` | Aplicar `B -> C B'` |
| 06 | `C B' ] S' $` | `c]c$` | Aplicar `C -> c` |
| 07 | `c B' ] S' $` | `c]c$` | Consome `c` |
| 08 | `B' ] S' $` | `]c$` | Aplicar `B' -> λ` |
| 09 | `] S' $` | `]c$` | Consome `]` |
| 10 | `S' $` | `c$` | **ERRO SINTÁTICO no 5º caractere:** `M[S', c]` está vazia: esperado `[`, `]` ou `$` |

**Conclusão:** cadeia rejeitada no 5º caractere (`c`); a tabela esperava `[`, `]` ou `$`.

### Exemplo 09 — Rejeitada: `a[cc]` (5 caracteres)

Dois `c` seguidos: após `C -> c`, `M[B', c]` é uma célula vazia.

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[cc]$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[cc]$` | Consome `a` |
| 03 | `[ A ] S' $` | `[cc]$` | Consome `[` |
| 04 | `A ] S' $` | `cc]$` | Aplicar `A -> B` |
| 05 | `B ] S' $` | `cc]$` | Aplicar `B -> C B'` |
| 06 | `C B' ] S' $` | `cc]$` | Aplicar `C -> c` |
| 07 | `c B' ] S' $` | `cc]$` | Consome `c` |
| 08 | `B' ] S' $` | `c]$` | **ERRO SINTÁTICO no 4º caractere:** `M[B', c]` está vazia: esperado `]` ou `:` |

**Conclusão:** cadeia rejeitada no 4º caractere (`c`); a tabela esperava `]` ou `:`.

### Exemplo 10 — Rejeitada: `a[x]` (4 caracteres)

Símbolo fora do alfabeto da gramática: `M[A, x]` não existe.

| Passo | Pilha (topo à esquerda) | Entrada Restante | Ação / Produção Aplicada |
| :---: | :--- | :--- | :--- |
| 01 | `S $` | `a[x]$` | Aplicar `S -> a [ A ] S'` |
| 02 | `a [ A ] S' $` | `a[x]$` | Consome `a` |
| 03 | `[ A ] S' $` | `[x]$` | Consome `[` |
| 04 | `A ] S' $` | `x]$` | **ERRO SINTÁTICO no 3º caractere:** `M[A, x]` está vazia: esperado `a`, `c`, `]` ou `:` (símbolo `x` fora do alfabeto `a`, `c`, `[`, `]` ou `:`) |

**Conclusão:** cadeia rejeitada no 3º caractere (`x`); a tabela esperava `a`, `c`, `]` ou `:`.

## Cobertura das produções

Cada uma das 10 produções da gramática transformada é aplicada por pelo menos um exemplo (`TestExamplesCoverAllProductions`). Números referem-se aos exemplos acima.

| Produção | Exemplos que a aplicam |
| :--- | :--- |
| `S -> a [ A ] S'` | 01, 02, 03, 04, 05, 07, 08, 09, 10 |
| `S' -> [ A ] S'` | 01, 02, 04 |
| `S' -> λ` | 01, 02, 03, 04 |
| `A -> B` | 01, 02, 03, 04, 05, 07, 08, 09 |
| `A -> S` | 02 |
| `B -> C B'` | 01, 02, 03, 04, 05, 07, 08, 09 |
| `B' -> : C` | 01, 02, 04, 05, 07 |
| `B' -> λ` | 01, 02, 03, 08 |
| `C -> c` | 01, 02, 04, 05, 07, 08, 09 |
| `C -> λ` | 02, 03, 04 |

## Exemplos de execução — traço do descendente recursivo (`StepObserver`)

Mesmas cadeias, agora registradas por `ObserverRecorder` via `parser.ParseWithObserver`. A coluna **Regra** é o não-terminal cuja função está executando; **Lookahead** é o próximo símbolo; **Restante** é a entrada ainda não consumida (com `$`).

### Exemplo 01 — Aceita: `a[c:c][c]` (9 caracteres)

Cadeia aceita exigida pelo enunciado (≥ 8 caracteres): duas listas `[...]`, a primeira com `c : c`.

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[c:c][c]$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[c:c][c]$` | `match("a")` |
| 03 | `S` | `[` | `[c:c][c]$` | `match("[")` |
| 04 | `A` | `c` | `c:c][c]$` | `A -> B` |
| 05 | `B` | `c` | `c:c][c]$` | `B -> C B'` |
| 06 | `C` | `c` | `c:c][c]$` | `C -> c` |
| 07 | `C` | `c` | `c:c][c]$` | `match("c")` |
| 08 | `B'` | `:` | `:c][c]$` | `B' -> : C` |
| 09 | `B'` | `:` | `:c][c]$` | `match(":")` |
| 10 | `C` | `c` | `c][c]$` | `C -> c` |
| 11 | `C` | `c` | `c][c]$` | `match("c")` |
| 12 | `S` | `]` | `][c]$` | `match("]")` |
| 13 | `S'` | `[` | `[c]$` | `S' -> [ A ] S'` |
| 14 | `S'` | `[` | `[c]$` | `match("[")` |
| 15 | `A` | `c` | `c]$` | `A -> B` |
| 16 | `B` | `c` | `c]$` | `B -> C B'` |
| 17 | `C` | `c` | `c]$` | `C -> c` |
| 18 | `C` | `c` | `c]$` | `match("c")` |
| 19 | `B'` | `]` | `]$` | `B' -> λ` |
| 20 | `S'` | `]` | `]$` | `match("]")` |
| 21 | `S'` | `$` | `$` | `S' -> λ` |
| 22 | `S` | `$` | `$` | **ACEITA** `(fim de entrada '$')` |

**Conclusão:** cadeia aceita em 22 passos.

### Exemplo 02 — Aceita: `a[a[c]][:c]` (11 caracteres)

Aninhamento via `A -> S` e uso de `C -> λ` antes de `:` (lado esquerdo do `:` vazio).

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[a[c]][:c]$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[a[c]][:c]$` | `match("a")` |
| 03 | `S` | `[` | `[a[c]][:c]$` | `match("[")` |
| 04 | `A` | `a` | `a[c]][:c]$` | `A -> S` |
| 05 | `S` | `a` | `a[c]][:c]$` | `S -> a [ A ] S'` |
| 06 | `S` | `a` | `a[c]][:c]$` | `match("a")` |
| 07 | `S` | `[` | `[c]][:c]$` | `match("[")` |
| 08 | `A` | `c` | `c]][:c]$` | `A -> B` |
| 09 | `B` | `c` | `c]][:c]$` | `B -> C B'` |
| 10 | `C` | `c` | `c]][:c]$` | `C -> c` |
| 11 | `C` | `c` | `c]][:c]$` | `match("c")` |
| 12 | `B'` | `]` | `]][:c]$` | `B' -> λ` |
| 13 | `S` | `]` | `]][:c]$` | `match("]")` |
| 14 | `S'` | `]` | `][:c]$` | `S' -> λ` |
| 15 | `S` | `]` | `][:c]$` | `match("]")` |
| 16 | `S'` | `[` | `[:c]$` | `S' -> [ A ] S'` |
| 17 | `S'` | `[` | `[:c]$` | `match("[")` |
| 18 | `A` | `:` | `:c]$` | `A -> B` |
| 19 | `B` | `:` | `:c]$` | `B -> C B'` |
| 20 | `C` | `:` | `:c]$` | `C -> λ` |
| 21 | `B'` | `:` | `:c]$` | `B' -> : C` |
| 22 | `B'` | `:` | `:c]$` | `match(":")` |
| 23 | `C` | `c` | `c]$` | `C -> c` |
| 24 | `C` | `c` | `c]$` | `match("c")` |
| 25 | `S'` | `]` | `]$` | `match("]")` |
| 26 | `S'` | `$` | `$` | `S' -> λ` |
| 27 | `S` | `$` | `$` | **ACEITA** `(fim de entrada '$')` |

**Conclusão:** cadeia aceita em 27 passos.

### Exemplo 03 — Aceita: `a[]` (3 caracteres)

Menor cadeia da linguagem: `A -> B -> C B'` derivando apenas λ.

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[]$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[]$` | `match("a")` |
| 03 | `S` | `[` | `[]$` | `match("[")` |
| 04 | `A` | `]` | `]$` | `A -> B` |
| 05 | `B` | `]` | `]$` | `B -> C B'` |
| 06 | `C` | `]` | `]$` | `C -> λ` |
| 07 | `B'` | `]` | `]$` | `B' -> λ` |
| 08 | `S` | `]` | `]$` | `match("]")` |
| 09 | `S'` | `$` | `$` | `S' -> λ` |
| 10 | `S` | `$` | `$` | **ACEITA** `(fim de entrada '$')` |

**Conclusão:** cadeia aceita em 10 passos.

### Exemplo 04 — Aceita: `a[:][c:]` (8 caracteres)

`C -> λ` nos dois lados do `:` (primeira lista) e à direita do `:` (segunda lista).

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[:][c:]$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[:][c:]$` | `match("a")` |
| 03 | `S` | `[` | `[:][c:]$` | `match("[")` |
| 04 | `A` | `:` | `:][c:]$` | `A -> B` |
| 05 | `B` | `:` | `:][c:]$` | `B -> C B'` |
| 06 | `C` | `:` | `:][c:]$` | `C -> λ` |
| 07 | `B'` | `:` | `:][c:]$` | `B' -> : C` |
| 08 | `B'` | `:` | `:][c:]$` | `match(":")` |
| 09 | `C` | `]` | `][c:]$` | `C -> λ` |
| 10 | `S` | `]` | `][c:]$` | `match("]")` |
| 11 | `S'` | `[` | `[c:]$` | `S' -> [ A ] S'` |
| 12 | `S'` | `[` | `[c:]$` | `match("[")` |
| 13 | `A` | `c` | `c:]$` | `A -> B` |
| 14 | `B` | `c` | `c:]$` | `B -> C B'` |
| 15 | `C` | `c` | `c:]$` | `C -> c` |
| 16 | `C` | `c` | `c:]$` | `match("c")` |
| 17 | `B'` | `:` | `:]$` | `B' -> : C` |
| 18 | `B'` | `:` | `:]$` | `match(":")` |
| 19 | `C` | `]` | `]$` | `C -> λ` |
| 20 | `S'` | `]` | `]$` | `match("]")` |
| 21 | `S'` | `$` | `$` | `S' -> λ` |
| 22 | `S` | `$` | `$` | **ACEITA** `(fim de entrada '$')` |

**Conclusão:** cadeia aceita em 22 passos.

### Exemplo 05 — Rejeitada: `a[c:c:c]` (8 caracteres)

Cadeia rejeitada exigida pelo enunciado (≥ 8 caracteres): erro no 6º caractere, pois `B` admite no máximo um `:`.

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[c:c:c]$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[c:c:c]$` | `match("a")` |
| 03 | `S` | `[` | `[c:c:c]$` | `match("[")` |
| 04 | `A` | `c` | `c:c:c]$` | `A -> B` |
| 05 | `B` | `c` | `c:c:c]$` | `B -> C B'` |
| 06 | `C` | `c` | `c:c:c]$` | `C -> c` |
| 07 | `C` | `c` | `c:c:c]$` | `match("c")` |
| 08 | `B'` | `:` | `:c:c]$` | `B' -> : C` |
| 09 | `B'` | `:` | `:c:c]$` | `match(":")` |
| 10 | `C` | `c` | `c:c]$` | `C -> c` |
| 11 | `C` | `c` | `c:c]$` | `match("c")` |
| 12 | `S` | `:` | `:c]$` | **ERRO:** `erro sintático na posição 6 (regra S): encontrado ":", esperado ]` |

**Conclusão:** cadeia rejeitada no 6º caractere (`:`); a tabela esperava `]`.

### Exemplo 06 — Rejeitada: `[c:c][c]` (8 caracteres)

Não começa com `a`: a linha de `S` não tem produção para `[` (célula vazia).

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `[` | `[c:c][c]$` | **ERRO:** `erro sintático na posição 1 (regra S): encontrado "[", esperado a` |

**Conclusão:** cadeia rejeitada no 1º caractere (`[`); a tabela esperava `a`.

### Exemplo 07 — Rejeitada: `a[c:c` (5 caracteres)

Entrada termina antes do `]` de fechamento: o topo `]` encontra `$`.

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[c:c$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[c:c$` | `match("a")` |
| 03 | `S` | `[` | `[c:c$` | `match("[")` |
| 04 | `A` | `c` | `c:c$` | `A -> B` |
| 05 | `B` | `c` | `c:c$` | `B -> C B'` |
| 06 | `C` | `c` | `c:c$` | `C -> c` |
| 07 | `C` | `c` | `c:c$` | `match("c")` |
| 08 | `B'` | `:` | `:c$` | `B' -> : C` |
| 09 | `B'` | `:` | `:c$` | `match(":")` |
| 10 | `C` | `c` | `c$` | `C -> c` |
| 11 | `C` | `c` | `c$` | `match("c")` |
| 12 | `S` | `$` | `$` | **ERRO:** `erro sintático na posição 6 (regra S): encontrado "$", esperado ]` |

**Conclusão:** cadeia rejeitada na posição 6 (fim da entrada); a tabela esperava `]`.

### Exemplo 08 — Rejeitada: `a[c]c` (5 caracteres)

Símbolo extra após a lista: `M[S', c]` é uma célula vazia (só `[`, `]` ou `$` podem seguir).

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[c]c$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[c]c$` | `match("a")` |
| 03 | `S` | `[` | `[c]c$` | `match("[")` |
| 04 | `A` | `c` | `c]c$` | `A -> B` |
| 05 | `B` | `c` | `c]c$` | `B -> C B'` |
| 06 | `C` | `c` | `c]c$` | `C -> c` |
| 07 | `C` | `c` | `c]c$` | `match("c")` |
| 08 | `B'` | `]` | `]c$` | `B' -> λ` |
| 09 | `S` | `]` | `]c$` | `match("]")` |
| 10 | `S'` | `c` | `c$` | **ERRO:** `erro sintático na posição 5 (regra S'): encontrado "c", esperado [ ou ] ou $` |

**Conclusão:** cadeia rejeitada no 5º caractere (`c`); a tabela esperava `[`, `]` ou `$`.

### Exemplo 09 — Rejeitada: `a[cc]` (5 caracteres)

Dois `c` seguidos: após `C -> c`, `M[B', c]` é uma célula vazia.

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[cc]$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[cc]$` | `match("a")` |
| 03 | `S` | `[` | `[cc]$` | `match("[")` |
| 04 | `A` | `c` | `cc]$` | `A -> B` |
| 05 | `B` | `c` | `cc]$` | `B -> C B'` |
| 06 | `C` | `c` | `cc]$` | `C -> c` |
| 07 | `C` | `c` | `cc]$` | `match("c")` |
| 08 | `B'` | `c` | `c]$` | **ERRO:** `erro sintático na posição 4 (regra B'): encontrado "c", esperado : ou ]` |

**Conclusão:** cadeia rejeitada no 4º caractere (`c`); a tabela esperava `:` ou `]`.

### Exemplo 10 — Rejeitada: `a[x]` (4 caracteres)

Símbolo fora do alfabeto da gramática: `M[A, x]` não existe.

| Passo | Regra | Lookahead | Restante | Ação |
| :---: | :---: | :---: | :--- | :--- |
| 01 | `S` | `a` | `a[x]$` | `S -> a [ A ] S'` |
| 02 | `S` | `a` | `a[x]$` | `match("a")` |
| 03 | `S` | `[` | `[x]$` | `match("[")` |
| 04 | `A` | `x` | `x]$` | **ERRO:** `erro sintático na posição 3 (regra A): encontrado "x", esperado a ou c ou : ou ]` |

**Conclusão:** cadeia rejeitada no 3º caractere (`x`); a tabela esperava `a`, `c`, `:` ou `]`.
