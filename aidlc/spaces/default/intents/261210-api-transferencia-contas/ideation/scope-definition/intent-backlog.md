# Intent Backlog — API de Transferência entre Contas Bancárias

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

## Priorização MoSCoW

| ID | Capacidade | MoSCoW | Dependências | Source |
|---|---|---|---|---|
| PU-01 | Realizar transferência entre contas (endpoint POST /transfers) | Must Have | Nenhuma | [desc][Q1] |
| PU-02 | Validar saldo suficiente antes de processar | Must Have | PU-01 | [desc][Q1] |
| PU-03 | Rejeitar transferência quando origem = destino | Must Have | PU-01 | [desc][Q1] |
| PU-04 | Consultar saldo de conta (endpoint GET /accounts/{id}/balance) | Could Have | PU-01 | [Q1] |
| PU-05 | Listar transferências realizadas (endpoint GET /transfers) | Could Have | PU-01 | [Q1] |

## MVP Boundary

As proto-Units PU-01, PU-02 e PU-03 formam o MVP. [Q1]

PU-02 e PU-03 são verificações dentro do fluxo de PU-01, portanto podem ser implementadas como parte da mesma unidade de trabalho — a decisão de decomposição será feita em Units Generation. [Q1]

PU-04 e PU-05 estão explicitamente fora do MVP e ficam disponíveis para iterações futuras. [Q1]

## Sequenciamento

Ordem de dependência: PU-01 → (PU-02, PU-03 em paralelo como validações internas) → PU-04, PU-05 (pós-MVP)

## Assumptions & Open Questions

- [assumption] PU-02 e PU-03 serão implementadas como validações dentro do mesmo handler de PU-01, não como unidades separadas de trabalho — a ser confirmado em Units Generation.
- [assumption] O modelo de dados de "conta" (identificador, saldo, titular) será definido em Domain Design.
