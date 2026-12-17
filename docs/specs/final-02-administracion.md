# SPEC-EF-02 — Autenticación y gestión administrativa de solicitudes (HU-003)

> **Estado:** spec de F1, aprobada. **§3 (autenticación) implementada en F5** (2026-12-17): migración `000003_users`, `cmd/create-admin`, login, `RequireAdmin` y log JSON. **§4 implementada en F6** (bandeja y resolución atómica). **§5 implementada en F7** (panel, ver la nota de §5). Decisiones en [SPEC-EF-00](final-00-decisiones.md).
> **Historia:** [HU-003](../user-stories/HU003.md) · **Tickets:** [TICKET-005](../delivery/tickets/TICKET-005.md) (autenticación), [TICKET-006](../delivery/tickets/TICKET-006.md) (backend de solicitudes), [TICKET-007](../delivery/tickets/TICKET-007.md) (panel), [TICKET-003](../delivery/tickets/TICKET-003.md) (tabla `users`) · **Fases:** F5, F6, F7. **ADR:** [ADR-P01](../architecture/decisions/ADR-P01-authentication.md).

## 1. Flujo cubierto

1. Un administrador abre `/admin/solicitudes`. Sin sesión, se le redirige a `/admin/login`.
2. Inicia sesión con correo y contraseña. La API devuelve un JWT; Next.js lo guarda en una cookie `HttpOnly` y redirige a la bandeja.
3. Ve las solicitudes (por defecto, las `PENDING`, de la más reciente a la más antigua) y las filtra por estado, tipo de servicio y fechas.
4. Abre el detalle de una solicitud: contacto, observaciones, servicio, fechas y personas.
5. Confirma o rechaza una solicitud `PENDING`. Si otro administrador la resolvió antes, ve un mensaje de conflicto y el estado real.
6. Cierra sesión.

## 2. Criterios verificables

| ID | Criterio | HU-003 | Prueba |
|---|---|---|---|
| EF2-AC01 | `POST /auth/login` con credenciales válidas de un `ADMIN` activo → `200` con `access_token`, `token_type: "Bearer"` y `expires_at` | R01 | INT-L01 |
| EF2-AC02 | Credenciales inválidas, usuario inexistente o inactivo → `401 INVALID_CREDENTIALS` con el **mismo** mensaje; nunca revela si el correo existe | R01, R10 | INT-L02 |
| EF2-AC03 | Cuerpo sin `email` o `password` → `400 VALIDATION_ERROR` | Validaciones | UNIT-L01 |
| EF2-AC04 | Endpoints administrativos sin token, con firma inválida, expirado o de un usuario desactivado → `401 AUTHENTICATION_REQUIRED` | R01 | UNIT-M01–M03, INT-M01 |
| EF2-AC05 | Token válido de un usuario con rol distinto de `ADMIN` → `403 FORBIDDEN` | R02 | UNIT-M04, INT-M02 |
| EF2-AC06 | `GET /booking-requests` lista solicitudes con id, servicio (tipo, id y nombre), fechas, personas, estado, contacto, observaciones y fecha de creación | R03, R05, R06 | INT-B01 |
| EF2-AC07 | Filtros `status`, `service_type`, `from` y `to` (sobre `start_date`, inclusivos) y paginación; orden `created_at DESC, id DESC` | R04 | INT-B02–B04 |
| EF2-AC08 | Parámetros de listado inválidos (estado desconocido, fecha mal formada, `from` > `to`, `page`/`limit` fuera de rango) → `400` | Validaciones | UNIT-B01 |
| EF2-AC09 | `PATCH /booking-requests/{id}/status` sobre una `PENDING` → `200` con el nuevo estado | R07 | INT-S01, INT-S02 |
| EF2-AC10 | Sobre una solicitud `CONFIRMED` o `REJECTED` → `409 INVALID_STATUS_TRANSITION` con `current_status` y `requested_status`; la fila no cambia | R08, R10 | INT-S03 |
| EF2-AC11 | Resoluciones simultáneas de la misma solicitud → exactamente una `200`; el resto `409` | R09 | INT-S04 |
| EF2-AC12 | `id` que no es UUID, `status` no permitido o propiedades adicionales → `400`; solicitud inexistente → `404` | R10 | UNIT-S01, INT-S05 |
| EF2-AC13 | El panel solo es accesible con sesión; los botones de resolver solo aparecen en solicitudes `PENDING`; un `409` se muestra como mensaje claro con el estado actual | R01, R07, R08 | E2E-ADM01–ADM04 |
| EF2-AC14 | El token nunca es legible desde JavaScript del navegador (cookie `HttpOnly`) ni aparece en URL o logs | Seguridad | E2E-ADM05, revisión |
| EF2-AC15 | Cada intento de autenticación, cada acceso denegado y cada resolución quedan en el log estructurado de la API (D-EF-14) sin contraseñas, tokens ni datos personales innecesarios | RN-35 (parcial) | INT-LOG01 y revisión del log en F5 y F6 |

