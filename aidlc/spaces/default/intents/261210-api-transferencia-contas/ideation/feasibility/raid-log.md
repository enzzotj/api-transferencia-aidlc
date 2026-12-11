# RAID Log — API de Transferência entre Contas Bancárias

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

## Risks

| ID | Risco | Probabilidade | Impacto | Resposta |
|---|---|---|---|---|
| R-01 | Perda de dados de transferências em caso de restart da aplicação (armazenamento em memória) | Alta | Alto | Aceitar para MVP; documentar limitação e planejar persistência para versão pós-MVP [desc] |
| R-02 | Escopo expandir informalmente para incluir transferências externas (Pix, TED) sem revisão do design | Baixa | Médio | Manter boundary documentada; qualquer expansão exige nova sessão de planejamento [scope] |
| R-03 | API exposta sem autenticação pode ser chamada por qualquer serviço interno | Média | Médio | Definir mecanismo de autenticação service-to-service durante Requirements Analysis [Q1][Q3] |

## Assumptions

| ID | Suposição | Confirmada Por | Risco se Falsa |
|---|---|---|---|
| A-01 | Armazenamento em memória é suficiente para o MVP | Decisão de projeto [desc] | Precisa de banco de dados; aumenta complexidade do MVP |
| A-02 | Sem regulação externa aplicável nesta fase | [Q2] | Pode exigir conformidade LGPD ou Banco Central em versões futuras |
| A-03 | O time possui experiência sólida em Go | [Q3] | Curva de aprendizado pode atrasar entrega |
| A-04 | Nenhuma autenticação de usuário final nesta API — responsabilidade do chamador | Inferida do contexto [Q1][Q2] | Requer revisão durante Requirements Analysis |

## Issues

Nenhum issue ativo identificado. [Q4][Q5]

## Dependencies

| ID | Dependência | Tipo | Status |
|---|---|---|---|
| D-01 | Produto interno dependente que consumirá a API | Externa (outro time) | Não identificado formalmente — ver R-02 do intent-statement |
| D-02 | Go runtime e toolchain disponíveis no ambiente de desenvolvimento | Técnica | Assumida disponível [Q3] |

## Assumptions & Open Questions

- [assumption] Nenhuma dependência de sistema externo foi identificada; a API opera de forma completamente autônoma para o MVP.
