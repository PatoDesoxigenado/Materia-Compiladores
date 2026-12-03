# Project Graph (v2.0)

> [!NOTE]
> Mapa estrutural e semântico para Obsidian e Otimização de Tokens do Antigravity.
> **Atualizado em**: 2026-12-03 20:01:16 | **Stack**: Go | **Arquivos Indexados**: 42
> **Legenda de Certeza**: `-->` Confirmada | `-.->` Inferida | `⚠️` Dependência Dinâmica/Desconhecida (exige validação no código).

## 1. Índice Estrutural (Visão Rápida)

- **Pontos de Entrada**: [[exemplos-origem/Alerrandro Martins/01_tipos_variaveis.go]], [[exemplos-origem/Alerrandro Martins/02_goroutines_waitgroup.go]], [[exemplos-origem/Ana Kelry/05_condicionais_switch.go]], [[exemplos-origem/Ana Kelry/06_tratamento_erros.go]], [[exemplos-origem/Jean Vitor/07_loops_defer.go]], [[exemplos-origem/Jean Vitor/08_funcoes.go]], [[exemplos-origem/Luiz Fernando/09_closures_lambdas.go]], [[exemplos-origem/Luiz Fernando/10_generics.go]], [[exemplos-origem/Thafine Jennifer/03_ponteiros_referencias.go]], [[exemplos-origem/Thafine Jennifer/04_canais_select.go]], [[unidade2-ponto-extra/cmd/compiladores/main.go]]
- **⚠️ Zona Cega / Conexões Dinâmicas**: Nenhum padrão dinâmico detectado.

## 2. Grafo de Relacionamentos (Mermaid.js)

