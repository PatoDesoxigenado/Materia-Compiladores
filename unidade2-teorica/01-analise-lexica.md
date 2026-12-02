# Resolução — Trabalho 2ª Unidade: Análise Léxica

**Disciplina:** Compiladores e Paradigmas de Programação — 2026.2 (UERN / FANAT / DI)  
**Arquivos JFLAP gerados:** [`jflap/afn_thompson.jff`](jflap/afn_thompson.jff) e [`jflap/afd_referencias.jff`](jflap/afd_referencias.jff)

---

## Questão 1 — Expressão Regular e Duas Listas de Referências

### 1.1 Definições Regulares

Para tornar a expressão regular legível e modular, definimos as seguintes classes regulares:

```text
LETRA_MAIUSCULA    -> [A-ZÁÉÍÓÚÂÊÔÃÕÇ]
SOBRENOME          -> {LETRA_MAIUSCULA}{2,}
SUFIXO             -> (FILHO|FILHA|NETO|NETA|JÚNIOR|JUNIOR|SOBRINHO|SOBRINHA|SEGUNDO|TERCEIRO)
SOBRENOME_COMPLETO -> {SOBRENOME} (" " {SUFIXO})?
INFIXO             -> (de|da|do|das|dos|e)
INICIAL            -> {LETRA_MAIUSCULA} "."
INFIXO_FINAL       -> (" " ({INFIXO} " ")? {LETRA_MAIUSCULA} "."? " " {INFIXO} "." | " " {INFIXO} ".")
INICIAIS           -> {INICIAL} (" " ({INFIXO} " ")? {INICIAL})* ({INFIXO_FINAL})?
AUTOR              -> {SOBRENOME_COMPLETO} ", " {INICIAIS}
LISTA_AUTORES      -> {AUTOR} ( " et al." | (" " {AUTOR})* )
```

> **Observações sobre o enunciado:**
> - O sobrenome possui pelo menos 2 letras maiúsculas e pode ser acompanhado de sufixo (`FILHO`, `NETA`, `JÚNIOR` etc.).
> - A vírgula após o sobrenome é obrigatória segundo a definição formal (`XXXXXX, X. X.`).
> - Infixos (`de`, `da`, `do`, `das`, `dos`, `e`) podem ocorrer entre iniciais e, quando antecedem o sobrenome (ficando ao final na ordem invertida), terminam com ponto (ex.: `SOUZA, J. da S e.` ou `SOUZA, J. da S. e.`).
> - A lista aceita quantidade indeterminada de autores separados por espaço **ou** exatamente **um** autor seguido de `et al.`.

### 1.2 Forma Simbólica Enxuta (para Thompson e JFLAP)

Para construir o AFN de Thompson e o AFD de forma legível e compatível com a conversão automática do **JFLAP** (que utiliza rótulos de 1 símbolo por transição), associamos 1 símbolo a cada definição regular:

| Símbolo no JFLAP | Definição Regular Representada | Exemplo |
| :---: | :--- | :--- |
| `s` | `SOBRENOME` | `ALVES`, `SOUZA`, `SILVA` |
| `x` | `" " SUFIXO` | ` FILHO`, ` NETA`, ` JÚNIOR` |
| `,` | `", "` | `, ` |
| `i` | `INICIAL` (e eventual espaço antes de iniciais extras) | `S.`, `J.` |
| `k` | `INFIXO` entre iniciais | `da`, `de`, `e` |
| `p` | `INFIXO_FINAL` (infixo antes do sobrenome seguido de ponto) | `da S e.`, `e.`, `de.` |
| `_` | Espaço separador entre dois autores | ` ` |
| `e` | Terminador `" et al."` | ` et al.` |

Expressão regular equivalente sobre $\Sigma = \{s, x, ,, i, k, p, \_, e\}$:

$$\text{Autor} = s(x \mid \lambda),i((k \mid \lambda)i)^*(p \mid \lambda)$$

$$\text{Lista} = \text{Autor}\big(e \mid (\_\,\text{Autor})^*\big)$$

### 1.3 Duas Listas de Referências (Aceita vs. Não Aceita)

1. **Lista Aceita:**
   - Texto: `ALVES FILHO, S. SOUZA, J. da S e.`
   - Sequência de tokens: `s x , i _ s , i p` (`sx,i_s,ip`)
   - Justificativa: dois autores separados por espaço; o primeiro tem sobrenome + sufixo (`FILHO`), vírgula e inicial (`S.`); o segundo tem sobrenome, vírgula, inicial (`J.`) e infixo final com ponto (`da S e.`).

2. **Lista Não Aceita:**
   - Texto: `SILVA, J. SOUZA, M. et al.`
   - Sequência de tokens: `s , i _ s , i e` (`s,i_s,ie`)
   - Justificativa: segundo o enunciado, `"et al."` só é válido quando há **apenas um autor** antes dele (`ALVES FILHO, S. et al.`), não após dois ou mais autores.