## 3. Autenticación

Decisiones D-EF-01, D-EF-13 y D-EF-15 (aprobadas).

| Aspecto | Regla |
|---|---|
| Contraseñas | bcrypt (`golang.org/x/crypto/bcrypt`), coste 12. Nunca se registran ni se devuelven |
| Token | JWT HS256 (`github.com/golang-jwt/jwt/v5`). Claims: `sub` (id del usuario), `role`, `iat`, `exp` (8 h), `iss` = `descubre-barquisimeto-api`. Se rechazan otros algoritmos (incluido `none`) |
| Secreto | `AUTH_SECRET` (≥ 32 bytes) en `.env`. Si falta o es corto, la API no arranca (D-EF-15). No se versiona ningún valor |
| Verificación | Middleware `RequireAdmin`: cabecera `Authorization: Bearer`, firma, `iss` y `exp`. Además (D-EF-13) comprueba en la base, en cada petición, que el usuario existe, está activo y es `ADMIN`; un JWT válido de un usuario desactivado o sin rol `ADMIN` no da acceso |
| Correo | Se normaliza a minúsculas y sin espacios en el login y en el alta |
| Alta de `ADMIN` | Sin registro público. Comando `go run ./cmd/create-admin` (`make admin-create`) que lee `ADMIN_EMAIL`, `ADMIN_NAME` y `ADMIN_PASSWORD` (≥ 12 caracteres) del entorno. Si el correo ya existe, termina con error sin modificarlo |
| Cookie (Next.js) | Nombre `db_admin_session`; `HttpOnly`, `SameSite=Strict`, `Path=/`, `Max-Age` = vida del token; `Secure` cuando el sitio se sirve por HTTPS |
| CSRF | La API no lee cookies: solo acepta el token en la cabecera, así que una petición entre sitios no lleva credenciales. Las mutaciones del panel son Server Actions de Next.js, que comprueban el origen |
| Rate limiting del login | Fuera del MVP (C5). Riesgo documentado |

### 3.1. Trazabilidad operativa (D-EF-14)

Logs JSON con `log/slog` en la salida estándar de la API. Cada evento lleva `time`, `event`, `result` y `request_id` (el de `middleware.RequestID`).

| `event` | `result` | Campos adicionales |
|---|---|---|
| `auth.login` | `success`, `invalid_credentials`, `invalid_request`, `error` | `user_id` solo si tuvo éxito |
| `auth.denied` | `unauthenticated`, `forbidden` | `reason` (`missing_token`, `invalid_token`, `expired_token`, `inactive_user`, `not_admin`) y `user_id` si el token era válido; ruta y método |
| `booking.resolve` | `success`, `conflict`, `not_found`, `invalid_request`, `error` | `user_id`, `booking_id`, `from_status` (si se conoce) y `requested_status` |

**No se registran** contraseñas, JWT, la cabecera `Authorization`, el correo de un intento fallido ni los datos de contacto u observaciones de las solicitudes. La dirección IP tampoco se registra en el MVP.

**Alcance:** es trazabilidad operativa básica. No es una auditoría persistente ni inmutable, así que RN-35 queda cubierta solo de forma **parcial** y A4 sigue pendiente.

### 3.2. Tabla `users`

**Tabla `users` (migración `000003_users`)**, según [`data-model.md`](../data/data-model.md) §3.1: `id UUID PK`, `name VARCHAR(200)`, `email VARCHAR(254) NOT NULL UNIQUE` con `CHECK (email = lower(email))`, `password_hash VARCHAR(100)`, `role VARCHAR(10) NOT NULL DEFAULT 'TOURIST' CHECK (role IN ('TOURIST','ADMIN'))` (DC-02), `is_active BOOLEAN NOT NULL DEFAULT true`, `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`. No se crean cuentas de turista en el MVP; el valor por defecto cumple la regla del modelo.

## 4. Contrato administrativo

Fuente canónica: [`openapi.yaml`](../api/openapi.yaml), sincronizado con README §4.

| Operación | Estado | Acceso | Respuestas |
|---|---|---|---|
| `POST /api/v1/auth/login` | **Nueva** (D-EF-02) | Público | `200`, `400`, `401`, `500` |
| `GET /api/v1/booking-requests` | **Nueva** (D-EF-02) | `ADMIN` | `200`, `400`, `401`, `403`, `500` |
| `PATCH /api/v1/booking-requests/{id}/status` | Existente, **sin cambios** de forma | `ADMIN` | `200`, `400`, `401`, `403`, `404`, `409`, `500` |

**Listado** (`GET /booking-requests`): `status` ∈ {`PENDING`, `CONFIRMED`, `REJECTED`}; `service_type` ∈ {`ACCOMMODATION`, `TOUR`}; `from` y `to` en formato `YYYY-MM-DD`, aplicados a `start_date`; `page` y `limit` como en `/attractions`. Respuesta `{data: BookingRequestAdmin[], pagination}`.

