# Interaction Flow — API de Transferência entre Contas Bancárias

*Fluxos de interação do sistema para uma API backend-to-backend. Baseado em `intent-statement`, `scope-document` e `intent-backlog`.*

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

## Fluxo Principal: Realizar Transferência (C1 + C2 + C3)

```
Chamador                     API de Transferencia
   |                                |
   |-- POST /transfers ------------>|
   |   {from, to, amount}           |
   |                                |
   |                   [Validar campos obrigatorios]
   |                                |
   |                   [from == to?]
   |                       |   |
   |                      Sim  Nao
   |                       |   |
   |<-- 400 Bad Request ---|   |
   |   "origem = destino"      |
   |                   [Buscar conta 'from']
   |                           |
   |                   [conta existe?]
   |                       |   |
   |                      Nao  Sim
   |                       |   |
   |<-- 404 Not Found -----|   |
   |                   [Buscar conta 'to']
   |                           |
   |                   [conta existe?]
   |                       |   |
   |                      Nao  Sim
   |                       |   |
   |<-- 404 Not Found -----|   |
   |                   [saldo(from) >= amount?]
   |                       |   |
   |                      Nao  Sim
   |                       |   |
   |<-- 422 Insuficiente---|   |
   |                   [Debitar from]
   |                   [Creditar to]
   |                   [Registrar transferencia]
   |                           |
   |<-- 200 OK -----------------|
   |   {id, from, to, amount,  |
   |    timestamp}              |
```

<!-- Text fallback: O chamador envia POST /transfers com origem, destino e valor. A API valida sequencialmente: mesma conta (400), existência das contas (404), saldo suficiente (422). Se todas as validações passam, debita a origem, credita o destino, registra a transferência e retorna 200 com os detalhes. -->

## Fluxos de Erro

| Passo | Condição de Falha | Resposta |
|---|---|---|
| Validação de entrada | Campo ausente ou tipo inválido | 400 Bad Request com descrição |
| Verificação de mesma conta | `from == to` | 400 Bad Request |
| Busca de conta origem | Conta não encontrada | 404 Not Found |
| Busca de conta destino | Conta não encontrada | 404 Not Found |
| Verificação de saldo | `saldo < amount` | 422 Unprocessable Entity |

## Fluxos Fora do Escopo (MVP)

- Estorno de transferência — não implementado
- Histórico de transferências (GET /transfers) — pós-MVP
- Consulta de saldo (GET /accounts/{id}/balance) — pós-MVP
- Autenticação do chamador — responsabilidade do chamador

## Assumptions & Open Questions

- [assumption] O formato do corpo da requisição é JSON; o Content-Type `application/json` é esperado.
- [assumption] O identificador de conta (`id`) é uma string; o formato exato (UUID, número, string arbitrária) será definido em Domain Design.
- [assumption] A operação de débito + crédito é atômica no contexto do armazenamento em memória (single-threaded ou mutex); a estratégia de concorrência será definida em Domain Design.
