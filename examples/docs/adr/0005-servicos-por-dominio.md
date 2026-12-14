# ADR 0005 — Separar serviços por domínio

- Status: aceita
- Data: 2025-06-15
- Substitui: ADR 0002

## Contexto e problema

O monolito virou gargalo de deploy: três times esperando a mesma janela.

## Decisão

Decidimos separar os serviços por domínio, começando por pedidos.

## Consequências

- Positivas: deploys independentes por time.
- Negativas: rede e observabilidade viram problema de todo dia.

## Alternativas consideradas

- Manter o monolito — descartado pelo gargalo de deploy.
