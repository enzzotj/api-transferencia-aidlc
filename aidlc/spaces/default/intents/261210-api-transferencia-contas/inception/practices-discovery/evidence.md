# Evidências — Practices Discovery

> O que foi inspecionado, o que foi inferido e a justificativa para cada
> decisão de prática.

## O que foi inspecionado

| Fonte | Resultado |
|-------|-----------|
| `aidlc/spaces/default/memory/org.md` | Lido na íntegra. Cinco seções de prática presentes com defaults do framework. |
| `aidlc/spaces/default/memory/team.md` | Todas as seções de prática são templates vazios (apenas comentários HTML). Nenhuma prática afirmada previamente. |
| `aidlc/spaces/default/memory/project.md` | Todas as seções de prática são templates vazios. Nenhuma especialização de projeto registrada. |
| Contexto do projeto (brief) | Greenfield, Go, armazenamento em memória, escopo `mvp`, time solo, sem requisitos regulatórios, sem integrações externas. |

## Decisões e Justificativas

### 1. Way of Working

**Decisão**: Trunk-based development com squash-merge em `main` via pull request.

**Justificativa**: O default do `org.md` é trunk-based com `main` como branch de integração e mudanças chegando via pull request. Para um time solo em MVP, branches de feature de vida curta (1–2 dias) são compatíveis com a cadência esperada. Não há necessidade de GitFlow ou branches de release de longa duração para uma API interna sem ambientes de produção formais neste estágio.

**Fonte**: `org.md` § Way of Working — default trunk-based; nenhuma especialização em `team.md` ou `project.md`.

---

### 2. Walking Skeleton

**Decisão**: Comportamento padrão do escopo ativo; o primeiro Unit deve ser a menor fatia funcional integrada ponta-a-ponta.

**Justificativa**: O `org.md` define que o walking skeleton é acionado quando o escopo declara `skeleton: on`. Para o escopo `mvp`, o comportamento segue a configuração do escopo. A API de transferência tem um fluxo central único (HTTP → lógica de domínio → repositório em memória → resposta), tornando natural que o primeiro Unit cubra esse caminho completo antes de avançar demais.

**Fonte**: `org.md` § Walking Skeleton — scope-dependent; primeiro Unit = menor fatia integrada.

---

### 3. Testing Posture

**Decisão**: `test-after`, 80% de cobertura de linhas, `go test ./...` com `-coverprofile`, CI obrigatório antes do merge.

**Justificativa**: O `org.md` define `test-after` como metodologia padrão para o escopo `mvp`, com floor de 80% de cobertura de linhas e execução em CI. Para um time solo em MVP sem requisitos regulatórios ou de conformidade, TDD ou BDD agregariam overhead sem benefício proporcional neste momento. O pacote nativo `testing` do Go é a ferramenta idiomática e não requer dependências externas.

**Fonte**: `org.md` § Testing Posture — default `test-after`; escopo `mvp` adiciona 80% de cobertura + CI.

---

### 4. Deployment

**Decisão**: Deploy automático em staging no merge; deploy em produção manual. Para este MVP, pipeline de CI valida build e testes; deploy efetivo é manual até ambiente-alvo ser provisionado.

**Justificativa**: O `org.md` especifica deploy automático em staging no merge e gate manual para produção. Este MVP é uma API interna sem ambiente de produção definido ainda; seguir o default é apropriado. A decisão pragmática de deploy manual pelo desenvolvedor é coerente com o escopo de time solo.

**Fonte**: `org.md` § Deployment — deploy on merge para staging; produção com aprovação manual.

---

### 5. Code Style

**Decisão**: `gofmt` obrigatório, `golangci-lint` com configuração padrão, convenções Go idiomáticas, error handling explícito, imports em três blocos.

**Justificativa**: O `org.md` delega ao ferramental nativo da linguagem. Para Go, `gofmt` é a ferramenta canônica de formatação (sem alternativa razoável) e `golangci-lint` é o agregador de linters mais adotado. As convenções de naming e error handling são idiomáticas do Go e não requerem decisão explícita do time — são padrão da linguagem.

**Fonte**: `org.md` § Code Style — `gofmt` para Go, `golangci-lint`, naming idiomático.

---

## Regras Descobertas

Nenhuma restrição rígida (`ALWAYS` / `NEVER`) foi identificada no contexto do projeto. O contexto descreve: sem requisitos regulatórios, sem integrações externas, sem constraints formais de time. Os padrões do `org.md` são suficientes sem adições de regras explícitas.