```mermaid
graph TD
    classDef default fill:#1e1e2e,stroke:#89b4fa,stroke-width:1px,color:#cdd6f4;
    classDef dynamic fill:#312229,stroke:#f9e2af,stroke-width:2px,color:#f9e2af;
    n_exemplos_origem_Alerrandro_Martins_01_tipos_variaveis_go["[[exemplos-origem/Alerrandro Martins/01_tipos_variaveis.go]]"] --> n_exemplos_origem_Alerrandro_Martins_02_goroutines_waitgroup_go["[[exemplos-origem/Alerrandro Martins/02_goroutines_waitgroup.go]]"]
    n_exemplos_origem_Alerrandro_Martins_02_goroutines_waitgroup_go["[[exemplos-origem/Alerrandro Martins/02_goroutines_waitgroup.go]]"] --> n_exemplos_origem_Alerrandro_Martins_01_tipos_variaveis_go["[[exemplos-origem/Alerrandro Martins/01_tipos_variaveis.go]]"]
    n_exemplos_origem_Ana_Kelry_05_condicionais_switch_go["[[exemplos-origem/Ana Kelry/05_condicionais_switch.go]]"] --> n_exemplos_origem_Ana_Kelry_06_tratamento_erros_go["[[exemplos-origem/Ana Kelry/06_tratamento_erros.go]]"]
    n_exemplos_origem_Ana_Kelry_06_tratamento_erros_go["[[exemplos-origem/Ana Kelry/06_tratamento_erros.go]]"] --> n_exemplos_origem_Ana_Kelry_05_condicionais_switch_go["[[exemplos-origem/Ana Kelry/05_condicionais_switch.go]]"]
    n_exemplos_origem_Jean_Vitor_07_loops_defer_go["[[exemplos-origem/Jean Vitor/07_loops_defer.go]]"] --> n_exemplos_origem_Jean_Vitor_08_funcoes_go["[[exemplos-origem/Jean Vitor/08_funcoes.go]]"]
    n_exemplos_origem_Jean_Vitor_08_funcoes_go["[[exemplos-origem/Jean Vitor/08_funcoes.go]]"] --> n_exemplos_origem_Jean_Vitor_07_loops_defer_go["[[exemplos-origem/Jean Vitor/07_loops_defer.go]]"]
    n_exemplos_origem_Luiz_Fernando_09_closures_lambdas_go["[[exemplos-origem/Luiz Fernando/09_closures_lambdas.go]]"] --> n_exemplos_origem_Luiz_Fernando_10_generics_go["[[exemplos-origem/Luiz Fernando/10_generics.go]]"]
    n_exemplos_origem_Luiz_Fernando_10_generics_go["[[exemplos-origem/Luiz Fernando/10_generics.go]]"] --> n_exemplos_origem_Luiz_Fernando_09_closures_lambdas_go["[[exemplos-origem/Luiz Fernando/09_closures_lambdas.go]]"]
    n_exemplos_origem_Thafine_Jennifer_03_ponteiros_referencias_go["[[exemplos-origem/Thafine Jennifer/03_ponteiros_referencias.go]]"] --> n_exemplos_origem_Thafine_Jennifer_04_canais_select_go["[[exemplos-origem/Thafine Jennifer/04_canais_select.go]]"]
    n_exemplos_origem_Thafine_Jennifer_04_canais_select_go["[[exemplos-origem/Thafine Jennifer/04_canais_select.go]]"] --> n_exemplos_origem_Thafine_Jennifer_03_ponteiros_referencias_go["[[exemplos-origem/Thafine Jennifer/03_ponteiros_referencias.go]]"]
    n_unidade2_ponto_extra_internal_lexer_examples_go["[[unidade2-ponto-extra/internal/lexer/examples.go]]"] --> n_unidade2_ponto_extra_internal_lexer_regex_go["[[unidade2-ponto-extra/internal/lexer/regex.go]]"]
    n_unidade2_ponto_extra_internal_lexer_examples_go["[[unidade2-ponto-extra/internal/lexer/examples.go]]"] --> n_unidade2_ponto_extra_internal_lexer_validator_go["[[unidade2-ponto-extra/internal/lexer/validator.go]]"]
    n_unidade2_ponto_extra_internal_lexer_regex_go["[[unidade2-ponto-extra/internal/lexer/regex.go]]"] --> n_unidade2_ponto_extra_internal_lexer_examples_go["[[unidade2-ponto-extra/internal/lexer/examples.go]]"]
    n_unidade2_ponto_extra_internal_lexer_regex_go["[[unidade2-ponto-extra/internal/lexer/regex.go]]"] --> n_unidade2_ponto_extra_internal_lexer_validator_go["[[unidade2-ponto-extra/internal/lexer/validator.go]]"]
    n_unidade2_ponto_extra_internal_lexer_validator_go["[[unidade2-ponto-extra/internal/lexer/validator.go]]"] --> n_unidade2_ponto_extra_internal_lexer_examples_go["[[unidade2-ponto-extra/internal/lexer/examples.go]]"]
    n_unidade2_ponto_extra_internal_lexer_validator_go["[[unidade2-ponto-extra/internal/lexer/validator.go]]"] --> n_unidade2_ponto_extra_internal_lexer_regex_go["[[unidade2-ponto-extra/internal/lexer/regex.go]]"]
    n_unidade2_ponto_extra_internal_parser_grammar_go["[[unidade2-ponto-extra/internal/parser/grammar.go]]"] --> n_unidade2_ponto_extra_internal_parser_ll1_validator_go["[[unidade2-ponto-extra/internal/parser/ll1_validator.go]]"]
    n_unidade2_ponto_extra_internal_parser_grammar_go["[[unidade2-ponto-extra/internal/parser/grammar.go]]"] --> n_unidade2_ponto_extra_internal_parser_recursive_descent_go["[[unidade2-ponto-extra/internal/parser/recursive_descent.go]]"]
    n_unidade2_ponto_extra_internal_parser_ll1_validator_go["[[unidade2-ponto-extra/internal/parser/ll1_validator.go]]"] --> n_unidade2_ponto_extra_internal_parser_grammar_go["[[unidade2-ponto-extra/internal/parser/grammar.go]]"]
    n_unidade2_ponto_extra_internal_parser_ll1_validator_go["[[unidade2-ponto-extra/internal/parser/ll1_validator.go]]"] --> n_unidade2_ponto_extra_internal_parser_recursive_descent_go["[[unidade2-ponto-extra/internal/parser/recursive_descent.go]]"]
    n_unidade2_ponto_extra_internal_parser_recursive_descent_go["[[unidade2-ponto-extra/internal/parser/recursive_descent.go]]"] --> n_unidade2_ponto_extra_internal_parser_grammar_go["[[unidade2-ponto-extra/internal/parser/grammar.go]]"]
    n_unidade2_ponto_extra_internal_parser_recursive_descent_go["[[unidade2-ponto-extra/internal/parser/recursive_descent.go]]"] --> n_unidade2_ponto_extra_internal_parser_ll1_validator_go["[[unidade2-ponto-extra/internal/parser/ll1_validator.go]]"]
```

