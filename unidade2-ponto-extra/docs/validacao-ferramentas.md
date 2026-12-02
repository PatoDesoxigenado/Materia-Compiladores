# Guia de Validação Formal — 2ª Unidade

Este documento reúne as ferramentas externas recomendadas para conferir **100%** das resoluções teóricas e dos programas em Go dos dois trabalhos da 2ª unidade.

---

## 1. Análise Léxica (Regex → AFN Thompson → AFD)

### Ferramentas Recomendadas
- **JFLAP** (obrigatório para os diagramas passo a passo da Questão 2 e conversão AFN → AFD da Questão 3).
- **CyberZHG Toolbox** (conferência instantânea):
  - Regex → NFA (Thompson): <https://cyberzhg.github.io/toolbox/regex2nfa>
  - Regex → DFA: <https://cyberzhg.github.io/toolbox/regex2dfa>
  - Min-DFA: <https://cyberzhg.github.io/toolbox/min_dfa>
- **Regex101** (flavor **Golang / RE2**): <https://regex101.com/>

### Notas sobre o Enunciado
- O enunciado exige vírgula após o sobrenome (`XXXXXX, X.`). No exemplo `ALVES FILHO S. et al.` falta a vírgula tipograficamente; na especificação formal, a vírgula é obrigatória (`ALVES FILHO, S. et al.`).
- No exemplo `SOUZA, J. da S e.` há um `S` sem ponto antes de `e.`; a especificação diz que iniciais têm ponto e infixos antes do sobrenome levam ponto (`SOUZA, J. da S. e.`). O validador em Go deve documentar e tratar ambos os detalhes com clareza.

---

## 2. Análise Sintática Descendente LL(1)

### Ferramentas Recomendadas
- **Grammophone**: <https://mdaines.github.io/grammophone/> (verificação de recursão à esquerda, fatoração e propriedades LL(1)).
- **Princeton LL(1) Parser Visualizer**: <https://jsmachines.sourceforge.net/machines/ll1.html> (cálculo automático de `NULLABLE`, `FIRST`, `FOLLOW`, Tabela LL(1) e simulação passo a passo).
- **JFLAP**: modo *LL(1) Parse Table* e *LL(1) Parsing* (deixar o lado direito vazio para representar $\lambda$).

### Gramática Transformada (pronta para colar nas ferramentas)
```text
S  -> a [ A ] S'
S' -> [ A ] S' |
A  -> B | S
B  -> C B'
B' -> : C |
C  -> c |
```

### Conjuntos de Referência
- **NULLABLE:** `S'`, `A`, `B`, `B'`, `C` (`S` **não** é nullable).
- **FIRST:**
  - `FIRST(S)  = { a }`
  - `FIRST(S') = { [, λ }`
  - `FIRST(A)  = { a, c, :, λ }`
  - `FIRST(B)  = { c, :, λ }`
  - `FIRST(B') = { :, λ }`
  - `FIRST(C)  = { c, λ }`
- **FOLLOW:**
  - `FOLLOW(S)  = { $, ] }`
  - `FOLLOW(S') = { $, ] }`
  - `FOLLOW(A)  = { ] }`
  - `FOLLOW(B)  = { ] }`
  - `FOLLOW(B') = { ] }`
  - `FOLLOW(C)  = { :, ] }`

### Tabela LL(1) (sem conflitos — Gramática é LL(1))
| Não-Terminal | `a` | `c` | `[` | `]` | `:` | `$` |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **`S`** | `S -> a [ A ] S'` | — | — | — | — | — |
| **`S'`** | — | — | `S' -> [ A ] S'` | `S' -> λ` | — | `S' -> λ` |
| **`A`** | `A -> S` | `A -> B` | — | `A -> B` | `A -> B` | — |
| **`B`** | — | `B -> C B'` | — | `B -> C B'` | `B -> C B'` | — |
| **`B'`** | — | — | — | `B' -> λ` | `B' -> : C` | — |
| **`C`** | — | `C -> c` | — | `C -> λ` | `C -> λ` | — |

### Cadeias de Teste (>= 8 caracteres)
- **Aceita (9 caracteres):** `a[c:c][c]`
- **Erro no 6º caractere (8 caracteres):** `a[c:c:c]` (o 6º caractere é `:`, mas `B' -> : C` já foi consumido e `FOLLOW(B) = { ] }`, esperando `]`).