---

## Questão 2 — Construção de Thompson (AFN) e Passo a Passo no JFLAP

O diagrama completo está salvo em **[`jflap/afn_thompson.jff`](jflap/afn_thompson.jff)** (52 estados, estado inicial `q0`, estado final `q51`), pronto para abrir no JFLAP (*File → Open*).

### Passo a Passo da Construção de Thompson

1. **Átomos básicos (Regra de símbolo $a$):**
   Cada símbolo $a \in \{s, x, ,, i, k, p, \_, e\}$ gera dois estados ligados por uma única transição rotulada por $a$:
   `q_ini --(a)--> q_fim`.

2. **Opcionalidade $R?$ (Regra de união com $\lambda$, $R \mid \lambda$):**
   Aplicada a `x?` (sufixo opcional), `k?` (infixo opcional entre iniciais) e `p?` (infixo final opcional):
   - Cria novo estado inicial $q_i$ e novo estado final $q_f$.
   - Adiciona $\lambda$-transição $q_i \xrightarrow{\lambda} \text{início}(R)$, $\lambda$-transição $\text{fim}(R) \xrightarrow{\lambda} q_f$, e $\lambda$-transição direta $q_i \xrightarrow{\lambda} q_f$ (atalho vazio).

3. **Concatenação $R_1 R_2$:**
   Aplicada em `k? i` e na sequência completa de `Autor` (`s · x? · , · i · (k? i)* · p?`), bem como em `_ · Autor`:
   - Conecta $\text{fim}(R_1) \xrightarrow{\lambda} \text{início}(R_2)$.

4. **Fecho de Kleene $R^*$:**
   Aplicado em `(k? i)*` (zero ou mais iniciais adicionais) e `(_ Autor)*` (zero ou mais autores adicionais):
   - Cria novo inicial $q_i$ e novo final $q_f$.
   - Liga $q_i \xrightarrow{\lambda} \text{início}(R)$, $q_i \xrightarrow{\lambda} q_f$, $\text{fim}(R) \xrightarrow{\lambda} \text{início}(R)$ (laço) e $\text{fim}(R) \xrightarrow{\lambda} q_f$.

5. **União $R_1 \mid R_2$:**
   Aplicada na cauda da lista: `e | (_ Autor)*`:
   - Novo inicial liga via $\lambda$ ao ramo de `e` (`et al.`) e ao ramo de `(_ Autor)*`.
   - Os fins de ambos os ramos ligam via $\lambda$ ao estado de aceitação final `q51`.

6. **Composição Final:**
   Concatena o primeiro `Autor` (estados `q0..q21`) com a união `e | (_ Autor)*` (estados `q22..q51`), resultando no AFN de Thompson com **52 estados** (`q0` inicial, `q51` final).

### Visão Estrutural do AFN de Thompson

```mermaid
flowchart LR
    q0((q0)) -->|s| A1["x? (sufixo)"] -->|","| A2["i (1ª inicial)"] --> A3["(k? i)*"] --> A4["p? (infixo final)"]
    A4 -->|λ| U((união))
    U -->|e| F(((q51)))
    U -->|λ| S["(_ Autor)*"] -->|λ| F
```

---

## Questão 3 — Conversão AFN → AFD (Construção de Subconjuntos) e Reconhecimento

O AFD resultante está salvo em **[`jflap/afd_referencias.jff`](jflap/afd_referencias.jff)** (17 estados: `D0` inicial; finais `{D4, D5, D7, D9, D13, D14, D16}`), gerado exatamente pela **Construção de Subconjuntos** ($\varepsilon$-fecho + `move`) sobre o AFN da Questão 2.

### 3.1 Mapeamento de Estados do AFD ($\varepsilon$-fecho)

