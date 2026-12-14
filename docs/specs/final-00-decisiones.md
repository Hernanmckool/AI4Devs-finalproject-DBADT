# SPEC-EF-00 — Alcance y decisiones de la Entrega Final

> **Estado:** decisiones D-EF-01 a D-EF-10 **aprobadas** por el responsable del proyecto el 2026-12-14 (registro en [`prompts.md`](../../prompts.md) §10). D-EF-11 a D-EF-16, propuestas en F1, fueron **aprobadas** el 2026-12-14 al cerrar F1 (D-EF-14 con ajustes; ver §5).
> **Rama:** `final-project-hppy`, creada desde `9408e3a` (cierre de la Entrega 2).
> **Specs hijas:** [SPEC-EF-01 Atractivos](final-01-atractivos.md) · [SPEC-EF-02 Administración](final-02-administracion.md) · [SPEC-EF-03 Diseño frontend](final-03-diseno-frontend.md).

## 1. Objetivo

Cerrar el MVP con las tres historias imprescindibles ([tickets §7.1](../delivery/tickets/README.md#71-historias-imprescindibles-del-mvp-final)): el visitante **descubre** (HU-001), **solicita** (HU-002, ya implementada para alojamientos) y la agencia **resuelve** (HU-003). La aplicación debe ser reproducible en local, estar probada y tener evidencia de funcionamiento.

## 2. Alcance

| Incluido | Excluido (sin cambios respecto de la planificación) |
|---|---|
| HU-001: catálogo de atractivos con búsqueda, filtro por categoría y paginación | Frontend cinematográfico 3D |
| HU-002: solicitud de **alojamiento** (existente), sin regresiones | Formulario de tours en la UI (D-E2-10 se mantiene; la API ya acepta tours) |
| HU-003: login `ADMIN`, listado con filtros, detalle, confirmación y rechazo | Mapa (F06), planificador y cuentas de turista (F07), pagos, notificaciones (A18) |
| Rediseño visual de todas las pantallas (F2) | F02 y F03 completos (fichas, amenities, imágenes de alojamientos y tours) |
| Entorno reproducible y documentación académica | Reglas A12 (fechas pasadas, máximo de personas, duplicados) y rate limiting (C5) |
| | Despliegue público y CI (opcionales, solo si sobra tiempo; ver §4) |

## 3. Decisiones aprobadas

| ID | Pendiente que cierra | Decisión | Detalle |
|---|---|---|---|
| D-EF-01 | A5, ADR-P01 | **JWT HS256 firmado con expiración, contraseñas con bcrypt y cookie `HttpOnly` en Next.js.** La API emite y verifica el token (`Authorization: Bearer`). Next.js lo guarda en una cookie `HttpOnly; SameSite=Strict` y lo reenvía desde el servidor; el navegador nunca lo lee. Se mantienen autenticación (401) y autorización por rol (403) | [SPEC-EF-02 §3](final-02-administracion.md#3-autenticación), [ADR-P01](../architecture/decisions/ADR-P01-authentication.md) |
| D-EF-02 | A1, OBS-01 | Contrato administrativo: `POST /api/v1/auth/login` y `GET /api/v1/booking-requests` (solo `ADMIN`, filtros `status`, `service_type`, `from`, `to` y paginación). El detalle (contacto, observaciones) viaja en cada elemento; no hay `GET /booking-requests/{id}`. El `PATCH` existente no cambia | [SPEC-EF-02 §4](final-02-administracion.md#4-contrato-administrativo) |
| D-EF-03 | A16, OBS-04 | Búsqueda: `q` = coincidencia parcial en el **nombre**, sin distinguir mayúsculas (`ILIKE`, con `%` y `_` escapados). `category` = `slug`. `q` y `category` se combinan con Y. Orden `name, id`. Página fuera de rango o categoría inexistente → `200` con `data: []` | [SPEC-EF-01 §3](final-01-atractivos.md#3-semántica-de-la-consulta-a16) |
| D-EF-04 | Opciones del filtro | `GET /api/v1/categories`: operación pública de solo lectura que devuelve `name` y `slug` de todas las categorías, ordenadas por nombre. Evita duplicar la lista en el frontend | [SPEC-EF-01 §4](final-01-atractivos.md#4-contrato) |
| D-EF-05 | Alcance de TICKET-003 | Se implementan **8 de las 15 tablas**: las 3 existentes más `categories`, `attractions`, `attraction_categories`, `attraction_images` y `users`. Las 7 restantes (`amenities`, `accommodation_amenities`, `accommodation_images`, `tour_categories`, `tour_images`, `travel_plans`, `travel_plan_items`) quedan fuera del MVP, sin borrarse del modelo aprobado | [TICKET-003](../delivery/tickets/TICKET-003.md) |
| D-EF-06 | Contenido | **Atractivos reales de Barquisimeto, con contenido verificable.** Cada descripción cita al menos una fuente pública en [`docs/data/attractions-sources.md`](../data/attractions-sources.md) y el responsable la valida antes del commit de F3. No se inventan coordenadas (quedan `NULL`; el mapa está fuera). Los alojamientos siguen siendo ficticios y llevan el sufijo "Demo" | [SPEC-EF-01 §6](final-01-atractivos.md#6-datos-seed-y-fuentes) |
| D-EF-07 | Fotografía | **Fotografías auténticas** del lugar, con licencia compatible (CC0, CC BY o CC BY-SA, o fotos propias), guardadas en `frontend/public/images/`, con autor, licencia y enlace de origen documentados. **No se presentan imágenes ilustrativas como fotografías reales del lugar.** Si un atractivo no tiene foto válida, se muestra sin foto | [SPEC-EF-01 §6](final-01-atractivos.md#6-datos-seed-y-fuentes), D-EF-12 |
| D-EF-08 | Tipografía | Bricolage Grotesque (titulares) e Inter (texto), ambas OFL, alojadas en el repositorio con `next/font/local` para que el build no dependa de internet | [SPEC-EF-03](final-03-diseno-frontend.md) |
| D-EF-09 | Rutas | `/` pasa a ser la home editorial (F2) y el listado de alojamientos se mueve a `/alojamientos`. En el E2E solo cambia la URL de entrada. Hasta F2, `/` conserva el listado actual | [SPEC-EF-03 §5](final-03-diseno-frontend.md#5-rutas) |
| D-EF-10 | Pruebas de frontend | **Playwright** para los flujos E2E y la verificación de estados de la UI. **No se incorpora Vitest** por ahora. Sustituye las menciones a Vitest/RTL de TICKET-001 y `testing-strategy.md` para el MVP | [TICKET-001](../delivery/tickets/TICKET-001.md) |

## 4. Decisiones del responsable sobre entrega y orden

- **Despliegue y CI:** no son obligatorios para aprobar la entrega. Prioridad: aplicación reproducible en local, pruebas y evidencia. Un despliegue es opcional si sobra tiempo. ADR-D03 (Coolify) sigue aprobada como arquitectura objetivo, sin desplegar.
- **Orden de fases:** F0 → F1 → F3 → F4 → F5 → F6 → F7 → F2 → F8. F1 define los tokens visuales y los componentes base; el rediseño completo se hace en F2.
- **Metodología:** spec → pruebas → implementación → validación. Ninguna fase se declara terminada sin ejecutar sus validaciones.

## 5. Decisiones surgidas en F1 (aprobadas al cerrar F1)

Surgieron al bajar las decisiones aprobadas al contrato y al modelo. El responsable las aprobó el 2026-12-14; D-EF-14 con los ajustes que se indican debajo de la tabla.

| ID | Problema detectado | Decisión | Alternativa descartada |
|---|---|---|---|
| D-EF-11 | `AttractionImage.image_url` usa `format: uri` (URL absoluta), pero D-EF-07 guarda las fotos en `frontend/public/images/` y se sirven en el mismo origen con rutas como `/images/attractions/obelisco.jpg` | Cambiar a `format: uri-reference`, que admite rutas relativas | Guardar URL absolutas: dependería del dominio de despliegue |
| D-EF-12 | D-EF-07 exige atribución documentada, pero `attraction_images` no tiene dónde guardarla y CC BY pide atribuir junto a la obra | Añadir a `attraction_images` tres columnas opcionales, `author`, `license` y `source_url`, y exponerlas en `AttractionImage`. La UI muestra el crédito bajo cada foto | Página `/creditos` estática: separa el crédito de la foto y duplica datos en el frontend |
| D-EF-13 | Un JWT sin estado no se puede revocar antes de expirar (security §4, alternativa B) | El middleware, además de verificar firma y expiración, comprueba en cada petición que el usuario existe, está activo y sigue siendo `ADMIN` (una consulta por clave primaria). Desactivar la cuenta revoca el acceso de inmediato. Expiración de 8 h | Solo verificar el token: no hay revocación hasta que expira |
| D-EF-14 | RN-35 exige auditar operaciones administrativas, pero el mecanismo está pendiente (A4) y `booking_requests` no tiene `resolved_by` | **Logging estructurado** (`log/slog`, JSON) de los intentos de autenticación y de las resoluciones administrativas. Sin tablas ni columnas nuevas. Ver ajustes abajo | Añadir `resolved_at`/`resolved_by`: cambia el modelo aprobado |
| D-EF-15 | El secreto de firma no existe en la configuración | Nueva variable `AUTH_SECRET` (mínimo 32 bytes). Si falta, la API **no arranca** y lo explica. `.env.example` la deja vacía con el comando para generarla (`openssl rand -base64 48`); no se versiona ningún valor | Valor de desarrollo fijo en `.env.example`: más cómodo, pero es un secreto versionado |
| D-EF-16 | Las búsquedas sin tilde ("Bolivar") no encuentran nombres con tilde ("Bolívar") con `ILIKE` | Aceptar la limitación en el MVP y documentarla (D-EF-03 aprobó `ILIKE`) | Extensión `unaccent` de PostgreSQL: requiere `CREATE EXTENSION` y permisos de superusuario |

**Ajustes de D-EF-14 aprobados por el responsable:**

- Cada evento registra fecha y hora, tipo de evento, resultado y los identificadores necesarios (`request_id`, `user_id` cuando se conoce, `booking_id`, estado anterior y solicitado). El detalle está en [SPEC-EF-02 §3.1](final-02-administracion.md#31-trazabilidad-operativa-d-ef-14).
- **Nunca** se registran contraseñas, JWT, cabeceras `Authorization` ni datos personales innecesarios: ni el correo del intento fallido, ni datos de contacto de las solicitudes.
- Los logs ofrecen **trazabilidad operativa básica**, no una auditoría persistente e inmutable: se pierden al reiniciar el proceso si nadie los recoge y pueden alterarse.
- **RN-35 no se declara satisfecha por completo.** Queda cubierta de forma parcial; la persistencia y las garantías de integridad siguen pendientes (A4).

## 6. Contradicciones detectadas con documentos existentes y cómo se resuelven

| Documento | Contradicción | Resolución en F1 |
|---|---|---|
| TICKET-001, `testing-strategy.md`, `validation-report.md`, `tickets/README.md` | Prevén Vitest/RTL | D-EF-10: TICKET-001 y la estrategia de pruebas se actualizan con Playwright. Los registros históricos de la Entrega 1 se conservan |
| TICKET-003 | Su definición de terminado exige las 15 tablas | D-EF-05: el alcance del MVP pasa a 8 tablas; las 7 restantes siguen en el modelo aprobado como trabajo posterior |
| HU-003 | R03–R05 sin contrato (A1); sin ticket (OBS-02) | D-EF-02 y TICKET-005 a TICKET-008 |
| HU-001 | Requisitos previos A16 sin decidir | D-EF-03 |
| ADR-P01, `security.md` §4 | Mecanismo pendiente; la alternativa B advierte del riesgo de XSS si el token se guarda en el navegador | D-EF-01: el token vive solo en una cookie `HttpOnly` del servidor Next.js. ADR-P01 pasa a aceptada |
| `openapi.yaml` | `BearerAuth` provisional; `image_url` como URI absoluta | `BearerAuth` pasa a `bearerFormat: JWT`; `image_url` admite rutas relativas (D-EF-11) |
| RN-35 (`business-flows.md`) | Auditoría exigida sin mecanismo | D-EF-14: trazabilidad operativa básica en logs. RN-35 queda **parcialmente** cubierta; la persistencia (A4) sigue pendiente |
| README §1.4 | El paso 1 hace `git switch feature/entrega-2-hppy` | Se cambiará a la rama de la Entrega Final cuando se publique (F8) |
| ADR-D03 | Infraestructura Coolify aprobada | Sin cambios: sigue siendo el objetivo; el despliegue es opcional en esta entrega |

## 7. Tickets de la Entrega Final

| Ticket | Antes | Historia | Capa | Spec | Fase |
|---|---|---|---|---|---|
| [TICKET-001](../delivery/tickets/TICKET-001.md) | — | HU-001 | Frontend | SPEC-EF-01 | F4 |
| [TICKET-003](../delivery/tickets/TICKET-003.md) | — | Soporte | Base de datos | SPEC-EF-01, SPEC-EF-02 | F3, F5 |
| [TICKET-004](../delivery/tickets/TICKET-004.md) | PEND-02 | HU-001 | Backend | SPEC-EF-01 | F3 |
| [TICKET-005](../delivery/tickets/TICKET-005.md) | PEND-06 | HU-003 | Transversal | SPEC-EF-02 | F5 |
| [TICKET-006](../delivery/tickets/TICKET-006.md) | PEND-03, PEND-04 | HU-003 | Backend | SPEC-EF-02 | F6 |
| [TICKET-007](../delivery/tickets/TICKET-007.md) | PEND-05 | HU-003 | Frontend | SPEC-EF-02 | F7 |
| [TICKET-008](../delivery/tickets/TICKET-008.md) | — | HU-001/002/003 | Frontend | SPEC-EF-03 | F2 |

PEND-01 (formulario de solicitud) quedó implementado en la Entrega 2 bajo SPEC-E2-01; su rediseño entra en TICKET-008.
