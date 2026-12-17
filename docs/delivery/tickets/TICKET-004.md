# TICKET-004 — Backend del catálogo de atractivos

> **Origen:** PEND-02 de [`README.md` §7.2](README.md#72-historias--tickets-accionables); decisión D-EF-03 y D-EF-04 en [SPEC-EF-00](../../specs/final-00-decisiones.md). **Spec:** [SPEC-EF-01](../../specs/final-01-atractivos.md). **Estado:** implementado en F3 y revisado (2026-12-17); commit local autorizado.

| Campo | Valor |
|---|---|
| Tipo | Backend Development |
| Prioridad | Imprescindible del MVP final (§7.1 de [`README.md`](README.md#71-historias-imprescindibles-del-mvp-final)) |
| Estimación | Pendiente (C6): no se asignan valores |
| Fase | F3 |
| Historia | [HU-001](../../user-stories/HU001.md) |
| Funcionalidad | F01 |
| API | `GET /api/v1/attractions`, `GET /api/v1/categories` |
| Entidades | `categories`, `attractions`, `attraction_categories`, `attraction_images` (vía [TICKET-003](TICKET-003.md)) |

## 1. Objetivo

Implementar en Go/Chi, con las capas Controller → Service → Repository, las consultas públicas del catálogo de atractivos y de categorías según el contrato canónico.

## 2. Alcance

**Incluye:** migración `000002_attractions` (parte de TICKET-003), seed real y verificado (D-EF-06), handlers, validación de parámetros, consulta SQL paginada y pruebas.
**No incluye:** la UI (TICKET-001), detalle de atractivo, coordenadas, búsqueda sin tildes (D-EF-16).

## 3. Tareas verificables

| ID | Fase | Tarea | Evidencia |
|---|---|---|---|
| T4-01 | Spec | Aprobación de SPEC-EF-01 y de D-EF-11/D-EF-12: **hecha** el 2026-12-14 | Registro en `prompts.md` §10 |
| T4-02 | RED | UNIT-A01 e INT-A01 a INT-A14 escritas y fallando: **hecha** (no compila / `relation "attractions" does not exist`) | Salida del fallo esperado |
| T4-03 | GREEN | Migración `000002` (up/down) y seed con fuentes en `attractions-sources.md` | `make db-reset` sin errores: **hecha** (rollback → 0 tablas; migrate + seed; seed idempotente) |
| T4-04 | GREEN | Repository, Service y Controller; rutas en `router.go` | Suites en verde: **hecha** (unitarias, 17 de integración, 3 E2E) |
| T4-05 | Verificación | Respuesta real contrastada con `openapi.yaml` | `curl` y diff de campos: **hecha** |

## 4. Criterios de aceptación

EF1-AC01 a EF1-AC10 de [SPEC-EF-01 §2](../../specs/final-01-atractivos.md#2-criterios-verificables).

## 5. Definición de terminado

Pruebas nuevas y existentes en verde, contrato respetado, seed validado por el responsable y sin datos ficticios en el catálogo.
