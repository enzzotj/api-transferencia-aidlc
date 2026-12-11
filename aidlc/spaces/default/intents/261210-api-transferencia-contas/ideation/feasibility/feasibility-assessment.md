# Feasibility Assessment — API de Transferência entre Contas Bancárias

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

## Technical Viability

**Verdict: VIABLE** — A iniciativa é tecnicamente sólida para o escopo MVP definido.

### Rationale [desc][Q1][Q3]

A API é um sistema novo (greenfield), sem integrações externas obrigatórias. O time é experiente em Go, a linguagem escolhida. O armazenamento em memória elimina dependências de infraestrutura de banco de dados. O domínio do problema — transferência entre contas internas, com validação de saldo e bloqueio de mesma conta — é bem delimitado e implementável em tempo curto. Nenhum requisito de conformidade externa foi identificado. [Q1][Q2][Q3][Q4][Q5]

### Technology Stack Assessment [desc][Q3]

| Componente | Escolha | Risco | Justificativa |
|---|---|---|---|
| Linguagem | Go (Golang) | Baixo | Time experiente; idiomático para APIs HTTP performáticas [Q3] |
| Framework HTTP | net/http stdlib ou Gin/Chi | Baixo | Ecossistema maduro; stdlib suficiente para MVP [Q3] |
| Armazenamento | Em memória (map/struct) | Baixo-médio | Adequado para MVP; sem persistência significa perda de dados em restart [desc] |
| Testes | Go testing stdlib | Baixo | Nativo à linguagem; cobertura de 80% exigida pelo escopo mvp [scope] |

### Risk Summary [Q1][Q4][Q5]

| Risco | Probabilidade | Impacto | Mitigação |
|---|---|---|---|
| Perda de dados em restart (armazenamento em memória) | Alta | Alto para produção | Aceitável para MVP; documentar como limitação conhecida |
| Falta de persistência dificulta auditoria de transferências | Média | Médio | Registrar log de transferências em memória durante a sessão |
| Escopo aumentar sem restrições formais | Baixa | Médio | Manter boundary do MVP explícita conforme intent-statement [desc] |

## Assumptions & Open Questions

- [assumption] O armazenamento em memória é explicitamente aceito para o MVP; em produção seria substituído por um banco de dados persistente.
- [assumption] A API não requer autenticação no MVP; isso é uma decisão de design que deve ser confirmada durante Requirements Analysis.
- [assumption] O "produto dependente" que consome esta API será responsável por qualquer autenticação de usuários finais — esta API autentica apenas chamadas service-to-service.
