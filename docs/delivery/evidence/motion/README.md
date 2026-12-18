# Evidencias — Iteración de movimiento 1 (Home y Atractivos)

Material real generado el 2026-12-17 con Playwright/Chromium contra `http://localhost:3002` (build de producción). Guía: [`docs/design/motion.md`](../../../design/motion.md).

## Vídeos (WebM, grabados con Playwright)

- `recorrido-escritorio.webm` (1280 × 720)
- `recorrido-movil.webm` (390 × 844)

Recorrido de ambos:

1. Entrada del titular en el home.
2. Scroll con parallax del hero.
3. Apertura de la sección oscura y telones de las fotos.
4. Destacados.
5. `/atractivos`: entrada, cambio al filtro "Histórico" y scroll.

## Fotogramas de animación

- `fotograma-hero-0000ms`, `-0250ms`, `-0500ms` y `-1400ms`: las palabras del titular suben desde su máscara.
- `fotograma-telon-450ms` y `-final`: la foto se revela de abajo arriba con zoom.

## Capturas de estado final

`desktop-` (1440 × 900) y `movil-` (390 × 844 a 2×):

| Archivo | Contenido |
|---|---|
| `01-hero` | Hero |
| `02-home-completo` | Home completo |
| `03-narrativa` | Sección de narrativa |
| `04-atractivos` | Catálogo, primera pantalla |
| `05-atractivos-completo` | Catálogo completo |

Las capturas a página completa muestran la sección oscura con el recorte de su posición inicial, porque su apertura depende del scroll.
