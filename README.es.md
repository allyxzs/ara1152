<p align="center"><img src="assets/logo.svg" width="110" alt="ARA 1152 logo"></p>

# ARA 1152 — Diario de Mayores

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Un diario amable de ánimo, sueño, apetito y dolor — tendencias para mostrar a la familia.

## Qué hace

Registra notas diarias (ánimo, horas de sueño, apetito, dolor) y calcula promedios, la tendencia del ánimo de la primera a la última nota y señales simples de atención, como dolor alto repetido.

![Captura](assets/print.png)

![Gráfico](assets/grafico.svg)

## Demo (sin conexión, datos ficticios fijos)

```bash
./bin/ara1152 demo
# {"entries":5,"mood_avg":4.2,"sleep_avg":6.8,"appetite_avg":3.6,"pain_avg":2.8,"mood_trend":2,"flags":[]}
```

## Cómo ejecutar

```bash
./bin/ara1152 serve          # http://127.0.0.1:11520
./bin/ara1152 diary exemplo/diario.json
./bin/ara1152 grafico assets/grafico.svg
./bin/ara1152 --version
```

The web interface is trilingual (EN default, PT, ES) with a visible selector; the choice is saved in localStorage.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1152","porta":11520}`
- `GET /api/demo`
- `POST /api/diary` with the JSON shape of `exemplo/diario.json`

## Pruebas

```bash
make check
```

Tests cover the core logic, the three interface languages (equivalent EN/PT/ES dictionaries, selector, saved preference) and that the three READMEs exist and link to each other.

## Privacidad

Local and private: binds only to `127.0.0.1:11520`, standard library only, zero dependencies, no cloud, no CDN, no telemetry. Your data never leaves your machine.

## Límites honestos

Límite honesto: esta herramienta solo organiza información y no sustituye a un profesional de salud. Para síntomas, medicamentos o emergencias, busque atención cualificada. Scores, averages and plans are simple organizational aids based only on the numbers you type in; they are not a diagnosis, prescription or medical assessment.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
