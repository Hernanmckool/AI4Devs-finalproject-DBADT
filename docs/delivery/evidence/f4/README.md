# Evidencias de F4 — Catálogo de atractivos (HU-001, TICKET-001)

Capturas reales de `http://localhost:3002/atractivos` con los datos del seed (`database/seeds/002_attractions.sql`), tomadas con Playwright/Chromium el 2026-12-17.

| Archivo | Qué muestra |
|---|---|
| `desktop-1-inicio.png` | Catálogo a 1280 px: cabecera, búsqueda, categorías y primer atractivo destacado |
| `desktop-1b-destacado.png` | Detalle del destacado con su crédito fotográfico (autor, licencia, original, adaptación) |
| `desktop-3-rejilla.png` | Rejilla asimétrica de 12 columnas |
| `desktop-6-vacio.png` | Estado vacío de una búsqueda sin resultados |
| `desktop-8-api-caida.png` | Error comprensible con reintento (instancia de E2E-A05 con la API inaccesible) |
| `movil-1-inicio.png` | Catálogo a 360 px |
| `movil-3-sin-foto.png` | Atractivo sin fotografía verificable: panel tipográfico, sin imagen ilustrativa (D7) |
| `resultados-pruebas.txt` | Salida de typecheck, unitarias, integración y las dos ejecuciones E2E |

**E2E:** 13 tests. Con `make test-e2e` pasan 12 y se omite 1 (E2E-A05); con `E2E_API_DOWN_URL` y la segunda instancia en marcha pasan los 13 ([testing-strategy.md](../../../architecture/testing-strategy.md)).
