# Intent Capture & Framing — Questions

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

---

## Q1. [Negócio] Qual é o problema de negócio que esta API resolve?

Que dor ou limitação hoje leva a construir uma API de transferência entre contas bancárias?

A. Não existe nenhum mecanismo de transferência entre contas e precisa-se criar do zero
B. Existe um mecanismo manual ou legado que precisa ser automatizado/modernizado
C. A solução atual existe mas tem problemas de confiabilidade, desempenho ou segurança
D. É necessário expor uma capacidade existente como API para integração com outros sistemas
E. Outro contexto de negócio
X. Other (please specify)

[Answer]: A

---

## Q2. [Negócio] Quem é o cliente/usuário desta API?

A. Clientes pessoa física (usuários finais de um aplicativo bancário ou fintech)
B. Clientes pessoa jurídica (empresas que fazem pagamentos e transferências)
C. Sistemas internos da própria organização (backend-to-backend)
D. Parceiros externos (outras instituições financeiras, fintechs)
E. Uma combinação dos itens acima (especifique em Other)
X. Other (please specify)

[Answer]: C

---

## Q3. [Negócio] Como o sucesso será medido?

Quais métricas indicam que a API está entregando valor?

A. Volume de transferências processadas com sucesso por dia/mês
B. Taxa de erro abaixo de um limiar definido (ex: menos de 0,1% de falhas)
C. Latência de resposta dentro de um SLA (ex: p99 < 2 segundos)
D. Redução de custos operacionais em relação ao processo atual
E. Não definido ainda
X. Other (please specify)

[Answer]: B

---

## Q4. [Negócio] Qual é o gatilho para esta iniciativa agora?

A. Requisito regulatório ou de compliance (ex: Pix, Open Finance, normas do Banco Central)
B. Lançamento de novo produto ou funcionalidade que depende de transferências
C. Substituição de sistema legado ou dívida técnica
D. Oportunidade de mercado ou demanda de cliente específico
E. Não definido ainda
X. Other (please specify)

[Answer]: B

---

## Q5. [Produto] Quais tipos de transferência esta primeira versão deve suportar?

A. Transferência entre contas da mesma instituição (interna)
B. TED/DOC (transferência para outras instituições)
C. Pix (transferência instantânea via chave Pix, QR code ou dados bancários)
D. Apenas A (interna) para o MVP
E. Combinação — especifique em Other
X. Other (please specify)

[Answer]: D

---

## Q6. [Produto] O que esta primeira versão explicitamente NÃO fará?

Considerando o escopo mvp já escolhido, o que fica fora desta primeira versão do produto?

A. Transferências internacionais (câmbio)
B. Pagamento de boletos e contas
C. Estorno/cancelamento de transferências já processadas
D. Interface web ou mobile (apenas API REST)
E. Nenhuma exclusão explícita definida ainda
X. Other (please specify)

[Answer]: D

---

## Q7. [Negócio] Quem são os principais stakeholders e o que cada um prioriza?

A. Apenas o time de desenvolvimento interno (sem outros stakeholders formais)
B. Time de desenvolvimento + área de negócio/produto
C. Time de desenvolvimento + área jurídica/compliance + negócio
D. Time de desenvolvimento + clientes externos que consumirão a API
E. Não identificado ainda
X. Other (please specify)

[Answer]: A

---

## Q8. [Negócio] Existe algum requisito de comunicação ou cadência de reporte?

A. Não — equipe pequena, comunicação informal
B. Demos/revisões regulares com stakeholders (semanal/quinzenal)
C. Relatórios formais de progresso para gestão ou auditoria
D. Integração com ferramentas de gestão de projeto (Jira, Linear, etc.)
E. Não definido ainda
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo das respostas antes de gerar os artefatos:

- **Q1 — Problema de negócio:** Não existe nenhum mecanismo de transferência entre contas e precisa-se criar do zero
- **Q2 — Cliente/usuário:** Sistemas internos da própria organização (backend-to-backend)
- **Q3 — Métrica de sucesso:** Taxa de erro abaixo de um limiar definido
- **Q4 — Gatilho da iniciativa:** Lançamento de novo produto ou funcionalidade que depende de transferências
- **Q5 — Tipos de transferência:** Apenas transferência interna (entre contas da mesma instituição) para o MVP
- **Q6 — Fora do escopo:** Interface web ou mobile — apenas API REST
- **Q7 — Stakeholders:** Apenas o time de desenvolvimento interno
- **Q8 — Comunicação:** Equipe pequena, comunicação informal

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct

---

## Assumption Confirmation

As seguintes suposições foram identificadas nos artefatos:

**De intent-statement.md:**
1. "Contas bancárias" refere-se a contas gerenciadas pela própria organização, não a contas em outras instituições financeiras externas.
2. Não há requisito regulatório (Banco Central, Pix, Open Finance) nesta primeira versão; a iniciativa é interna e não-regulada até novo aviso.
3. A autenticação e autorização entre serviços internos (ex: mTLS, JWT, API key) será definida durante o design técnico.

**De stakeholder-map.md:**
4. Não foram identificados stakeholders externos (negócio, compliance, clientes finais) para esta iniciativa. Caso um produto externo consuma a API, novos stakeholders poderão ser adicionados em fases posteriores.
5. A decisão de escopo e prioridade está concentrada no time de desenvolvimento sem um product owner ou gestor externo formal.

A. Accept assumptions
B. Convert to follow-up questions

[Answer]: A. Accept assumptions
