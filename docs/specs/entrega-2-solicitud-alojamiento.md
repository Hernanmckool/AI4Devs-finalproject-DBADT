# SPEC-E2-01 — Solicitud de reserva de un alojamiento precargado

> **Entrega:** 2 (primer corte de código). **Rama:** `feature/entrega-2-hppy`.
> **Historia:** [HU-002](../user-stories/HU002.md) (subconjunto: solo alojamiento). **Ticket:** [TICKET-002](../delivery/tickets/TICKET-002.md) y la parte de [TICKET-003](../delivery/tickets/TICKET-003.md) que este flujo necesita.
> **Contrato:** [`openapi.yaml`](../api/openapi.yaml). `POST /api/v1/booking-requests` se implementa sin cambios. `GET /api/v1/accommodations` (D-E2-01) se incorporó al contrato canónico tras su **aprobación humana** el 2026-11-19.
> **Estado:** spec redactada con asistencia de IA. D-E2-01 está **aprobada**; el resto de decisiones sigue pendiente de revisión humana (HAP-01). No es una spec OpenSpec.

## 1. Flujo cubierto

```text
Visitante → Next.js (lista de alojamientos activos) → elige uno → formulario
         → POST /api/v1/booking-requests (proxy Next.js → API Go/Chi)
         → Controller valida JSON → Service valida reglas → Repository INSERT
         → PostgreSQL guarda la fila con status = PENDING
         → 201 { id, status: PENDING, message, created_at }
         → la pantalla muestra "solicitud recibida" + número de referencia
```

**Fuera de este corte:** administración (HU-003 / `PATCH`), pagos, scraping, mapa (F06), planificador (F07), catálogo de atractivos (HU-001), formulario de tours en la interfaz, autenticación, rate limiting y notificaciones.

## 2. Criterios verificables

| ID | Criterio | Origen | Verificación |
|---|---|---|---|
| E2-AC01 | `GET /api/v1/accommodations` devuelve solo alojamientos con `is_active = true` del seed, sin autenticación | HU-002-R01, R02 | Integración Go + recorrido UI |
| E2-AC02 | La interfaz lista los alojamientos activos y permite elegir uno para abrir el formulario | HU-002-R02 | Recorrido UI (Playwright) |
| E2-AC03 | El formulario pide nombre, correo, entrada, salida y personas; teléfono y observaciones son opcionales | HU-002-R03, R04 | Recorrido UI |
| E2-AC04 | Una solicitud válida de alojamiento responde `201` con `id` (UUID), `status: PENDING`, `message` y `created_at` | HU-002-R08, R09; TICKET-002 §5.2, §5.11 | Unitaria HTTP + integración |
| E2-AC05 | La fila queda persistida en `booking_requests` con `status = 'PENDING'`, `tour_id IS NULL` y los datos enviados | HU-002-R08; TICKET-002 §5.12 | **Integración con PostgreSQL** |
| E2-AC06 | Salida ≤ entrada, nombre vacío, correo inválido, `people_count` ≤ 0, ambos servicios o ninguno → `400 VALIDATION_ERROR` con `details` por campo; no se persiste nada | HU-002-R05, R07; S03, S05 | Unitaria HTTP + integración (conteo de filas) |
| E2-AC07 | Alojamiento inexistente o inactivo → `404 SERVICE_NOT_AVAILABLE`; no se persiste nada | HU-002-S04 | Integración |
| E2-AC08 | La pantalla de confirmación muestra el número de referencia y aclara que **no** confirma disponibilidad ni genera pago | HU-002-R09, R10 | Recorrido UI |
| E2-AC09 | Un error de validación de la API se muestra en el formulario con un mensaje comprensible | HU-002-R07 | Recorrido UI (caso fechas inválidas) |
| E2-AC10 | Errores internos responden `500 INTERNAL_ERROR` sin detalles de SQL ni datos personales en el cuerpo | TICKET-002 §5.14 | Revisión de código |

## 3. Decisiones mínimas para cerrar el flujo

Decisiones **provisionales** tomadas en esta entrega para poder ejecutar el recorrido. Requieren revisión humana; ninguna modifica las operaciones ya contratadas.

