# Resolução — Trabalho 2ª Unidade: Análise Sintática Descendente

**Disciplina:** Compiladores e Paradigmas de Programação — 2026.2 (UERN / FANAT / DI)  
**Arquivo JFLAP gerado:** [`jflap/gramatica_ll1.jff`](jflap/gramatica_ll1.jff) *(no JFLAP, `T` representa `S'` e `U` representa `B'`, pois o JFLAP usa não-terminais de 1 letra maiúscula).*

### Gramática Original
$$
\begin{aligned}
S &\to S [ A ] \mid a [ A ] \\
A &\to B \mid S \\
B &\to C : C \mid C \\
C &\to c \mid \lambda
\end{aligned}
$$

---

## Questão 1 — Remoção de Recursão à Esquerda e Fatoração à Esquerda

### 1.1 Verificação de Problemas na Gramática Original
1. **Recursão à esquerda direta em $S$:**
   Na produção $S \to S [ A ] \mid a [ A ]$, o símbolo $S$ aparece como primeiro símbolo do lado direito.
   - Aplicando a regra padrão ($X \to X\alpha \mid \beta \implies X \to \beta X',\; X' \to \alpha X' \mid \lambda$) com $\alpha = [ A ]$ e $\beta = a [ A ]$:
     $$S \to a [ A ] S'$$
     $$S' \to [ A ] S' \mid \lambda$$
2. **Recursão à esquerda indireta:**
   Após eliminar a recursão em $S$, temos $\text{FIRST}(S) = \{a\}$, $A \to B \mid S$ (não deriva $A$ à esquerda), $B \to C : C \mid C$ e $C \to c \mid \lambda$. Portanto, **não há recursão à esquerda indireta**.
3. **Fatoração à esquerda em $B$:**
   Na produção $B \to C : C \mid C$, ambas as alternativas compartilham o prefixo comum $C$.
   - Aplicando fatoração à esquerda ($X \to \alpha\beta_1 \mid \alpha\beta_2 \implies X \to \alpha X',\; X' \to \beta_1 \mid \beta_2$) com $\alpha = C$, $\beta_1 = : C$ e $\beta_2 = \lambda$:
     $$B \to C B'$$
     $$B' \to : C \mid \lambda$$

### 1.2 Gramática Transformada Final
$$
\begin{aligned}
S  &\to a [ A ] S' \\
S' &\to [ A ] S' \mid \lambda \\
A  &\to B \mid S \\
B  &\to C B' \\
B' &\to : C \mid \lambda \\
C  &\to c \mid \lambda
\end{aligned}
$$

---

## Questão 2 — Conjuntos `NULLABLE`, `FIRST` e `FOLLOW`

### 2.1 Conjunto `NULLABLE`
- $C \to \lambda \implies \text{NULLABLE}(C) = \text{Verdadeiro}$
- $B' \to \lambda \implies \text{NULLABLE}(B') = \text{Verdadeiro}$
- $B \to C B'$ (ambos anuláveis) $\implies \text{NULLABLE}(B) = \text{Verdadeiro}$
- $A \to B \mid S$ ($B$ é anulável) $\implies \text{NULLABLE}(A) = \text{Verdadeiro}$
- $S' \to \lambda \implies \text{NULLABLE}(S') = \text{Verdadeiro}$
- $S \to a [ A ] S'$ (começa pelo terminal `a`) $\implies \text{NULLABLE}(S) = \text{Falso}$

### 2.2 Conjunto `FIRST`
- $\text{FIRST}(C) = \{c, \lambda\}$
- $\text{FIRST}(B') = \{:, \lambda\}$
- $\text{FIRST}(B) = (\text{FIRST}(C) \setminus \{\lambda\}) \cup \text{FIRST}(B') = \{c, :, \lambda\}$
- $\text{FIRST}(S) = \{a\}$
- $\text{FIRST}(S') = \{[, \lambda\}$
- $\text{FIRST}(A) = \text{FIRST}(B) \cup \text{FIRST}(S) = \{a, c, :, \lambda\}$

### 2.3 Conjunto `FOLLOW`
1. Como $S$ é o símbolo inicial: $\$ \in \text{FOLLOW}(S)$.
2. De $S \to a [ A ] S'$:
   - `]` segue $A \implies ] \in \text{FOLLOW}(A)$.
   - $S'$ está no final de $S \implies \text{FOLLOW}(S) \subseteq \text{FOLLOW}(S')$.
3. De $S' \to [ A ] S'$:
   - `]` segue $A \implies ] \in \text{FOLLOW}(A)$.
