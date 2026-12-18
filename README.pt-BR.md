<p align="center"><img src="assets/demo.gif" alt="ARA 1896 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1896 logo" width="120"></p>

# ARA 1896 — Atlas de Viagens Rodoviárias pelo Brasil

**Escudos verdes das rodovias — distância, ritmo e combustível por rota brasileira, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1896/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1896 é um atlas de viagens pelas rodovias brasileiras: a partir de rotas que você descreve (rodovia, origem/destino, região, km, dias, destaques) mais preço e consumo de combustível, ele calcula litros e custo, faixas de ritmo em km/dia, totais por região e a rota mais longa.

- Herói escudo verde de rodovia, faixa horizontal de rotas
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1896](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1896 demo
./bin/ara1896 atlas exemplo/routes.json
./bin/ara1896 grafico assets/grafico.svg
./bin/ara1896 serve   # http://127.0.0.1:18960
make check
```

## Demo determinística

```text
ARA 1896 — Brazil Road Trip Atlas (demo, 2026-12-18)
- BR-230 Transamazônica             Cabedelo → Lábrea  4260 km  14 d  304 km/day  balanced 355.0 L  R$ 2130.00
- BR-040 Planalto Central           Brasília → Rio de Janeiro  1170 km  3 d  390 km/day  balanced 97.5 L  R$ 585.00
- BR-116 Sertão Baiano              Fortaleza → Feira de Santana  1020 km  3 d  340 km/day  balanced 85.0 L  R$ 510.00
- BR-319 Amazônia Ocidental         Manaus → Porto Velho  880 km  4 d  220 km/day  relaxed  73.3 L  R$ 440.00
- BR-101 Litoral Nordestino         Recife → Salvador  840 km  3 d  280 km/day  relaxed  70.0 L  R$ 420.00
- BR-101 Costa Catarinense-Gaúcha   Florianópolis → Porto Alegre  460 km  2 d  230 km/day  relaxed  38.3 L  R$ 230.00
6 routes · 8630 km · 29 days · 719.2 L · R$ 4315.00 · longest Transamazônica
  region Norte          5140 km (2 routes)
  region Nordeste       1860 km (2 routes)
  region Centro-Oeste   1170 km (1 routes)
  region Sul            460 km (1 routes)
```

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/atlas` | calcular o atlas para rotas |

## Testes

```bash
make check
```

Testes Go cobrem matemática de combustível, faixas de ritmo, totais por região, validação, endpoints HTTP health/demo, a página trilíngue e os três READMEs.

## Privacidade

Roda só em `127.0.0.1:18960`. Sem rede externa, sem CDN, sem telemetria, sem contas. Seus dados nunca saem da sua máquina.

## Limites honestos

Distâncias, dias e combustível são estimativas de planejamento dos seus números — sem trânsito ao vivo, condições da via, pedágios ou preços. Confira fontes oficiais (DNIT/PRF) antes de dirigir; faixas de ritmo não são recomendação de segurança.

## Licença

MIT — veja [LICENSE](LICENSE).
