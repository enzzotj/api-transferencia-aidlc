# Práticas do Time

> Práticas afirmadas para este projeto. Carregadas após `org.md` como
> orientação estritamente aditiva. Populadas pelo gate de afirmação do
> practices-discovery.

## Way of Working

Usamos desenvolvimento trunk-based. Branches de feature têm vida curta
(1–2 dias) e são squash-mergeadas em `main`. Não há branches de release
de longa duração — releases são controladas por tags semânticas
(ex.: `v1.0.0`) sobre o trunk.

- **Integration branch**: main
- **Changes reach main**: by pull request

## Walking Skeleton

O walking skeleton não se aplica a este projeto de forma diferenciada;
seguimos o comportamento padrão definido pelo escopo ativo. O primeiro
Unit a ser construído deve representar a menor fatia funcional integrada
ponta-a-ponta (receber uma requisição HTTP, processar a lógica de
transferência em memória e retornar a resposta), verificada pelo comando
de verificação registrado no intent antes de avançar os demais Units.

## Testing Posture

Tratamos testes como entregável de primeira classe em cada Bolt.

- **Methodology**: test-after
- **Methodology evidence**: O projeto é greenfield com time solo em MVP; a abordagem test-after permite validar o comportamento real após a implementação sem a sobrecarga de ciclos TDD em um contexto de baixa complexidade regulatória.
- **Ordering**: Implementar cada camada testável (handlers HTTP, lógica de domínio, repositório em memória) e, em seguida, escrever e executar os testes daquela camada antes de avançar à próxima.
- **Coverage floor**: 80% de cobertura de linhas, executado em CI antes do merge (escopo `mvp`).
- **Tooling**: pacote nativo `testing` do Go; `go test ./...` com flag `-coverprofile` para verificação da cobertura.
- **Scope floor**: regra aditiva do escopo `mvp` — 80% de cobertura de linhas e execução em CI antes do merge.

## Deployment

Fazemos deploy automático no merge para o ambiente de staging. Deploy em
produção é manual, dependendo de aprovação do responsável técnico. Para
este MVP (API interna, sem infraestrutura de produção definida), o
pipeline de CI valida build e testes; o deploy efetivo é realizado
manualmente pelo desenvolvedor até que um ambiente-alvo seja provisionado.

## Code Style

Seguimos as convenções idiomáticas de Go:

- **Formatter**: `gofmt` (obrigatório; `gofmt -l .` retorno não-vazio bloqueia o PR).
- **Linter**: `golangci-lint` com configuração padrão; falha bloqueia o merge.
- **Naming**: convenções Go idiomáticas — `camelCase` para identificadores exportados (`TransferRequest`), `camelCase` minúsculo para identificadores internos; pacotes com nomes curtos em minúsculas sem underscore.
- **Error handling**: erros são retornados explicitamente; `panic` reservado para erros de programação irrecuperáveis.
- **Imports**: agrupados em três blocos — stdlib, externos, internos — separados por linha em branco.

## Corrections

<!-- O loop de auto-aprendizado adiciona correções aqui. -->
