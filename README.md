<p align="center"><img src="assets/logo.svg" width="110" alt="ARA 1152 logo"></p>

# ARA 1152 — Senior Diary

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> A gentle daily diary of mood, sleep, appetite and pain — trends you can show the family.

## What it does

Records daily entries (mood, sleep hours, appetite, pain) and computes averages, the mood trend from first to last entry and simple attention flags such as repeated high pain.

![Screenshot](assets/print.png)

![Chart](assets/grafico.svg)

## Demo (offline, fixed fictional data)

```bash
./bin/ara1152 demo
# {"entries":5,"mood_avg":4.2,"sleep_avg":6.8,"appetite_avg":3.6,"pain_avg":2.8,"mood_trend":2,"flags":[]}
```

## Run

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

## Tests

```bash
make check
```

Tests cover the core logic, the three interface languages (equivalent EN/PT/ES dictionaries, selector, saved preference) and that the three READMEs exist and link to each other.

## Privacy

Local and private: binds only to `127.0.0.1:11520`, standard library only, zero dependencies, no cloud, no CDN, no telemetry. Your data never leaves your machine.

## Honest limits

Honest limit: this tool organizes information only and does not replace a health professional. For symptoms, medication or emergencies, seek qualified care. Scores, averages and plans are simple organizational aids based only on the numbers you type in; they are not a diagnosis, prescription or medical assessment.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
