# Constraint Register — API de Transferência entre Contas Bancárias

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

## Technical Constraints

| ID | Restrição | Tipo | Origem | Impacto |
|---|---|---|---|---|
| TC-01 | Armazenamento em memória — dados perdidos em restart | Técnica | Decisão de projeto [desc] | Alto em produção; aceitável para MVP |
| TC-02 | Apenas transferências internas (mesma instituição) no MVP | Técnica | Escopo confirmado [scope][Q1] | Limita casos de uso, mas define boundary claro |
| TC-03 | API REST apenas — sem interface web ou mobile | Técnica | Escopo confirmado [scope] | Sem UI; consumidores são sistemas internos [Q2] |
| TC-04 | Regra de negócio: saldo insuficiente bloqueia transferência | Técnica | Intent statement [desc] | Requer lógica de validação de saldo |
| TC-05 | Regra de negócio: mesma conta origem/destino é rejeitada | Técnica | Intent statement [desc] | Requer validação de identidade de conta |

## Organizational Constraints

| ID | Restrição | Tipo | Origem | Impacto |
|---|---|---|---|---|
| OC-01 | Nenhuma restrição formal de prazo identificada | Organizacional | [Q4] | Time autônomo para iterar |
| OC-02 | Nenhum bloqueio organizacional identificado | Organizacional | [Q5] | Sem dependências externas de aprovação |

## Regulatory Constraints

Nenhum requisito regulatório ou de conformidade externo identificado. [Q2]

A iniciativa é classificada como sistema interno sem regulação do Banco Central, PCI-DSS, LGPD ou SOC2 nesta fase. [Q2]

## Assumptions & Open Questions

- [assumption] A ausência de requisitos regulatórios foi confirmada pelo respondente; caso o produto dependente lide com dados de usuários finais, LGPD poderá ser aplicável em fases futuras.
- [assumption] Sem restrições de orçamento foram identificadas; custos de infraestrutura são irrelevantes dado o uso de armazenamento em memória.
