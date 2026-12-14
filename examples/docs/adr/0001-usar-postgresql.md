# ADR 0001 — Usar PostgreSQL como banco principal

- Status: aceita
- Data: 2025-01-10

## Contexto e problema

Precisamos de transações e consultas relacionais para pedidos e estoque.

## Decisão

Decidimos usar PostgreSQL como banco principal.

## Consequências

- Positivas: transações ACID e consultas ricas.
- Negativas: operação de um banco a mais para cuidar.

## Alternativas consideradas

- SQLite — descartado pela concorrência de escrita.