## 3. Detalhamento por Nó (Wikilinks, Símbolos & Resumos)

### [[.github/ISSUE_TEMPLATE/bug_report.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[.github/ISSUE_TEMPLATE/feature.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[.github/PULL_REQUEST_TEMPLATE.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[.github/workflows/ci.yml]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[CONTRIBUTING.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[LICENSE]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[README.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/Alerrandro Martins/01_tipos_variaveis.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func demoPrimitivos()`, `func demoZeroValues()`, `func demoStructs()`, `func demoSlice()`, `func demoEscopo()`, `func catalogoBase()`, `func agruparPorCategoria()`, `func montarCarrinho()`, `func imprimirGrupos()`, `func main()`, `type Endereco`, `type Cliente`
- **Dependências Confirmadas**: [[exemplos-origem/Alerrandro Martins/02_goroutines_waitgroup.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Alerrandro Martins/02_goroutines_waitgroup.go]]

### [[exemplos-origem/Alerrandro Martins/02_goroutines_waitgroup.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func semWaitGroup()`, `func listaDeDestinatarios()`, `func validaEmail()`, `func enviarSimulado()`, `func enviarComRetentativas()`, `func dispararEmMassa()`, `func statusDe()`, `func dispararEmLotes()`, `func compararDesempenho()`, `func imprimirRelatorio()`, `func marcaDe()`, `func main()`
- **Dependências Confirmadas**: [[exemplos-origem/Alerrandro Martins/01_tipos_variaveis.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Alerrandro Martins/01_tipos_variaveis.go]]

### [[exemplos-origem/Alerrandro Martins/README.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/Alerrandro Martins/resultado.txt]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/Ana Kelry/05_condicionais_switch.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func analisarPermissao()`, `func processarPayload()`, `func validarUsuario()`, `func main()`, `type Usuario`
- **Dependências Confirmadas**: [[exemplos-origem/Ana Kelry/06_tratamento_erros.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Ana Kelry/06_tratamento_erros.go]]

### [[exemplos-origem/Ana Kelry/06_tratamento_erros.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func Error()`, `func validarNome()`, `func validarEmail()`, `func validarIdade()`, `func validarToken()`, `func Error()`, `func cadastrar()`, `func analisarErro()`, `func main()`, `type ErroValidacao`, `type Cadastro`
- **Dependências Confirmadas**: [[exemplos-origem/Ana Kelry/05_condicionais_switch.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Ana Kelry/05_condicionais_switch.go]]

### [[exemplos-origem/Ana Kelry/resultado.txt]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/Jean Vitor/07_loops_defer.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func buscador()`, `func scanArquivo()`, `func commandLineN()`, `func run()`, `func main()`
- **Dependências Confirmadas**: [[exemplos-origem/Jean Vitor/08_funcoes.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Jean Vitor/08_funcoes.go]]

