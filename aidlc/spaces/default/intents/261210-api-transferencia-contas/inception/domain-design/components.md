# Domain Design — Components

> Decisões de Q1 (Hardcoded) e Q2 (Mutex global) incorporadas.

## Component Catalogue

```yaml
components:
  - name: TransferHandler
    kind: service
    description: Handler HTTP que recebe POST /transfers, valida a requisição e delega ao TransferService.
    responsibilities:
      - Decodificar e validar o payload JSON
      - Mapear erros de domínio para status HTTP (400, 404, 422)
      - Serializar a resposta de sucesso

  - name: TransferService
    kind: service
    description: Orquestra a lógica de transferência com exclusão mútua global.
    responsibilities:
      - Adquirir o mutex global antes de qualquer operação de saldo
      - Verificar existência de contas (FR4), saldo suficiente (FR2), contas distintas (FR3)
      - Debitar origem e creditar destino atomicamente (FR1.2)
      - Gerar e retornar o registro da transferência

  - name: AccountRepository
    kind: service
    description: Store em memória para contas e saldos; seed hardcoded na inicialização.
    responsibilities:
      - Inicializar um conjunto fixo de contas com saldos predefinidos (C2, Q1)
      - Expor consulta e atualização de saldo por ID de conta

  - name: TransferRecord
    kind: spec
    description: Struct imutável que representa o resultado de uma transferência aprovada.
    fields:
      - id (string, UUID v4)
      - from_account_id (string)
      - to_account_id (string)
      - amount_cents (int64)
      - timestamp (time.Time)
```

## Architecture Diagram

```mermaid
graph LR
    Client -->|POST /transfers| TransferHandler
    TransferHandler --> TransferService
    TransferService --> AccountRepository
    TransferService -->|retorna| TransferRecord
```

## Component Summary

| Componente         | Tipo    | Responsabilidade principal                     |
|--------------------|---------|------------------------------------------------|
| TransferHandler    | service | Validação HTTP e mapeamento de erros           |
| TransferService    | service | Lógica de negócio + mutex global               |
| AccountRepository  | service | Store em memória com seed hardcoded            |
| TransferRecord     | spec    | Struct de resposta da transferência aprovada   |

## Sources

- FR1, FR2, FR3, FR4, FR5 — requirements.md
- C1, C2 — project.md Tech Stack
- Q1 (Hardcoded), Q2 (Mutex global) — domain-design-questions.md
