# ADR 0005 — Fila de mensagens para e-mails

- Status: aceita
- Data: 2025-06-20

## Contexto e problema

Enviar e-mail na requisição deixa o checkout lento quando o provedor falha.

## Decisão

Decidimos enfileirar e-mails e enviar fora da requisição.

## Consequências

- Positivas: checkout não espera o provedor.
- Negativas: e-mail pode atrasar alguns minutos.
