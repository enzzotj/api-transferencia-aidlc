# Feasibility & Constraints — Questions

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

---

## Q1. [Arquitetura] Com quais sistemas existentes esta API precisa se integrar?

A. Nenhum — sistema completamente novo sem integrações externas
B. Banco de dados ou sistema de contas existente (legado ou moderno)
C. Sistema de autenticação/autorização existente (ex: IAM, OAuth, LDAP)
D. Outros serviços internos que consomem ou fornecem dados de contas
E. Combinação de integrações — especifique em Other
X. Other (please specify)

[Answer]: A

---

## Q2. [Compliance] Há requisitos regulatórios ou de conformidade aplicáveis?

(Ex: PCI-DSS, LGPD, normas do Banco Central, SOC2, auditoria interna)

A. Não — sistema interno sem regulação externa aplicável
B. LGPD (proteção de dados pessoais dos titulares das contas)
C. Normas do Banco Central do Brasil (mesmo sendo sistema interno)
D. Auditoria interna ou requisitos de rastreabilidade financeira
E. Não definido / precisa de investigação
X. Other (please specify)

[Answer]: A

---

## Q3. [Equipe] Qual é o perfil técnico do time e stack atual?

A. Time experiente em Go (Golang), sem restrições de stack
B. Time experiente em Go, mas sem experiência com APIs financeiras
C. Time misto — alguns membros conhecem Go, outros não
D. Time aprendendo Go — pode haver curva de aprendizado
E. Não definido
X. Other (please specify)

[Answer]: A

---

## Q4. [Restrições] Quais são as restrições de prazo e orçamento?

A. Sem restrições formais — time livre para iterar
B. Prazo fixo definido (ex: data de lançamento do produto dependente)
C. Orçamento limitado — solução deve minimizar custos de infraestrutura
D. Ambos: prazo e orçamento são restrições ativas
E. Não definido ainda
X. Other (please specify)

[Answer]: A

---

## Q5. [Organização] Há bloqueios organizacionais previstos?

(Ex: congelamento de mudanças, prioridades concorrentes, aprovações necessárias)

A. Não — time autônomo, sem dependências organizacionais
B. Pode haver revisão de segurança obrigatória antes de ir para produção
C. Dependência de aprovação de outro time para liberar acesso a dados de contas
D. Freeze de mudanças em períodos específicos (ex: fim de mês)
E. Não identificado ainda
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo das respostas antes de gerar os artefatos:

- **Q1 — Integrações:** Nenhuma — sistema completamente novo sem integrações externas
- **Q2 — Compliance:** Não — sistema interno sem regulação externa aplicável
- **Q3 — Perfil do time:** Time experiente em Go, sem restrições de stack
- **Q4 — Prazo e orçamento:** Sem restrições formais — time livre para iterar
- **Q5 — Bloqueios organizacionais:** Não — time autônomo, sem dependências

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
