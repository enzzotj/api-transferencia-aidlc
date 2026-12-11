# Scope Document — API de Transferência entre Contas Bancárias

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

## Scope Summary

API REST em Go para transferência interna entre contas bancárias da mesma instituição, consumida por sistemas internos (backend-to-backend), com armazenamento em memória. Derivado de `intent-statement`. [desc][Q1][Q2]

## In Scope (Must-Have)

| ID | Capacidade | Justificativa | Source |
|---|---|---|---|
| C1 | Realizar transferência entre conta origem e conta destino com um valor | Capacidade core sem a qual a API não entrega valor | [desc][Q1] |
| C2 | Validar saldo suficiente na conta de origem antes de processar | Regra de negócio fundamental confirmada | [desc][Q1] |
| C3 | Rejeitar transferência quando conta origem e conta destino são a mesma | Regra de negócio fundamental confirmada | [desc][Q1] |

## Out of Scope (This MVP)

| Capacidade | Motivo | Source |
|---|---|---|
| Consulta de saldo de uma conta | Fora do MVP mínimo viável | [Q1] |
| Listagem de transferências realizadas (histórico) | Fora do MVP mínimo viável | [Q1] |
| Estorno/cancelamento de transferências | Explicitamente excluído | [Q2] |
| Autenticação de chamadores (API keys, JWT, mTLS) | Responsabilidade do chamador; fora do MVP | [Q2] |
| Persistência em banco de dados | Fora do MVP; armazenamento em memória | [Q2] |
| Interface web ou mobile | Fora do escopo — apenas API REST | [scope] |
| Transferências externas (TED, DOC, Pix, câmbio) | Fora do escopo — apenas transferências internas | [scope] |

## Scope Boundaries

- **Entrada:** Chamada HTTP POST com identificadores de conta origem, conta destino e valor a transferir
- **Saída:** Confirmação da transferência ou erro com motivo (saldo insuficiente, mesma conta, conta não encontrada)
- **Estado:** Mantido em memória — contas e saldos pré-carregados; transferências registradas em memória durante a sessão [Q2]

## Assumptions & Open Questions

- [assumption] O conjunto inicial de contas e saldos é pré-carregado em memória na inicialização da aplicação (ou via endpoint de setup); a forma de seed será definida em Requirements Analysis.
- [assumption] Não há autenticação nesta API no MVP; chamadores internos são confiáveis por padrão. Esta suposição deve ser revisada antes de qualquer exposição externa.