### [[exemplos-origem/Jean Vitor/08_funcoes.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func total()`, `func commandLineToList()`, `func run()`, `func main()`
- **Dependências Confirmadas**: [[exemplos-origem/Jean Vitor/07_loops_defer.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Jean Vitor/07_loops_defer.go]]

### [[exemplos-origem/Jean Vitor/README.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/Jean Vitor/sample.log]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/Luiz Fernando/09_closures_lambdas.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func geradorDeTickets()`, `func aplicarDesconto()`, `func main()`
- **Dependências Confirmadas**: [[exemplos-origem/Luiz Fernando/10_generics.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Luiz Fernando/10_generics.go]]

### [[exemplos-origem/Luiz Fernando/10_generics.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func Push()`, `func Pop()`, `func main()`, `type Usuario`
- **Dependências Confirmadas**: [[exemplos-origem/Luiz Fernando/09_closures_lambdas.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Luiz Fernando/09_closures_lambdas.go]]

### [[exemplos-origem/Luiz Fernando/README.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/README.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[exemplos-origem/Thafine Jennifer/03_ponteiros_referencias.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func depositoValor()`, `func saqueValor()`, `func depositoPonteiro()`, `func saquePonteiro()`, `func main()`, `type ContaBancaria`
- **Dependências Confirmadas**: [[exemplos-origem/Thafine Jennifer/04_canais_select.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Thafine Jennifer/04_canais_select.go]]

### [[exemplos-origem/Thafine Jennifer/04_canais_select.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func APIFake()`, `func main()`, `func APIFake()`, `func executarCenario()`, `func demonstrarBuffer()`, `func main()`
- **Dependências Confirmadas**: [[exemplos-origem/Thafine Jennifer/03_ponteiros_referencias.go]]
- **Quem usa (Confirmado) / Impacto**: [[exemplos-origem/Thafine Jennifer/03_ponteiros_referencias.go]]

### [[unidade2-ponto-extra/cmd/compiladores/main.go]]
- **Resumo (IA)**:
  - CLI unificada dos pontos extras da 2ª unidade (`lexica`, `tabela-ll1`, `sintatica`, `all`).
  - No modo `lexica` sem `-input`, delega a exibição dos 8 exemplos curados para `FormatDefaultReport()` em [[unidade2-ponto-extra/internal/lexer/examples.go]].
- **Símbolos principais**: `func main()`, `func runLexica()`, `func printLexerResult()`, `func runTabelaLL1()`, `func runSintatica()`, `func runSingleParse()`
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-ponto-extra/docs/validacao-ferramentas.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-ponto-extra/go.mod]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-ponto-extra/internal/lexer/examples.go]]
- **Resumo (IA)**:
  - Define os 4 exemplos válidos e 4 inválidos curados do Ponto Extra de Análise Léxica cobrindo autor simples, sufixos, infixos, múltiplos autores e 'et al.'.
  - Avalia cada exemplo usando `Validate` de [[unidade2-ponto-extra/internal/lexer/validator.go]] e gera relatório tabular alinhado por runas UTF-8.
  - Consumido por `runLexica` em [[unidade2-ponto-extra/cmd/compiladores/main.go]] via `FormatDefaultReport()`.
- **Símbolos principais**: `func ValidExamples()`, `func InvalidExamples()`, `func DefaultExamples()`, `func EvaluateExamples()`, `func FormatExamplesTable()`, `func FormatDefaultReport()`, `func validityLabel()`, `func matchLabel()`, `func padRight()`, `func buildSeparator()`, `func writeRow()`, `type Example`
- **Dependências Confirmadas**: [[unidade2-ponto-extra/internal/lexer/regex.go]], [[unidade2-ponto-extra/internal/lexer/validator.go]]
- **Quem usa (Confirmado) / Impacto**: [[unidade2-ponto-extra/internal/lexer/regex.go]], [[unidade2-ponto-extra/internal/lexer/validator.go]]

