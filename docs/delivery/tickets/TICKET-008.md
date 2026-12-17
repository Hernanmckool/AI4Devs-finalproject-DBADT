# TICKET-008 — Sistema de diseño y rediseño del frontend

> **Origen:** Plan de la Entrega Final (fase F2); D-EF-07, D-EF-08 y D-EF-09. **Spec:** [SPEC-EF-03](../../specs/final-03-diseno-frontend.md). **Estado:** tokens y componentes base definidos en F1; rediseño completo **implementado en F2** (2026-12-17): home editorial, `/alojamientos`, solicitud y confirmación, pie con "Administración", página 404 y panel con los tokens. Evidencias y contraste en [`evidence/f2/`](../evidence/f2/README.md).

| Campo | Valor |
|---|---|
| Tipo | Frontend Development |
| Prioridad | Imprescindible del MVP final (§7.1 de [`README.md`](README.md#71-historias-imprescindibles-del-mvp-final)) |
| Estimación | Pendiente (C6): no se asignan valores |
| Fase | F2 (tras F7) |
| Historias | HU-001, HU-002, HU-003 |
| Funcionalidad | F01, F04, F05 (presentación) |
| API | Sin cambios |

## 1. Objetivo

Aplicar a todas las pantallas una estética editorial turística contemporánea, responsive y accesible, sin cambiar el comportamiento.

## 2. Alcance

**Incluye:** tokens en `globals.css`, fuentes locales, componentes base y de pantalla, home editorial, traslado del listado de alojamientos a `/alojamientos`, rediseño de catálogo, formulario y panel. Absorbe PEND-01 (presentación del formulario de solicitud).
**No incluye:** 3D, mapa, vídeo, modo oscuro, librerías de UI o animación.

## 3. Tareas verificables

| ID | Fase | Tarea | Evidencia |
|---|---|---|---|
| T8-01 | RED | Ajuste de la URL de entrada en `booking-request.spec.ts` y pruebas de `reducedMotion` y tamaños de pantalla | Salida del fallo esperado |
| T8-02 | GREEN | Rediseño pantalla por pantalla, con las suites en verde después de cada una | Suites en verde |
| T8-03 | Verificación | Capturas a 360, 768 y 1280 px; revisión de teclado, foco y contraste | Capturas en `docs/delivery/evidence/` |

## 4. Criterios de aceptación

EF3-AC01 a EF3-AC07 de [SPEC-EF-03 §6](../../specs/final-03-diseno-frontend.md#6-criterios-de-aceptación-de-f2).

## 5. Definición de terminado

Todas las pantallas rediseñadas, todas las pruebas en verde y evidencia visual en tres tamaños.
