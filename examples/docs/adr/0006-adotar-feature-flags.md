# ADR 0006 — Adotar feature flags

- Status: em revisão

## Contexto e problema

Queremos liberar funcionalidades aos poucos, sem deploy novo.

## Decisão

Decidimos avaliar uma biblioteca de feature flags própria e simples.

## Consequências

- Positivas: liberação gradual e desligamento rápido.
- Negativas: flags velhas viram dívida se ninguém limpar.
