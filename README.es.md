<p align="center"><img src="assets/demo.gif" alt="ARA 2040 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2040 logo" width="140"></p>

# ARA 2040 — Cuaderno del Robot Bombero

**Cuaderno para robots bomberos: demanda de agua frente a suministro y capacidad de límite térmico por unidad, señalando unidades que se secarían o sobrecalentarían primero.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2040/actions/workflows/ci.yml/badge.svg)

## Qué hace

Cuaderno para robots bomberos: demanda de agua frente a suministro y capacidad de límite térmico por unidad, señalando unidades que se secarían o sobrecalentarían primero.

Cada elemento lleva `demand`, `capacity` y `urgency` (1–5). El planificador calcula utilización, margen, puntuación de prioridad (urgencia × utilización), estado OK/atención/crítico, totales y una recomendación (ampliar, reequilibrar o monitorear).

- Unique dark premium dashboard: fireground robot hose, accent `#4ade80`
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 2040](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Go, standard library only.

```bash
./bin/ara2040 demo
./bin/ara2040 plan exemplo/items.json
./bin/ara2040 grafico assets/grafico.svg
./bin/ara2040 serve   # http://127.0.0.1:20400
make check
```

## Demo determinista

```text
$ ./bin/ara2040 demo
ARA 2040 — Firefighting Robot Notebook (demo, 2026-12-18)
... utilization, headroom, priority score and status per item (L/min) ...
```

## Ejemplo de entrada

Datos ficticios y fijos en [`exemplo/items.json`](exemplo/items.json), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2040","porta":20400}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/plan` | plan from JSON body `{"items":[...]}` |

## Pruebas

```bash
make check
```

Cubre las matemáticas del núcleo, validación, los tres diccionarios de la UI (mismas claves), enlaces de los README y la API local.

## Privacidad

Local primero: escucha solo en `127.0.0.1`, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias.

## Límites honestos

Solo apoyo a la planificación, basado únicamente en los números que usted proporciona. No lee sensores, no controla equipos ni reemplaza la orientación profesional, de seguridad, ambiental u oficial. Los datos de la demo son ficticios y fijos (2026-12-18).

## Licencia

MIT © 2026 allyxzs
