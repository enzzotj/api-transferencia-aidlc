# Intent Statement — API de Transferência entre Contas Bancárias

## Problem Statement

Não existe nenhum mecanismo de transferência entre contas bancárias na organização. [desc][Q1]
A ausência dessa capacidade bloqueia o lançamento de um novo produto ou funcionalidade que depende de transferências entre contas. [Q4]
Esta iniciativa cria essa capacidade do zero, exposta como API REST para consumo por sistemas internos. [desc][Q1][Q2]

## Target Customer

**Consumidor direto:** Sistemas internos da própria organização (backend-to-backend). [Q2]
Esses sistemas precisam de um endpoint confiável para iniciar e confirmar transferências entre contas, sem qualquer interface web ou mobile. [Q2][Q6]

## Success Metrics

O sucesso da API será medido pela taxa de erro: a meta é manter a taxa de falhas abaixo de **0,5% por janela de 24 horas**. [Q3]

## Initiative Trigger

O gatilho é o lançamento de um novo produto ou funcionalidade interna que requer a capacidade de transferência entre contas. Sem esta API, o produto não pode ser entregue. [Q4]

## Initial Scope Signal

- **Initial Scope Signal (workflow-selected):** `mvp` [scope]
- **Boundary confirmada pelo usuário (Q6):** Esta primeira versão entrega apenas a API REST. Interface web ou mobile está explicitamente fora do escopo. [Q6]
- **Tipos de transferência no MVP:** Apenas transferências internas — entre contas da mesma instituição. TED/DOC, Pix e transferências internacionais estão fora do escopo desta versão. [Q5]
- **Regras de negócio incluídas no MVP:** Validação de saldo suficiente antes de processar a transferência; bloqueio de transferência quando conta de origem e conta de destino são a mesma. [Q1][Q5]
- **Restrições técnicas:** API REST em Go (Golang) com armazenamento em memória (sem banco de dados persistente nesta versão). [Q1]

## Assumptions & Open Questions

- [assumption] "Contas bancárias" refere-se a contas gerenciadas pela própria organização, não a contas em outras instituições financeiras externas.
- [assumption] Não há requisito regulatório (Banco Central, Pix, Open Finance) nesta primeira versão; a iniciativa é interna e não-regulada até novo aviso.
- [assumption] A autenticação e autorização entre serviços internos (ex: mTLS, JWT, API key) será definida durante o design técnico.