| Estado AFD | Subconjunto de Estados do AFN | Final? | Papel Semântico |
| :---: | :--- | :---: | :--- |
| `D0` | `{q0}` | Não | Início (espera 1º sobrenome `s`) |
| `D1` | `{q1, q2, q4, q5, q6}` | Não | Leu 1º sobrenome `s` (espera `x` ou `,`) |
| `D2` | `{q3, q5, q6}` | Não | Leu sufixo `x` do 1º autor (espera `,`) |
| `D3` | `{q7, q8}` | Não | Leu `,` do 1º autor (espera 1ª inicial `i`) |
| **`D4`** | `{q9, q10, q12, q13, q14, q16, q17, q18, q20, q21, q22, q24, q48, q49, q50, q51}` | **Sim** | 1º autor completo após 1ª inicial `i` |
| **`D5`** | `{q10, q12, q13, q14, q15, q17, q18, q20, q21, q22, q24, q48, q49, q50, q51}` | **Sim** | 1º autor completo após inicial extra `i` |
| `D6` | `{q11, q13, q14}` | Não | Leu infixo `k` no 1º autor (espera `i`) |
| **`D7`** | `{q19, q21, q22, q24, q48, q49, q50, q51}` | **Sim** | 1º autor completo após infixo final `p` |
| `D8` | `{q25, q26}` | Não | Leu separador `_` (espera próximo sobrenome `s`) |
| **`D9`** | `{q23, q51}` | **Sim** | Leu `e` (`et al.`) — fim obrigatório |
| `D10` | `{q27, q28, q30, q31, q32}` | Não | Leu sobrenome `s` de autor adicional |
| `D11` | `{q29, q31, q32}` | Não | Leu sufixo `x` de autor adicional |
| `D12` | `{q33, q34}` | Não | Leu `,` de autor adicional |
| **`D13`** | `{q24, q35, q36, q38, q39, q40, q42, q43, q44, q46, q47, q49, q51}` | **Sim** | Autor adicional completo após 1ª inicial `i` (sem transição `e`!) |
| **`D14`** | `{q24, q36, q38, q39, q40, q41, q43, q44, q46, q47, q49, q51}` | **Sim** | Autor adicional completo após inicial extra `i` |
| `D15` | `{q37, q39, q40}` | Não | Leu infixo `k` em autor adicional (espera `i`) |
| **`D16`** | `{q24, q45, q47, q49, q51}` | **Sim** | Autor adicional completo após infixo final `p` |

### 3.2 Tabela de Transições do AFD ($\delta$)

| Estado | `s` | `x` | `,` | `i` | `k` | `p` | `_` | `e` |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| `→ D0` | `D1` | — | — | — | — | — | — | — |
| `D1` | — | `D2` | `D3` | — | — | — | — | — |
| `D2` | — | — | `D3` | — | — | — | — | — |
| `D3` | — | — | — | `D4` | — | — | — | — |
| `*D4` | — | — | — | `D5` | `D6` | `D7` | `D8` | `D9` |
| `*D5` | — | — | — | `D5` | `D6` | `D7` | `D8` | `D9` |
| `D6` | — | — | — | `D5` | — | — | — | — |
| `*D7` | — | — | — | — | — | — | `D8` | `D9` |
| `D8` | `D10` | — | — | — | — | — | — | — |
| `*D9` | — | — | — | — | — | — | — | — |
| `D10` | — | `D11` | `D12` | — | — | — | — | — |
| `D11` | — | — | `D12` | — | — | — | — | — |
| `D12` | — | — | — | `D13` | — | — | — | — |
| `*D13` | — | — | — | `D14` | `D15` | `D16` | `D8` | — |
| `*D14` | — | — | — | `D14` | `D15` | `D16` | `D8` | — |
| `D15` | — | — | — | `D14` | — | — | — | — |
| `*D16` | — | — | — | — | — | — | `D8` | — |

### 3.3 Reconhecimento das Duas Cadeias no AFD

#### Cadeia 1 (Aceita): `ALVES FILHO, S. SOUZA, J. da S e.` → `sx,i_s,ip`

| Passo | Estado Atual | Símbolo Lido | Trecho Correspondente | Próximo Estado |
| :---: | :---: | :---: | :--- | :---: |
| 1 | `D0` | `s` | `ALVES` | `D1` |
| 2 | `D1` | `x` | ` FILHO` | `D2` |
| 3 | `D2` | `,` | `, ` | `D3` |
| 4 | `D3` | `i` | `S.` | `D4` |
| 5 | `D4` | `_` | ` ` (separador) | `D8` |
| 6 | `D8` | `s` | `SOUZA` | `D10` |
| 7 | `D10` | `,` | `, ` | `D12` |
| 8 | `D12` | `i` | `J.` | `D13` |
| 9 | `D13` | `p` | ` da S e.` | **`D16` (FINAL)** |

**Conclusão:** ao consumir toda a entrada, o AFD termina em `D16` $\in F$ → **CADEIA ACEITA**.

#### Cadeia 2 (Rejeitada): `SILVA, J. SOUZA, M. et al.` → `s,i_s,ie`

| Passo | Estado Atual | Símbolo Lido | Trecho Correspondente | Próximo Estado |
| :---: | :---: | :---: | :--- | :---: |
| 1 | `D0` | `s` | `SILVA` | `D1` |
| 2 | `D1` | `,` | `, ` | `D3` |
| 3 | `D3` | `i` | `J.` | `D4` |
| 4 | `D4` | `_` | ` ` (separador) | `D8` |
| 5 | `D8` | `s` | `SOUZA` | `D10` |
| 6 | `D10` | `,` | `, ` | `D12` |
| 7 | `D12` | `i` | `M.` | `D13` |
| 8 | `D13` | `e` | ` et al.` | **ERRO (sem transição definida)** |

**Conclusão:** $\delta(D13, e)$ não existe (pois `et al.` só é permitido a partir do 1º autor em `D4`, `D5` ou `D7`) → **CADEIA REJEITADA**.
