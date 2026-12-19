# Tickets de trabajo

> **Prompt de origen:** §6, Prompt 1 — Generación de tickets técnicos bajo metodología SDD y TDD, en [`prompts.md`](../../../prompts.md).
> **Fuente de decisiones aprobadas:** [`README.md`](../../../README.md) §6.
> **Estado (Entrega Final):** ocho tickets. TICKET-002 implementado; TICKET-003 parcial a propósito, 8 de 15 tablas (migraciones `000001`, `000002` y `000003`); el directorio de SPEC-EF-04 añade `accommodation_candidates` y columnas en `accommodations` (`000004` y `000005`); TICKET-004 implementado en F3; TICKET-001 implementado en F4; TICKET-005 implementado en F5; TICKET-006 en F6; TICKET-007 en F7; TICKET-008 en F2. Los tickets de la Entrega Final ([SPEC-EF-00 §7](../../specs/final-00-decisiones.md#7-tickets-de-la-entrega-final)) están implementados. *Estado en la Entrega 1:* exactamente tres tickets **aprobados y no implementados**. Prioridad, estimación y sprint: **pendientes** (decisión C6). Ni el harness ni OpenSpec están configurados.

**Alcance de estos tickets.** Son **tickets representativos de la primera entrega académica**: uno de frontend, uno de backend y uno de base de datos. **No constituyen el backlog completo del MVP** ni cubren todas las funcionalidades F01–F07. El trabajo que necesitará tickets posteriores se identifica en el §6, sin generarlos.

## 1. Índice

| Ticket | Tipo | Historia | Funcionalidad | API | Archivo |
|---|---|---|---|---|---|
| TICKET-001 — Implementación del catálogo turístico | Frontend | HU-001 | F01 | `GET /api/v1/attractions` (consumo) | [`TICKET-001.md`](TICKET-001.md) |
| TICKET-002 — Implementación de solicitudes de reserva | Backend | HU-002 | F04 | `POST /api/v1/booking-requests` | [`TICKET-002.md`](TICKET-002.md) |
| TICKET-003 — Implementación del modelo de datos PostgreSQL | Base de datos | Todas | F01–F07 | — | [`TICKET-003.md`](TICKET-003.md) |
| TICKET-004 — Backend del catálogo de atractivos | Backend | HU-001 | F01 | `GET /attractions`, `GET /categories` | [`TICKET-004.md`](TICKET-004.md) |
| TICKET-005 — Autenticación administrativa | Transversal | HU-003 | F05 | `POST /auth/login` | [`TICKET-005.md`](TICKET-005.md) |
| TICKET-006 — Backend de gestión de solicitudes | Backend | HU-003 | F05 | `GET /booking-requests`, `PATCH /booking-requests/{id}/status` | [`TICKET-006.md`](TICKET-006.md) |
| TICKET-007 — Panel administrativo | Frontend | HU-003 | F05 | Consumo de las tres anteriores | [`TICKET-007.md`](TICKET-007.md) |
| TICKET-008 — Sistema de diseño y rediseño del frontend | Frontend | HU-001–003 | Presentación | — | [`TICKET-008.md`](TICKET-008.md) |

TICKET-004 a TICKET-008 se crearon en la Entrega Final a partir de PEND-02 a PEND-06 (§7.2).

*Entrega 1:* HU-003 no tenía un ticket específico entre los tres aprobados (OBS-02, resuelta en la Entrega Final con TICKET-005 a TICKET-007 en [`validation-report.md`](../../user-stories/validation-report.md#5-observaciones-pendientes-de-aprobación)).

## 2. Trazabilidad historia → spec → ticket → pruebas

Los identificadores de spec son **documentales y provisionales**, no specs OpenSpec creadas (C7).

| Historia | Requisitos y escenarios | Ticket | Pruebas previstas |
|---|---|---|---|
| HU-001 | HU-001-R01–R07; HU-001-S01–S05 | TICKET-001 | Vitest/RTL (estados y tarjetas), Playwright (exploración y filtro) |
| HU-001 | HU-001-R02, R04 (datos) | TICKET-003 | Integración: activos y relaciones N:M |
| HU-002 | HU-002-R01–R10; HU-002-S01–S06 | TICKET-002 | `httptest`, unitarias del Service, integración con PostgreSQL |
| HU-002 | HU-002-R05, R08 (restricciones) | TICKET-003 | Integración: `CHECK` de exclusividad, fechas y `PENDING` por defecto |
| HU-003 | HU-003-R07–R09 (restricciones de estado) | TICKET-003 | Integración: valores de `status` permitidos |

## 3. Secuencia de implementación y validación (propuesta)

**Estado: propuesta, no aprobada.** La planificación por sprints está pendiente.

```mermaid
flowchart LR
    T3[TICKET-003 Esquema y migraciones] --> T2[TICKET-002 POST de solicitudes]
    T3 --> T1I[TICKET-001 Integración con API real]
    OAS[Contrato OpenAPI aprobado] --> T1M[TICKET-001 Desarrollo con mocks del contrato]
    OAS --> T2
    T1M --> T1I
```

| Orden | Trabajo | Motivo |
|---|---|---|
| 1 | TICKET-003 | TICKET-002 depende de las tablas y restricciones; TICKET-001 necesita datos para la integración final |
| 2 | TICKET-002 | Depende de TICKET-003 y del contrato |
| En paralelo | TICKET-001 con mocks del contrato | TICKET-001 se prueba con respuestas simuladas del contrato ([T1-03](TICKET-001.md#4-tareas-verificables)) |
| 3 | TICKET-001, integración final | Requiere un backend disponible. El README no incluye ningún ticket para `GET /api/v1/attractions` en el backend (ver §5) |

## 4. Ciclo común por ticket

| Fase | Responsable | Evidencia exigida | Guardrails ([catálogo](../../ai/sdd-harness.md#7-catálogo-de-guardrails)) |
|---|---|---|---|
| 1. Spec aprobada | Agente de especificaciones + humano (HAP-01) | Requisitos y escenarios citados | GR-01 |
| 2. Pruebas (RED) | Agente de testing | Salida real del fallo esperado | GR-02 |
| 3. Implementación (GREEN) | Agente implementador | Suite en verde, sin cambios en las pruebas | GR-03, GR-06 |
| 4. Refactor | Agente implementador | Suite en verde | GR-03, GR-08 |
| 5. Verificación | CI (cuando exista) | Resultados reales | GR-04, GR-05, GR-07, GR-09, GR-10 |
| 6. Revisión | Revisor adversarial + humano | Hallazgos y decisión | GR-11, GR-12 |

**Definición de terminado común:**
- Criterios de aceptación cubiertos por pruebas trazables.
- Evidencia RED → GREEN → REFACTOR.
- Guardrails aplicables superados o declarados como no aplicados, con su motivo.
- Sin cambios fuera del alcance.
- Aprobación humana.

## 5. Brechas registradas

| Brecha | Consecuencia | Referencia |
|---|---|---|
| No hay ticket de backend para `GET /api/v1/attractions` | TICKET-001 no puede integrarse con una API real hasta que exista ese trabajo | Nueva observación; no se crea ningún ticket |
| No hay ticket para HU-003 | El `PATCH` administrativo queda sin planificar | OBS-02 |
| Prioridad, estimación y sprint | No se asignan valores | C6 |

## 6. Trabajo que requerirá tickets posteriores

Inventario para la planificación futura. **No se generan tickets.** Antes de crearlos deben aprobarse los contratos o las decisiones indicados.

| Funcionalidad u operación | Capa | Prerrequisito |
|---|---|---|
| `GET /api/v1/attractions` (HU-001) | Backend | Contrato existente; A16 |
| `PATCH /api/v1/booking-requests/{id}/status` (HU-003) | Backend | Contrato existente; A5 |
| Consulta y filtrado administrativo de solicitudes (HU-003) | Backend y frontend | Contrato pendiente (A1); A5 |
| Formulario de solicitud y confirmación de recepción (HU-002) | Frontend | Contrato existente; A11, A12, A18 |
| Área administrativa: bandeja, detalle y resolución (HU-003) | Frontend | A1, A5 |
| Autenticación de `TOURIST` y `ADMIN` | Frontend, backend y datos | ADR-P01 (A5) |
| F02 — Catálogo de alojamientos | Frontend y backend | Historia y contrato no definidos (A10); A2 |
| F03 — Tours y experiencias | Frontend y backend | Historia y contrato no definidos (A10); A2 |
| F06 — Mapa turístico | Frontend y backend | Historia y contrato no definidos (A10) |
| F07 — Planificador de recorridos | Frontend y backend | Historia y contrato no definidos (A10); A5, A13, A19 |
| Infraestructura: imágenes Docker, Coolify, backups externos | Operación | ADR-D03; A8, A14, A15 |
| Harness, OpenSpec y CI | Proceso | Adopción pendiente ([`sdd-harness.md`](../../ai/sdd-harness.md#10-decisiones-pendientes)) |

La carga y el mantenimiento del contenido del catálogo (PQ-06 en [`prd.md`](../../product/prd.md#104-preguntas-abiertas)) no tienen ninguna funcionalidad aprobada. No se incluye en el inventario hasta que el producto lo decida.

## 7. MVP final: historias imprescindibles y estado tras la Entrega 2

> **Actualización 2026-11-19 (cierre de la Entrega 2).** En el repositorio no hay ninguna devolución escrita de la academia sobre la Entrega 1. Esta sección parte de las observaciones internas ya registradas: OBS-01 a OBS-08 de [`validation-report.md`](../../user-stories/validation-report.md#5-observaciones-pendientes-de-aprobación), las brechas del §5 y el inventario del §6. Se reutilizan los IDs existentes; no se crean historias nuevas.

### 7.1. Historias imprescindibles del MVP final

Se proponen como imprescindibles las **3 historias ya aprobadas**. Juntas cubren el ciclo mínimo del producto: el visitante descubre, el visitante solicita y la agencia resuelve. Las demás capacidades (F02 catálogo completo de alojamientos, F03 tours, F06 mapa y F07 planificador) siguen definidas, pero su prioridad para el MVP final depende de una decisión humana (C6). No se declaran fuera del producto.

| Historia | Por qué es imprescindible | Estado tras la Entrega 2 |
|---|---|---|
| [HU-001](../../user-stories/HU001.md) — Exploración de atractivos | Es la propuesta de valor principal (descubrir Barquisimeto) | **No implementada** |
| [HU-002](../../user-stories/HU002.md) — Solicitud de reserva | Convierte el interés del visitante en una solicitud gestionable | **Implementada para alojamientos** ([SPEC-E2-01](../../specs/entrega-2-solicitud-alojamiento.md)); el formulario de tours en la UI está pendiente |
| [HU-003](../../user-stories/HU003.md) — Gestión de solicitudes | Sin ella las solicitudes `PENDING` nunca se resuelven | **No implementada**; no tiene ticket (OBS-02) |

### 7.2. Historias → tickets accionables

Los tickets marcados como **pendiente** no existen todavía: se registran aquí para planificarlos y no se les asigna número hasta que se aprueben (los PEND-xx son etiquetas provisionales de esta tabla).

| Historia | Ticket | Capa | Estado | Lo que queda para la entrega final |
|---|---|---|---|---|
| HU-002 | [TICKET-002](TICKET-002.md) — `POST /booking-requests` | Backend | **Implementado** (alojamiento y tour), con pruebas unitarias y de integración | Rate limiting (C5); reglas A12 (fechas pasadas, capacidad máxima, duplicados); revisión adversarial; `govulncheck` |
| HU-002 | [TICKET-003](TICKET-003.md) — Modelo de datos | Base de datos | **Parcial**: 3 de 15 tablas (`accommodations`, `tours`, `booking_requests`), D-E2-05 | Las 12 tablas restantes, IX-01 a IX-14 y A6/A19/A20 |
| HU-002 | PEND-01 — Formulario de solicitud y confirmación (inventario §6) | Frontend | **Implementado para alojamientos** en la Entrega 2 (SPEC-E2-01), sin ticket propio | Formalizar el ticket; añadir el formulario de tours; pruebas Vitest/RTL |
| HU-002 | `GET /accommodations` (D-E2-01, aprobada) | Backend | **Implementado** e incorporado a `openapi.yaml` | Sustituir o ampliar con el catálogo F02 cuando se defina (A10) |
| HU-001 | [TICKET-001](TICKET-001.md) — Catálogo de atractivos | Frontend | No implementado | Todo el ticket; antes hay que decidir A16 |
| HU-001 | PEND-02 — `GET /api/v1/attractions` | Backend | **Pendiente, sin ticket** (brecha del §5) | Crear el ticket; implementar el endpoint ya contratado |
| HU-001 | [TICKET-003](TICKET-003.md) — tablas de atractivos y categorías | Base de datos | No implementado | Incluido en lo pendiente de TICKET-003 |
| HU-003 | PEND-03 — `PATCH /booking-requests/{id}/status` | Backend | **Pendiente, sin ticket** (OBS-02) | Crear el ticket; transición atómica `PENDING → CONFIRMED/REJECTED` y `409` |
| HU-003 | PEND-04 — Consulta y filtrado administrativo | Backend + contrato | **Pendiente, sin contrato** (OBS-01, A1) | Definir el contrato antes de crear el ticket |
| HU-003 | PEND-05 — Área administrativa (bandeja, detalle, resolución) | Frontend | **Pendiente, sin ticket** | Depende de PEND-03, PEND-04 y PEND-06 |
| HU-003 | PEND-06 — Autenticación `ADMIN` | Transversal | **Pendiente**: el mecanismo no está decidido (ADR-P01, A5) | Decisión humana del mecanismo; luego el ticket |

### 7.3. Qué funciona en la Entrega 2 y qué queda para la final

- **Funciona (verificado en local; ver README §2.6):** listar los alojamientos activos, elegir uno, enviar la solicitud desde Next.js, validarla en la API Go/Chi y guardarla en PostgreSQL como `PENDING`. La pantalla de confirmación muestra la referencia de la fila guardada.
- **Queda para la entrega final:** HU-001 completa, HU-003 completa con autenticación, el formulario de tours, las 12 tablas restantes, las reglas A12, el rate limiting, CI, la cobertura y el despliegue en Coolify. Antes hacen falta decisiones humanas: priorización (C6), A1, A5, A12 y A16.

### 7.4. Entrega Final: de pendientes a tickets

> **Actualización 2026-12-14 (F1 de la Entrega Final).** Con las decisiones D-EF-01 a D-EF-10 aprobadas ([SPEC-EF-00](../../specs/final-00-decisiones.md)), los PEND-xx pasan a tickets numerados. El orden de fases aprobado es F0 → F1 → F3 → F4 → F5 → F6 → F7 → F2 → F8.

| Pendiente (§7.2) | Ticket | Spec | Fase |
|---|---|---|---|
| PEND-01 — Formulario de solicitud | Implementado en la Entrega 2 (SPEC-E2-01); su presentación entra en TICKET-008. El formulario de tours sigue fuera (D-E2-10) | SPEC-EF-03 | F2 |
| PEND-02 — `GET /attractions` | [TICKET-004](TICKET-004.md) | SPEC-EF-01 | F3 |
| PEND-03 — `PATCH …/status` | [TICKET-006](TICKET-006.md) | SPEC-EF-02 | F6 |
| PEND-04 — Consulta y filtrado administrativo | [TICKET-006](TICKET-006.md); contrato resuelto (A1, D-EF-02) | SPEC-EF-02 | F6 |
| PEND-05 — Área administrativa | [TICKET-007](TICKET-007.md) | SPEC-EF-02 | F7 |
| PEND-06 — Autenticación `ADMIN` | [TICKET-005](TICKET-005.md); mecanismo resuelto (A5, ADR-P01) | SPEC-EF-02 | F5 |
| TICKET-001 — Catálogo (frontend) | Pruebas con Playwright en lugar de Vitest/RTL (D-EF-10) | SPEC-EF-01 | F4 |
| TICKET-003 — Modelo de datos | Alcance del MVP: 8 de 15 tablas (D-EF-05) | SPEC-EF-01, SPEC-EF-02 | F3, F5 |
