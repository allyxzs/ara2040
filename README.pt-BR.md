<p align="center"><img src="assets/demo.gif" alt="ARA 2040 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2040 logo" width="140"></p>

# ARA 2040 — Caderno do Robô Bombeiro

**Caderno para robôs bombeiros: demanda de água versus suprimento e capacidade de limite térmico por unidade, sinalizando unidades que secariam ou superaqueceriam primeiro.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2040/actions/workflows/ci.yml/badge.svg)

## O que faz

Caderno para robôs bombeiros: demanda de água versus suprimento e capacidade de limite térmico por unidade, sinalizando unidades que secariam ou superaqueceriam primeiro.

Cada item traz `demand`, `capacity` e `urgency` (1–5). O planejador calcula utilização, folga, pontuação de prioridade (urgência × utilização), estado OK/atenção/crítico, totais e uma recomendação (ampliar, rebalancear ou monitorar).

- Unique dark premium dashboard: fireground robot hose, accent `#4ade80`
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 2040](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Go, standard library only.

```bash
./bin/ara2040 demo
./bin/ara2040 plan exemplo/items.json
./bin/ara2040 grafico assets/grafico.svg
./bin/ara2040 serve   # http://127.0.0.1:20400
make check
```

## Demo determinística

```text
$ ./bin/ara2040 demo
ARA 2040 — Firefighting Robot Notebook (demo, 2026-12-18)
... utilization, headroom, priority score and status per item (L/min) ...
```

## Exemplo de entrada

Dados fictícios e fixos em [`exemplo/items.json`](exemplo/items.json), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2040","porta":20400}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/plan` | plan from JSON body `{"items":[...]}` |

## Testes

```bash
make check
```

Cobre a matemática do núcleo, validação, os três dicionários da UI (mesmas chaves), links dos READMEs e a API local.

## Privacidade

Local primeiro: escuta só em `127.0.0.1`, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências.

## Limites honestos

Apenas apoio ao planejamento, baseado só nos números que você fornece. Não lê sensores, não controla equipamentos e não substitui orientação profissional, de segurança, ambiental ou oficial. Dados da demo são fictícios e fixos (2026-12-18).

## Licença

MIT © 2026 allyxzs
