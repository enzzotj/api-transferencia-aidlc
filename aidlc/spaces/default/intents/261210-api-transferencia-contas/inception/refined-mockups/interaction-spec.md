# Interaction Specification — API de Transferência entre Contas Bancárias

> Referenciado de: wireframes, user-flow, stories, requirements

## Fluxos de Interação

### Fluxo 1: Transferência bem-sucedida (US1.1)

```
Estado inicial: saldo(A) = X, saldo(B) = Y, X >= amount_cents > 0, A != B, ambas existem
Trigger: POST /transfers {from: A, to: B, amount: N}
Passos:
  1. Adquirir mutex global (ou por conta)
  2. Validar campos → OK
  3. Validar A != B → OK
  4. Validar amount > 0 → OK
  5. Buscar conta A → encontrada
  6. Buscar conta B → encontrada
  7. Verificar saldo(A) >= N → OK
  8. saldo(A) -= N
  9. saldo(B) += N
  10. Registrar transferência (id, from, to, amount, timestamp)
  11. Liberar mutex
  12. Retornar 200 OK com objeto de transferência
Estado final: saldo(A) = X - N, saldo(B) = Y + N
```

### Fluxo 2: Rejeição por saldo insuficiente (US1.2)

```
Estado inicial: saldo(A) = X, X < amount_cents
Trigger: POST /transfers {from: A, to: B, amount: N}
Passos até falha:
  1-7. Validações passam até verificar saldo
  7. saldo(A) < N → rejeitar
  8. Liberar mutex
  9. Retornar 422 + {"error": "insufficient balance"}
Estado final: saldos inalterados
```

### Fluxo 3: Rejeição por campos inválidos (US1.5)

```
Trigger: POST /transfers com campo ausente, vazio ou amount <= 0
Passos: Validação inicial falha antes de adquirir mutex
  1. Detectar campo inválido → retornar 400 imediatamente
Nenhum lock adquirido; nenhum estado alterado
```

## Estados do Sistema

| Estado | Descrição | Gatilho |
|---|---|---|
| Idle | Nenhuma operação em andamento | — |
| Processing | Mutex adquirido; operação em curso | Requisição válida recebida |
| Error | Requisição rejeitada | Validação falha |

## Concorrência

O mutex serializa transferências que tocam a mesma conta de origem. Duas requisições concorrentes para contas totalmente distintas podem processar em paralelo (se a granularidade do mutex for por conta), mas no MVP um mutex global é aceitável dado o uso esperado de baixa concorrência.

## Contrato de Erro

Todos os erros seguem o formato:
```json
{ "error": "<mensagem em inglês, descritiva>" }
```

A mensagem é legível por humanos e destina-se a logs do chamador, não à exibição direta ao usuário final.
