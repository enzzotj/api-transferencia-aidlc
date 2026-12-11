# System Context Diagram — API de Transferência entre Contas Bancárias

*Esta iniciativa é API-only (backend-to-backend, sem interface de usuário). Este artefato apresenta o diagrama de contexto de sistema no lugar de wireframes de UI. Baseado em `intent-statement`, `scope-document` e `intent-backlog`.*

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

## Diagrama de Contexto do Sistema

```
+----------------------------------+
| Sistema Chamador                 |
| (Produto interno dependente)     |
|                                  |
|  Faz chamadas HTTP REST          |
+----------------------------------+
            |
            | POST /transfers
            | (origem, destino, valor)
            v
+----------------------------------+
| API de Transferencia             |
| (Go, porta HTTP, em memoria)     |
|                                  |
|  +----------------------------+  |
|  | Handler: POST /transfers   |  |
|  |  1. Validar entrada        |  |
|  |  2. Checar mesma conta     |  |
|  |  3. Checar saldo           |  |
|  |  4. Debitar origem         |  |
|  |  5. Creditar destino       |  |
|  |  6. Registrar transferencia|  |
|  +----------------------------+  |
|                                  |
|  +----------------------------+  |
|  | Store em Memoria           |  |
|  |  - Contas (id, saldo)      |  |
|  |  - Transferencias          |  |
|  +----------------------------+  |
+----------------------------------+
            |
            | 200 OK / 4xx Erro
            v
+----------------------------------+
| Sistema Chamador                 |
| (recebe confirmacao ou erro)     |
+----------------------------------+
```

<!-- Text fallback: O sistema chamador faz um POST /transfers para a API de Transferência, que valida a requisição, checa saldo, executa a transferência em memória e retorna confirmação ou erro HTTP ao chamador. Nenhuma dependência externa. -->

## Endpoints do Sistema (MVP)

| Método | Caminho | Responsabilidade | Capacidade |
|---|---|---|---|
| POST | /transfers | Realiza transferência entre contas | C1, C2, C3 |

## Estados Visíveis da API

| Estado | HTTP Status | Situação |
|---|---|---|
| Transferência realizada | 200 OK | Saldo debitado e creditado com sucesso |
| Mesma conta | 400 Bad Request | Conta origem = conta destino |
| Saldo insuficiente | 422 Unprocessable Entity | Saldo da origem menor que o valor |
| Conta não encontrada | 404 Not Found | Conta origem ou destino não existe |
| Requisição inválida | 400 Bad Request | Campos obrigatórios ausentes ou inválidos |

## Assumptions & Open Questions

- [assumption] O sistema chamador é responsável por qualquer autenticação de usuário final; esta API não autentica chamadas no MVP.
- [assumption] A API escuta em uma porta HTTP padrão (ex: 8080); configurável via variável de ambiente.
