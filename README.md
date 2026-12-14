# ARA 453 · Caderno

![Demonstração do ARA 453 Caderno](assets/demo.gif)

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 453 Caderno" width="140">
</p>

## Cada decisão, na sua página

O **Caderno** é um gerador e auditor de **ADRs** (registros de decisão
arquitetural) **100% local e privado**, escrito em Go usando somente a
biblioteca padrão. Ele lê os arquivos Markdown das decisões do seu projeto,
confere a **numeração** (duplicados e lacunas), o **status** de cada página
(proposta, aceita, rejeitada, substituída, obsoleta, rascunho — em português
ou inglês), as **seções obrigatórias** (contexto, decisão, consequências), as
**datas** e os **links de substituição** nos dois sentidos: quem substitui
quem, link para ADR que não existe, link assimétrico e até ciclo de
substituição. E quando chega a hora da próxima decisão, ele **gera a página
nova** a partir de um template, já com o próximo número livre da pasta.

Faz parte da família **ARA 4xx** — ferramentas de desenvolvimento locais e
privadas, especialistas que rodam na sua máquina sem mandar código para a
nuvem.

![Interface do Caderno: caderno pautado de argolas com adesivos de status](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## A interface: um caderno pautado de argolas

A página local não é um painel genérico: é a **folha de um caderno escolar**
sobre a mesa de madeira — argolas de metal descendo pela esquerda, furos na
folha, linhas azuis pautadas e a **margem vermelha** dupla. Os títulos são
escritos "à mão" (pilhas de fontes do sistema, nenhum CDN), os totais viram
**adesivos coloridos colados tortos** (nota do caderno, páginas por status,
próxima página) e os achados da auditoria aparecem como **anotações de caneta
vermelha** da professora. Embaixo, o formulário para escrever a próxima
página gera a prévia do Markdown na hora, com botão para baixar o `.md`.

## Privacidade, sem letra miúda

- **Sem rede.** O programa não faz nenhuma requisição externa e não tem
  telemetria; suas decisões arquiteturais nunca saem desta máquina.
- **Auditar nunca escreve.** `scan`, `demo` e a prévia da web (`/api/gerar`)
  apenas leem. Quem escreve arquivo é só o comando explícito
  `bin/ara453 novo`, e ele **nunca sobrescreve** uma página existente.
- **Nunca executa código do projeto.** Só lê arquivos `.md` de até 1 MB
  (no máximo 500 ADRs, até 5 níveis de pasta, pulando `.git`, `node_modules`
  e afins).
- **Servidor só local.** A interface web escuta exclusivamente em
  `127.0.0.1:4530` — não é acessível de outras máquinas da rede.
- **Sem dependências próprias.** O `go.mod` não declara nenhum módulo
  externo; é só a biblioteca padrão do Go.

## Como usar

Requer Go 1.22 ou mais novo. Sem instalar nada:

```sh
bin/ara453 demo                    # audita o exemplo embutido (examples/)
bin/ara453 scan ~/meu-projeto      # audita os ADRs de uma pasta
bin/ara453 scan ~/meu-projeto --json
bin/ara453 novo "Usar fila para e-mails"                 # cria docs/adr/NNNN-....md
bin/ara453 novo "Trocar o cache" --pasta docs/adr --substitui 3 --status proposta
bin/ara453 serve                   # interface web em http://127.0.0.1:4530
bin/ara453 grafico                 # regenera assets/grafico.svg da demo
bin/ara453 help
```

Também há `make test`, `make demo`, `make grafico` e `make serve`.

### O que conta como ADR

Arquivos `.md` cujo nome começa com número (`0007-usar-fila.md`,
`adr-0007-....md`) ou que moram numa pasta `adr/`, `adrs/`, `decisions/` ou
`decisoes/`. `README.md`, `index.md` e templates são ignorados. De cada
página o Caderno extrai número, título (`# ...`), status (linha
`- Status: aceita`, seção `## Status` estilo MADR, ou
`substituída por ADR 0005`), data (`- Data: AAAA-MM-DD`), links
`Substitui: ADR NNNN` / `substituída por ADR NNNN` (inclusive links Markdown
para `NNNN-....md`) e as seções presentes.

### A auditoria, achado por achado

| Gravidade | Achados |
|---|---|
| alta | número duplicado, página sem número, sem status, substituída sem dizer por quem, aceita mas declarada substituída, link para ADR inexistente, ciclo de substituição |
| média | status não reconhecido, data inválida, falta seção de contexto/decisão/consequências, link assimétrico (um lado declara, o outro não) |
| baixa | lacuna na numeração, sem data, nome fora do padrão `NNNN-titulo-em-kebab.md` |

A **nota do caderno** (0–100) desconta 12 por achado alto, 6 por médio e 2
por baixo. É um termômetro para acompanhar a arrumação, não um julgamento da
qualidade das decisões.

### A página gerada

```markdown
# ADR 0007 — Usar fila para e-mails

- Status: proposta
- Data: 2026-12-14
- Substitui: ADR 0003

## Contexto e problema
...
## Decisão
...
## Consequências
...
## Alternativas consideradas
...
```

O `novo` calcula o próximo número a partir da pasta (maior número + 1),
recusa `--substitui` apontando para ADR inexistente e lembra você de marcar a
página antiga como substituída, para fechar o link dos dois lados.

### API local (JSON)

| Rota | Método | O que faz |
|---|---|---|
| `/api/saude` | GET | `{"ok":true,...}` |
| `/api/demo` | GET | relatório da demo determinística |
| `/api/scan` | POST `{"pasta":"..."}` | relatório da pasta indicada |
| `/api/gerar` | POST `{"titulo":"...","pasta":"...","contexto":"...","decisao":"...","consequencias":"...","status":"proposta","substitui":3}` | prévia `{numero, arquivo, conteudo}` — **não escreve nada** |

Erros vêm como `{"erro":"..."}` com HTTP 400 (entrada inválida), 404 (rota ou
pasta não encontrada) e 405 (método errado).

## A demo determinística

`examples/docs/adr/` traz seis páginas com problemas plantados de propósito:
o **0005 duplicado**, a **lacuna do 0004**, uma proposta **sem seção de
consequências** e uma decisão com status **"em revisão" e sem data**. A
auditoria encontra exatamente 5 achados, nota **72/100** e próxima página
**0007** — sempre igual, em qualquer máquina. O `assets/grafico.svg` é gerado
dessa demo pelo comando `grafico` e conferido byte a byte no CI.

## Limitações honestas

- É um auditor de **forma**, não de conteúdo: ele não julga se a decisão foi
  boa, nem lê o texto das seções além dos títulos.
- Status e links são lidos por padrões de texto (pt/en); formatos muito
  exóticos podem passar como "status desconhecido" — o que, no fundo, é o
  achado certo: padronize a página.
- A nota é uma heurística simples de contagem; trate como termômetro.
- Sem histórico do Git: o Caderno olha o estado atual da pasta, não quem
  mudou o quê nem quando (a data vale a que está escrita na página).
- A prévia web não grava arquivo de propósito; gravar é o `novo` no terminal
  ou o download do `.md`.

## Estrutura

```
adr.go          parser de ADRs, auditoria e gerador por template
main.go         CLI: demo / scan / novo / serve / grafico / help
server.go       API JSON local (200/400/404/405)
ui.go           interface do caderno pautado (HTML embutido, sem CDN)
grafico.go      gráfico SVG determinístico da demo
adr_test.go     testes (demo, parser, links, ciclo, gerador, API)
examples/       seis ADRs de exemplo com problemas plantados
assets/         logo.svg, demo.gif, print.png, grafico.svg
tools/          make_gifs.py — regenera demo.gif e print.png (PIL, 820×460)
bin/ara453      lançador (compila e roda do código-fonte local)
```

## Licença

MIT — veja [LICENSE](LICENSE). Projeto de **allyxzs**, família ARA 4xx.