### [[unidade2-ponto-extra/internal/lexer/regex.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func Definitions()`, `func Pattern()`, `func FormatDefinitions()`, `type Definition`
- **Dependências Confirmadas**: [[unidade2-ponto-extra/internal/lexer/examples.go]], [[unidade2-ponto-extra/internal/lexer/validator.go]]
- **Quem usa (Confirmado) / Impacto**: [[unidade2-ponto-extra/internal/lexer/examples.go]], [[unidade2-ponto-extra/internal/lexer/validator.go]]

### [[unidade2-ponto-extra/internal/lexer/validator.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func Validate()`, `func diagnoseFailure()`, `type Result`
- **Dependências Confirmadas**: [[unidade2-ponto-extra/internal/lexer/examples.go]], [[unidade2-ponto-extra/internal/lexer/regex.go]]
- **Quem usa (Confirmado) / Impacto**: [[unidade2-ponto-extra/internal/lexer/examples.go]], [[unidade2-ponto-extra/internal/lexer/regex.go]]

### [[unidade2-ponto-extra/internal/parser/grammar.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func String()`, `func IsNonTerminal()`, `func IsTerminal()`, `func DefaultGrammar()`, `type Production`, `type Grammar`
- **Dependências Confirmadas**: [[unidade2-ponto-extra/internal/parser/ll1_validator.go]], [[unidade2-ponto-extra/internal/parser/recursive_descent.go]]
- **Quem usa (Confirmado) / Impacto**: [[unidade2-ponto-extra/internal/parser/ll1_validator.go]], [[unidade2-ponto-extra/internal/parser/recursive_descent.go]]

### [[unidade2-ponto-extra/internal/parser/ll1_validator.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func AnalyzeLL1()`, `func computeNullable()`, `func computeFirst()`, `func computeFollow()`, `func firstOfSequence()`, `func buildLL1Table()`, `func SortedKeys()`, `func FormatReport()`, `type Conflict`, `type LL1Analysis`
- **Dependências Confirmadas**: [[unidade2-ponto-extra/internal/parser/grammar.go]], [[unidade2-ponto-extra/internal/parser/recursive_descent.go]]
- **Quem usa (Confirmado) / Impacto**: [[unidade2-ponto-extra/internal/parser/grammar.go]], [[unidade2-ponto-extra/internal/parser/recursive_descent.go]]

### [[unidade2-ponto-extra/internal/parser/recursive_descent.go]]
- **Resumo (IA)**: *(pendente — preencher ao criar ou realizar alteração crucial)*
- **Símbolos principais**: `func Parse()`, `func ParseWithObserver()`, `func lookahead()`, `func remaining()`, `func emit()`, `func fail()`, `func match()`, `func parseS()`, `func parseSPrime()`, `func parseA()`, `func parseB()`, `func parseBPrime()`
- **Dependências Confirmadas**: [[unidade2-ponto-extra/internal/parser/grammar.go]], [[unidade2-ponto-extra/internal/parser/ll1_validator.go]]
- **Quem usa (Confirmado) / Impacto**: [[unidade2-ponto-extra/internal/parser/grammar.go]], [[unidade2-ponto-extra/internal/parser/ll1_validator.go]]

### [[unidade2-teorica/01-analise-lexica.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/01-analise-lexica.pdf]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/02-analise-sintatica-ll1.md]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/02-analise-sintatica-ll1.pdf]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/enunciados/2026.2 - Trabalho 2ª unidade - Análise léxica.pdf]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/enunciados/2026.2 - Trabalho 2ª unidade - Análise sintática Descendente.pdf]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/jflap/afd_referencias.jff]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/jflap/afn_thompson.jff]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta

### [[unidade2-teorica/jflap/gramatica_ll1.jff]]
- **Dependências Confirmadas**: Nenhuma
- **Quem usa / Impacto**: Entrypoint ou sem referência estática direta
