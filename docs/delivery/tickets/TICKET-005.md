# TICKET-005 — Autenticación administrativa

> **Origen:** PEND-06 de [`README.md` §7.2](README.md#72-historias--tickets-accionables); D-EF-01 y [ADR-P01](../../architecture/decisions/ADR-P01-authentication.md). **Spec:** [SPEC-EF-02 §3](../../specs/final-02-administracion.md#3-autenticación). **Estado:** **implementado en F5** (2026-12-17). Pruebas: UNIT-L01, UNIT-M01–M04, configuración (D-EF-15), alta de ADMIN, INT-U01, INT-L01, INT-L02, INT-M01, INT-M02 e INT-LOG01 (parte de autenticación). `govulncheck` se ejecuta en F8.

| Campo | Valor |
|---|---|
| Tipo | Transversal (backend y configuración) |
| Prioridad | Imprescindible del MVP final (§7.1 de [`README.md`](README.md#71-historias-imprescindibles-del-mvp-final)) |
| Estimación | Pendiente (C6): no se asignan valores |
| Fase | F5 |
| Historia | [HU-003](../../user-stories/HU003.md) (R01, R02) |
| Funcionalidad | F05 |
| API | `POST /api/v1/auth/login`; middleware para `GET /booking-requests` y `PATCH …/status` |
| Entidades | `users` (migración `000003`, vía [TICKET-003](TICKET-003.md)) |

## 1. Objetivo

Permitir que un `ADMIN` inicie sesión y proteger las operaciones administrativas con JWT, bcrypt y control por rol.

## 2. Alcance

**Incluye:** migración `000003_users`; comando `create-admin` y objetivo `make admin-create`; `AUTH_SECRET` en la configuración; login; middleware `RequireAdmin`; dependencias `golang-jwt/jwt/v5` y `golang.org/x/crypto`.
**No incluye:** registro de turistas, recuperación de contraseña, rate limiting (C5).

## 3. Tareas verificables

| ID | Fase | Tarea | Evidencia |
|---|---|---|---|
| T5-01 | Spec | Aprobación de D-EF-13, D-EF-14 y D-EF-15: **hecha** el 2026-12-14 | Registro en `prompts.md` §10 |
| T5-02 | RED | UNIT-L01, UNIT-M01–M04, INT-L01, INT-L02, INT-M01, INT-M02, INT-U01 e INT-LOG01 fallando | Salida del fallo esperado |
| T5-03 | GREEN | Migración, comando, login y middleware | Suites en verde |
| T5-04 | Verificación | `govulncheck` sobre las dependencias nuevas; revisión de que no se registran contraseñas ni tokens | Salida y revisión |

## 4. Criterios de aceptación

EF2-AC01 a EF2-AC05 de [SPEC-EF-02 §2](../../specs/final-02-administracion.md#2-criterios-verificables).

## 5. Definición de terminado

Login y middleware probados (401/403 reales), ningún secreto versionado, README con el procedimiento de alta del `ADMIN`.
