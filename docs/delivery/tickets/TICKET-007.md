# TICKET-007 — Panel administrativo

> **Origen:** PEND-05 de [`README.md` §7.2](README.md#72-historias--tickets-accionables). **Spec:** [SPEC-EF-02 §5](../../specs/final-02-administracion.md#5-panel-f7-funcional-el-diseño-final-llega-en-f2). **Estado:** **implementado en F7** (2026-12-17). E2E-ADM01 a ADM05 y la cookie inválida pasan; `admin.spec.ts` se repitió 5 veces sin fallos (25/25).

| Campo | Valor |
|---|---|
| Tipo | Frontend Development |
| Prioridad | Imprescindible del MVP final (§7.1 de [`README.md`](README.md#71-historias-imprescindibles-del-mvp-final)) |
| Estimación | Pendiente (C6): no se asignan valores |
| Fase | F7 |
| Historia | [HU-003](../../user-stories/HU003.md) |
| Funcionalidad | F05 |
| API | Consume `POST /auth/login`, `GET /booking-requests` y `PATCH …/status` desde el servidor Next.js |
| Dependencias | [TICKET-005](TICKET-005.md), [TICKET-006](TICKET-006.md) |

## 1. Objetivo

Ofrecer a la agencia una bandeja para consultar, filtrar y resolver solicitudes, con sesión en una cookie `HttpOnly`.

## 2. Alcance

**Incluye:** `/admin/login`, `/admin/solicitudes`, Server Actions de login, resolución y cierre de sesión, `src/proxy.ts`, componente `StatusBadge` y E2E del panel. Usa los tokens y componentes base de [SPEC-EF-03](../../specs/final-03-diseno-frontend.md).
**No incluye:** rediseño final (TICKET-008), gestión de usuarios.

## 3. Tareas verificables

| ID | Fase | Tarea | Evidencia |
|---|---|---|---|
| T7-01 | RED | E2E-ADM01 a E2E-ADM05 fallando | Salida del fallo esperado |
| T7-02 | GREEN | Páginas, acciones y proxy | E2E en verde |
| T7-03 | Verificación | Teclado, foco y estados con texto (no solo color) | Revisión documentada |

## 4. Criterios de aceptación

EF2-AC13 y EF2-AC14 de [SPEC-EF-02 §2](../../specs/final-02-administracion.md#2-criterios-verificables).

## 5. Definición de terminado

Recorrido completo de administración probado en el navegador, con comprobación del estado en PostgreSQL, y pruebas existentes en verde.
