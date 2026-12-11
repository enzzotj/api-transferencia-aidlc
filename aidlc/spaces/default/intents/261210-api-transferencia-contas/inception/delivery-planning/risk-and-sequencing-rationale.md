# Risk and Sequencing Rationale

## Heurística: Walking Skeleton First + Risk First

Com apenas 1 Unit, não há escolha de sequência entre Units. O Bolt 1 é ao mesmo tempo o walking skeleton e a entrega final.

## Riscos priorizados

| Risco | Probabilidade | Impacto | Mitigação |
|-------|--------------|---------|-----------|
| Race condition sob concorrência (NFR2) | Média | Alto — saldo negativo | mutex global + `-race` flag nos testes |
| Cobertura < 80% (NFR3) | Baixa | Médio — bloqueia merge | testes escritos por camada (handler, service, repo) |
| Validação de ordem de precedência incorreta | Baixa | Baixo — erro de integração | tabela de ordem em stories.md, testes para cada cenário |

## Rationale

Projeto simples (1 Unit, 1 Bolt) não exige WSJF. A sequência natural é:
1. Implementar `AccountRepository` + testes
2. Implementar `TransferService` + mutex + testes
3. Implementar `TransferHandler` + HTTP server + testes de integração
4. Verificar cobertura e concorrência com `-race`

Esta ordem respeita o DAG de dependências dos componentes e permite teste isolado de cada camada.