**Resolución** (`PATCH`): una sola sentencia `UPDATE booking_requests SET status = $2 WHERE id = $1 AND status = 'PENDING' RETURNING …`. Si no actualiza ninguna fila, se consulta el estado: inexistente → `404`; resuelta → `409` con `current_status`. Sin bloqueos explícitos (DC-14). Se permite resolver una solicitud aunque su servicio se haya desactivado después (OBS-06).

## 5. Panel (F7, funcional; el diseño final llega en F2)

| Ruta | Contenido |
|---|---|
| `/admin/login` | Formulario de correo y contraseña (Server Action). Error genérico en `401` |
| `/admin/solicitudes` | Filtros (`GET`), tabla con estado como texto e indicador (no solo color), paginación, detalle desplegable (`<details>`) con contacto y observaciones, botones "Confirmar" y "Rechazar" solo en `PENDING`, y "Cerrar sesión" |

**Nota de implementación (F7):**

- La bandeja usa una **lista de tarjetas** (`article` con el nombre del contacto como título) en lugar de una tabla: cada solicitud tiene ocho datos y un detalle desplegable, y una tabla no cabía a 360 px sin desplazamiento horizontal. El estado sigue mostrándose como texto y con un símbolo propio (●, ✓, ✕), no solo con color.
- Confirmar y rechazar son formularios con Server Actions que, tras la llamada, redirigen a la misma vista con un aviso validado (`aviso`, `ref`, `actual`). Así funcionan sin JavaScript y el `409` muestra el estado real.
- Un `401`/`403` de la API durante el renderizado pasa por `/admin/sesion-expirada` (Route Handler), que borra la cookie, porque un Server Component no puede modificar cookies.

- `src/proxy.ts` redirige `/admin/*` (salvo `/admin/login`) al login si no hay cookie.
- Si la API responde `401` (token caducado o cuenta desactivada), se borra la cookie y se redirige al login.
- El panel no aparece en la navegación pública; el enlace "Administración" va en el pie (F2).

## 6. Pruebas

| ID | Tipo | Caso |
|---|---|---|
| UNIT-L01 | Unitaria | Login con cuerpo inválido → `400` |
| UNIT-M01–M04 | Unitaria (middleware) | Sin cabecera, firma inválida o algoritmo distinto, token expirado → `401`; rol `TOURIST` → `403` |
| UNIT-B01 | Unitaria | Parámetros de listado inválidos → `400` |
| UNIT-S01 | Unitaria | `PATCH` con `id` no UUID, `status` no permitido o campos extra → `400` |
| INT-L01, INT-L02 | Integración | Login correcto; contraseña incorrecta, correo inexistente y usuario inactivo devuelven el mismo `401` |
| INT-M01, INT-M02 | Integración | Usuario desactivado después de emitir el token → `401` (D-EF-13); `TOURIST` → `403` |
| INT-B01–B04 | Integración | Campos del listado; filtros por estado, tipo y fechas; paginación y orden |
| INT-S01, INT-S02 | Integración | `PENDING → CONFIRMED` y `PENDING → REJECTED` persistidos |
| INT-S03 | Integración | Resuelta → `409` y la fila no cambia |
| INT-S04 | Integración | 10 goroutines resuelven la misma solicitud a la vez: exactamente una `200` |
| INT-S05 | Integración | Solicitud inexistente → `404` |
| INT-U01 | Integración | Restricciones de `users`: correo duplicado, correo con mayúsculas y rol inválido rechazados |
| INT-LOG01 | Integración | Captura del log durante login correcto, login fallido y resolución: aparecen los eventos esperados y no aparecen la contraseña, el token ni el correo del intento fallido |
| E2E-ADM01 | Playwright | `/admin/solicitudes` sin sesión redirige al login |
| E2E-ADM02 | Playwright | Login incorrecto muestra el error genérico |
| E2E-ADM03 | Playwright | Login → filtrar `PENDING` → confirmar una solicitud creada por la prueba → estado `CONFIRMED` en la UI y en PostgreSQL → sin botones |
| E2E-ADM04 | Playwright | Rechazar otra solicitud; cerrar sesión y comprobar que la bandeja vuelve a pedir login |
| E2E-ADM05 | Playwright | La cookie de sesión tiene `httpOnly: true` y `sameSite: "Strict"` |

Las pruebas E2E crean su propio `ADMIN` de prueba y sus solicitudes, y los eliminan al terminar. La contraseña de prueba se genera en la ejecución; no se versiona.

## 7. Fuera de este corte

Registro de turistas, recuperación de contraseña, cambio de contraseña desde la UI, varios roles administrativos, motivo de rechazo y notificación al visitante (A18), auditoría persistente e inmutable (A4; D-EF-14 solo da trazabilidad operativa), rate limiting (C5), revocación de tokens por lista negra.
