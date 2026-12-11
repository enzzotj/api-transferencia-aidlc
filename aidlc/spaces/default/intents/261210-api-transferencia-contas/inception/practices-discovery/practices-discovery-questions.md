# Perguntas do Practices Discovery

> Cinco perguntas estruturadas, uma por área de prática, respondidas com os
> defaults do `org.md` adaptados para este projeto Go de transferência bancária.
> Formato: cada resposta usa a tag `[Answer]:`.

---

## Q1 — Way of Working

**Prompt**: Como o time prefere organizar branches e integrar mudanças no repositório?

Opções:
- A. Trunk-based development — branches de vida curta, squash-merge em `main` via pull request
- B. GitFlow — branches `develop`, `release/*`, `hotfix/*`, merge padrão
- C. Feature branches longas com rebase antes do merge
- X. Other (please specify)

[Answer]: A

**Justificativa**: Time solo em MVP; trunk-based é o default do `org.md` e o mais adequado para cadência rápida sem overhead de branches de release.

---

## Q2 — Walking Skeleton

**Prompt**: O time deseja usar a cerimônia de walking skeleton para o primeiro Unit de construção?

Opções:
- A. Sim — o primeiro Unit deve ser a menor fatia integrada ponta-a-ponta, verificada antes de avançar os demais
- B. Não — pular a cerimônia de skeleton; oferecer a escolha de construção direto na entrada
- X. Other (please specify)

[Answer]: A

**Justificativa**: O primeiro Unit da API (receber requisição HTTP → processar transferência → retornar resposta) é naturalmente a menor fatia integrada ponta-a-ponta. Verificá-la antes de avançar garante que a fundação funcione corretamente.

---

## Q3 — Testing Posture

**Prompt**: Qual metodologia de testes o time adota e qual a ordem de implementação e escrita dos testes?

Opções:
- A. Test-after — implementar cada camada testável, depois escrever e executar os testes daquela camada; 80% de cobertura de linhas; CI obrigatório antes do merge
- B. TDD — escrever o teste que falha, implementar o código mínimo para passá-lo, refatorar
- C. BDD — especificações em Gherkin (Given/When/Then) conduzem os cenários e o código
- D. ATDD — critérios de aceitação formais guiam o desenvolvimento
- X. Other (please specify)

[Answer]: A

**Justificativa**: Escopo `mvp`, time solo, sem requisitos regulatórios. O default do `org.md` para `mvp` é test-after com 80% de cobertura + CI. TDD/BDD agregariam overhead sem benefício proporcional neste contexto.

---

## Q4 — Deployment

**Prompt**: Como o time realiza o deploy da aplicação?

Opções:
- A. Deploy automático em staging no merge; deploy em produção manual com aprovação do responsável técnico
- B. Continuous deployment — todo commit que passa nos gates é enviado automaticamente para produção
- C. Deploy totalmente manual em todos os ambientes
- X. Other (please specify)

[Answer]: A

**Justificativa**: Default do `org.md`. Para este MVP sem ambiente de produção definido, o pipeline de CI valida build e testes; o deploy efetivo é manual pelo desenvolvedor até que um ambiente-alvo seja provisionado.

---

## Q5 — Code Style

**Prompt**: Quais ferramentas e convenções de estilo de código o time adota para Go?

Opções:
- A. `gofmt` obrigatório + `golangci-lint` padrão; naming Go idiomático; error handling explícito; imports em três blocos (stdlib, externos, internos)
- B. `gofmt` obrigatório apenas; sem linter adicional
- C. Configuração personalizada de linter com regras específicas do projeto
- X. Other (please specify)

[Answer]: A

**Justificativa**: O `org.md` delega ao ferramental nativo da linguagem. `gofmt` é canônico para Go e `golangci-lint` é o agregador de linters mais adotado. As demais convenções são idiomáticas do Go.

---

## Consolidated Summary Confirmation

Resumo das práticas antes de gerar os artefatos finais:

- **Way of Working:** Trunk-based, squash-merge em `main` via PR, branches de vida curta
- **Walking Skeleton:** Comportamento padrão do escopo; primeiro Unit é a menor fatia integrada ponta-a-ponta
- **Testing Posture:** test-after, 80% de cobertura de linhas, `go test ./...` em CI, `testing` nativo do Go
- **Deployment:** Automático para staging no merge; produção manual com aprovação
- **Code Style:** `gofmt` + `golangci-lint`, naming Go idiomático, error handling explícito

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
