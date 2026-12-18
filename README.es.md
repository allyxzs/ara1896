<p align="center"><img src="assets/demo.gif" alt="ARA 1896 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1896 logo" width="120"></p>

# ARA 1896 — Atlas de Viajes por Carretera en Brasil

**Escudos verdes de carretera — distancia, ritmo y combustible por ruta brasileña, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1896/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1896 es un atlas de viajes por las carreteras brasileñas: desde rutas que describes (carretera, origen/destino, región, km, días, destacados) más precio y consumo de combustible, calcula litros y costo, bandas de ritmo en km/día, totales por región y la ruta más larga.

- Héroe escudo verde de carretera, franja horizontal de rutas
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1896](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1896 demo
./bin/ara1896 atlas exemplo/routes.json
./bin/ara1896 grafico assets/grafico.svg
./bin/ara1896 serve   # http://127.0.0.1:18960
make check
```

## Demo determinista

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

## Entrada de ejemplo

Mira [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | verificación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/atlas` | calcular el atlas para rutas |

## Pruebas

```bash
make check
```

Las pruebas Go cubren matemática de combustible, bandas de ritmo, totales por región, validación, endpoints HTTP health/demo, la página trilingüe y los tres README.

## Privacidad

Funciona solo en `127.0.0.1:18960`. Sin red externa, sin CDN, sin telemetría, sin cuentas. Tus datos nunca salen de tu máquina.

## Límites honestos

Distancias, días y combustible son estimaciones de planificación desde tus números — sin tráfico en vivo, estado de la vía, peajes ni precios. Revisa fuentes oficiales (DNIT/PRF) antes de conducir; las bandas de ritmo no son consejo de seguridad.

## Licencia

MIT — mira [LICENSE](LICENSE).
