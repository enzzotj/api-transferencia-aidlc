# Domain Design — Questions

## Sources

- requirements
- stories
- team-practices

---

## Q1. [Arquitetura] Como as contas bancárias são inicializadas em memória?

Precisamos de um mecanismo para popular as contas com seus saldos iniciais quando a API inicia. R-02 do requirements-analysis apontou que isso deve ser decidido antes de Construction.

A. Hardcoded no código-fonte — um conjunto fixo de contas com saldos predefinidos (ex: contas "A", "B", "C" com saldo 10000 centavos cada)
B. Variáveis de ambiente ou arquivo de configuração JSON carregado na inicialização
C. Endpoint de setup (POST /accounts) disponível apenas antes da primeira transferência
D. Seed automático: a primeira transferência que mencionar uma conta desconhecida cria essa conta com saldo zero
X. Other (please specify)

[Answer]: A

---

## Q2. [Arquitetura] Qual é a granularidade do mutex para controle de concorrência?

Mutex global serializa todas as transferências; mutex por conta de origem permite paralelismo entre transferências de contas distintas.

A. Mutex global — mais simples; aceitável dado uso esperado de baixa concorrência
B. Mutex por conta de origem — melhor throughput; mais complexo de implementar corretamente
C. Mutex por par (origem, destino) — máximo paralelismo; mais complexo ainda
D. Sem mutex no MVP — aceitar eventual inconsistência e tratar como limitação conhecida
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar o design de domínio:

- **Q1 — Inicialização de contas:** Hardcoded no código-fonte — conjunto fixo de contas com saldos predefinidos
- **Q2 — Granularidade de mutex:** Mutex global — mais simples, aceitável com baixa concorrência esperada

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
