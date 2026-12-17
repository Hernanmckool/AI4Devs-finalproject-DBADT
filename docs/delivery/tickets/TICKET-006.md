# TICKET-006 — Backend de gestión de solicitudes

> **Origen:** PEND-03 y PEND-04 de [`README.md` §7.2](README.md#72-historias--tickets-accionables); D-EF-02. **Spec:** [SPEC-EF-02 §4](../../specs/final-02-administracion.md#4-contrato-administrativo). **Estado:** **implementado en F6** (2026-12-17). Pruebas: UNIT-B01, UNIT-S01, protección de rutas (401/403), INT-B01–B04, INT-S01–S05 (S04 con 10 peticiones simultáneas en 5 rondas) e INT-LOG01 (resolución). Una mutación que quita `AND status = 'PENDING'` del `UPDATE` hace fallar S03, S04 y el log, lo que confirma que las pruebas detectan la carrera.

| Campo | Valor |
|---|---|
| Tipo | Backend Development |
| Prioridad | Imprescindible del MVP final (§7.1 de [`README.md`](README.md#71-historias-imprescindibles-del-mvp-final)) |
| Estimación | Pendiente (C6): no se asignan valores |
| Fase | F6 |
| Historia | [HU-003](../../user-stories/HU003.md) (R03–R10) |
| Funcionalidad | F05 |
| API | `GET /api/v1/booking-requests`, `PATCH /api/v1/booking-requests/{id}/status` |
| Entidades | `booking_requests` |

## 1. Objetivo

Listar y filtrar solicitudes para la administración y resolverlas con una transición atómica `PENDING → CONFIRMED/REJECTED`.

## 2. Alcance

**Incluye:** listado con filtros y paginación; `PATCH` con `UPDATE … WHERE status = 'PENDING' RETURNING`, `404` y `409`; registro en log estructurado de las resoluciones (D-EF-14).
**No incluye:** motivo de rechazo ni notificación al visitante (A18), auditoría persistente (A4).

## 3. Tareas verificables

| ID | Fase | Tarea | Evidencia |
|---|---|---|---|
| T6-01 | RED | UNIT-B01, UNIT-S01, INT-B01–B04 e INT-S01–S05 fallando | Salida del fallo esperado |
| T6-02 | GREEN | Repository, Service y Controller ampliados; rutas protegidas por `RequireAdmin` | Suites en verde |
| T6-03 | Verificación | Prueba de concurrencia INT-S04 repetida 3 veces sin fallos | Salida de `go test -count=3` |

## 4. Criterios de aceptación

EF2-AC06 a EF2-AC12 y EF2-AC15 de [SPEC-EF-02 §2](../../specs/final-02-administracion.md#2-criterios-verificables).

## 5. Definición de terminado

Transiciones y conflictos probados contra PostgreSQL real, sin estados contradictorios bajo concurrencia, y pruebas existentes en verde.
