# Normas de Contribuição — Compiladores 2026.2

Este guia define o fluxo padrão de trabalho para a equipe no repositório `PatoDesoxigenado/Materia-Compiladores`.

## Fluxo de Trabalho (GitHub Flow)
1. **Nunca faça push direto na `main`.** Toda alteração deve entrar via Pull Request (PR).
2. Escolha a sua **Issue** atribuída na Milestone `2ª Unidade — Ponto Extra (Léxica + Sintática LL(1))`.
3. Crie uma branch a partir da `main` atualizada:
   - `feat/<n>-descricao-curta` (novas funcionalidades)
   - `test/<n>-descricao-curta` (testes e documentação)
   - `docs/<n>-descricao-curta` (documentação)
   - `chore/<n>-descricao-curta` (setup e CI)
4. Faça commits seguindo **Conventional Commits**:
   - `feat(lexer): ...`
   - `feat(parser): ...`
   - `test(parser): ...`
   - `docs(unidade2): ...`
   - `chore(ci): ...`
5. Antes de abrir o PR, execute localmente dentro de `unidade2-ponto-extra/`:
   ```bash
   go vet ./...
   go test -v ./...
   ```
6. Abra o Pull Request direcionado à `main` e inclua `Closes #<numero-da-issue>` na descrição.

## Divisão de Tarefas (2ª Unidade — Ponto Extra)

| Integrante | GitHub | Fatia | Issues |
| :--- | :--- | :---: | :--- |
| Alerrandro Martins | `@Alerrandr0z0` | 60% | #3, #4, #5, #6, #7 |
| Luiz Fernando | `@PatoDesoxigenado` | 10% | #8 |
| Thafine Jennifer | `@thafine` | 10% | #9 |
| Ana Kelry | `@kelryana` | 10% | #10 |
| Jean Vitor | `@jeaneleon` | 10% | #11 |