4. De $A \to B \mid S$:
   - $\text{FOLLOW}(A) \subseteq \text{FOLLOW}(B) \implies ] \in \text{FOLLOW}(B)$.
   - $\text{FOLLOW}(A) \subseteq \text{FOLLOW}(S) \implies ] \in \text{FOLLOW}(S)$, e por propagação $] \in \text{FOLLOW}(S')$.
5. De $B \to C B'$:
   - $\text{FIRST}(B') \setminus \{\lambda\} = \{:\} \subseteq \text{FOLLOW}(C)$.
   - Como $B'$ é anulável, $\text{FOLLOW}(B) \subseteq \text{FOLLOW}(C) \implies ] \in \text{FOLLOW}(C)$.
   - $\text{FOLLOW}(B) \subseteq \text{FOLLOW}(B') \implies ] \in \text{FOLLOW}(B')$.
6. De $B' \to : C$:
   - $\text{FOLLOW}(B') \subseteq \text{FOLLOW}(C) \implies ] \in \text{FOLLOW}(C)$.

### 2.4 Resumo Tabular

| Não-Terminal | `NULLABLE` | `FIRST` | `FOLLOW` |
| :---: | :---: | :--- | :--- |
| $S$ | Não | $\{a\}$ | $\{\$, ]\}$ |
| $S'$ | Sim | $\{[, \lambda\}$ | $\{\$, ]\}$ |
| $A$ | Sim | $\{a, c, :, \lambda\}$ | $\{]\}$ |
| $B$ | Sim | $\{c, :, \lambda\}$ | $\{]\}$ |
| $B'$ | Sim | $\{:, \lambda\}$ | $\{]\}$ |
| $C$ | Sim | $\{c, \lambda\}$ | $\{:, ]\}$ |

---

## Questão 3 — Tabela LL(1) e Verificação

Para cada produção $X \to \alpha$:
- Inserimos $X \to \alpha$ em $M[X, t]$ para todo $t \in \text{FIRST}(\alpha) \setminus \{\lambda\}$.
- Se $\alpha \Rightarrow^* \lambda$, inserimos $X \to \alpha$ em $M[X, t]$ para todo $t \in \text{FOLLOW}(X)$.

| Não-Terminal | `a` | `c` | `[` | `]` | `:` | `$` |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **$S$** | $S \to a [ A ] S'$ | — | — | — | — | — |
| **$S'$** | — | — | $S' \to [ A ] S'$ | $S' \to \lambda$ | — | $S' \to \lambda$ |
| **$A$** | $A \to S$ | $A \to B$ | — | $A \to B$ | $A \to B$ | — |
| **$B$** | — | $B \to C B'$ | — | $B \to C B'$ | $B \to C B'$ | — |
| **$B'$** | — | — | — | $B' \to \lambda$ | $B' \to : C$ | — |
| **$C$** | — | $C \to c$ | — | $C \to \lambda$ | $C \to \lambda$ | — |

### A gramática é LL(1)?
**Sim, a gramática transformada É LL(1).**

**Justificativa:**
1. Não possui recursão à esquerda e está fatorada à esquerda.
2. Nenhuma célula $M[X, t]$ da tabela possui mais de uma produção (0 conflitos FIRST/FIRST e 0 conflitos FIRST/FOLLOW):
   - Em $S'$: $\{[\} \cap \{\$, ]\} = \emptyset$.
   - Em $A$: $\text{FIRST}(S) = \{a\}$ e $(\text{FIRST}(B) \setminus \{\lambda\}) \cup \text{FOLLOW}(A) = \{c, :, ]\}$, conjuntos disjuntos.
   - Em $B'$: $\{:\} \cap \{]\} = \emptyset$.
   - Em $C$: $\{c\} \cap \{:, ]\} = \emptyset$.

---

## Questão 4 — Duas Expressões ($\ge 8$ caracteres) e Reconhecimento pela Tabela LL(1)

### 4.1 Expressão 1 — Aceita (9 caracteres): `a[c:c][c]`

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

### 4.2 Expressão 2 — Erro no 6º Caractere (8 caracteres): `a[c:c:c]`

Posições da cadeia: `1:a`, `2:[`, `3:c`, `4::`, `5:c`, **`6::`**, `7:c`, `8:]`.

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

**Conclusão:** a cadeia é **rejeitada exatamente no 6º caractere (`:`)**, pois `B` admite no máximo um operador `:` (`C : C`).