| ID | Pendiente que resuelve | Decisión | Motivo |
|---|---|---|---|
| D-E2-01 | A10 (cómo llega el visitante a un alojamiento sin contrato F02) | Operación de **solo lectura** `GET /api/v1/accommodations`: lista sin paginación de alojamientos activos con `id`, `name`, `accommodation_type`, `address`, `description`. Sin filtros, imágenes ni amenities. No expone `contact`, coordenadas ni `is_active`. **Aprobada e incorporada a `openapi.yaml`** (schema `AccommodationSummary`) tras contrastarla con el handler, la respuesta real y el consumo de Next.js | Sin ella el visitante no puede elegir un alojamiento real de la base. Es el contrato mínimo; el catálogo F02 completo sigue pendiente |
| D-E2-02 | A11 (formato de referencia) | La referencia mostrada es el `id` UUID devuelto por la API | Ya está en el contrato; no requiere columnas nuevas |
| D-E2-03 | A14 (exposición de la API) | El navegador llama a `/api/v1/*` en el mismo origen y Next.js lo reenvía (`rewrites`) a `API_URL`. Sin CORS | Evita exponer otro origen y configurar CORS en este corte. Revisable al desplegar |
| D-E2-04 | Herramienta de migraciones | Scripts SQL versionados `NNNNNN_nombre.up.sql` / `.down.sql` en `database/migrations/`, aplicados con `psql` (Makefile) y por la prueba de integración. Sin herramienta externa ni tabla de control | Cumple "scripts SQL versionados" sin añadir dependencias ni tablas fuera de las 15 |
| D-E2-05 | Alcance físico de TICKET-003 | Solo se crean `accommodations`, `tours` y `booking_requests` (3 de 15). `tours` se crea porque `booking_requests.tour_id` es FK y DC-10 la necesita | Implementar solo el recorrido pedido; las 12 tablas restantes siguen en TICKET-003 |
| D-E2-06 | A6 (tipos físicos) | `VARCHAR(200)` nombres, `VARCHAR(254)` correo, `VARCHAR(30)` teléfono, `VARCHAR(300)` dirección/contacto, `NUMERIC(9,6)` coordenadas, `TIMESTAMPTZ DEFAULT now()` en `created_at`, `is_active DEFAULT true`, `gen_random_uuid()` para PK | Valores razonables y reversibles; las longitudes también se validan en el backend |
| D-E2-07 | Ventana entre verificar "activo" e insertar (data-model §7.1) | El INSERT se hace con `INSERT … SELECT … WHERE id = $1 AND is_active` en una sola sentencia; 0 filas → `404` | Cierra la ventana sin bloqueos explícitos |
| D-E2-08 | A12 (fechas pasadas, máximo de personas) | **Sigue pendiente**: no se valida en este corte (ver §6) | No hay decisión de producto; no se inventa una regla |
| D-E2-09 | Campos JSON desconocidos | Se ignoran (el contrato no declara `additionalProperties: false` en el alta) | Coherencia con el contrato vigente |
| D-E2-10 | Formulario de tours en la UI | No se implementa; el backend sí acepta `tour_id` según el contrato | El corte pide solo alojamientos; el `POST` no se recorta respecto del contrato |

## 4. Datos de prueba (seed)

`database/seeds/001_accommodations.sql` — datos **sintéticos**, UUID fijos, idempotente:

| UUID | Nombre | Tipo | Activo |
|---|---|---|---|
| `8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13` | Hotel Crepúsculo Demo | HOTEL | Sí |
| `3c1d5b7e-2a4f-4e8b-9c6d-1f2e3a4b5c6d` | Posada Cardenalito Demo | POSADA | Sí |
| `5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b` | Apartamento Cerro Demo (inactivo) | APARTAMENTO | No |
| `a2b4569c-15d3-49c7-b6fa-980c35e0ab12` | Tour Centro Histórico Demo | (tour) | Sí |

## 5. Pruebas previstas en este corte

| Prueba | Ubicación | Cubre |
|---|---|---|
| Unitarias HTTP del controller con service real y repositorio doble | `backend/internal/controllers/booking_controller_test.go` | AC04, AC06, AC07 |
| Integración con PostgreSQL (base aislada `descubre_test`, migraciones aplicadas por la prueba) | `backend/tests/integration/booking_requests_test.go` | AC01, AC05, AC06, AC07 |
| Recorrido E2E real (Next.js + API + PostgreSQL) | `tests/e2e/booking-request.spec.ts` | AC02, AC03, AC08, AC09 y comprobación en BD |

## 6. Decisiones pendientes (fuera de este corte)

Estas reglas **no están implementadas**: la API acepta hoy cualquier fecha válida y cualquier `people_count ≥ 1`. Requieren una decisión de producto antes de codificarse.

| Código | Decisión pendiente | Comportamiento actual | Impacto al decidir |
|---|---|---|---|
| A12-a | **Fechas pasadas:** ¿se rechaza un `start_date` anterior a hoy? ¿Con qué zona horaria se define "hoy" (A6)? ¿Hace falta una antelación mínima? | Se acepta | Regla en el Service, `400` con `details.start_date`, prueba unitaria y E2E; posible `min` en el formulario solo como ayuda |
| A12-b | **Capacidad máxima:** ¿hay un tope global de personas o uno por alojamiento? | Sin tope (solo `> 0`, DC-11) | Un tope por alojamiento exige una columna nueva en `accommodations` y una migración; uno global puede ir solo en el Service |
| A12-c | Detección de solicitudes duplicadas | No se detectan | Criterio de duplicado y respuesta HTTP sin definir |
