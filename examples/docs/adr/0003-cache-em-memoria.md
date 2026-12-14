# ADR 0003 — Cache em memória para o catálogo

- Status: proposta
- Data: 2025-03-02

## Contexto e problema

A página do catálogo consulta o banco a cada acesso e está lenta no pico.

## Decisão

Propomos cache em memória com TTL de 60 segundos para o catálogo.
