# Despliegue público de demostración (Vercel + Neon)

**URL pública:** https://descubre-barquisimeto.vercel.app
**Rama:** `deploy/vercel-demo`, creada desde `finalproject-hppy` (`ab39d23`). Desplegada el 20-12-2026.

Es una demo académica aislada. Usa solo datos de demostración y no comparte nada con las instalaciones locales, el VPS ni otros proyectos.

## Arquitectura

| Pieza | Proyecto Vercel | Raíz | Detalle |
|---|---|---|---|
| Web Next.js 16 | `descubre-barquisimeto` | `frontend/` | Preset `nextjs` (`frontend/vercel.json`). Es el único punto de entrada para el usuario. |
| API Go/Chi | `descubre-barquisimeto-api` | `backend/` | Preset `go` (`backend/vercel.json`). Runtime Go de Vercel, en beta: compila `cmd/api` y lo ejecuta como Vercel Function con Fluid compute. |
| PostgreSQL | Neon `descubre-demo-db` (integración de Vercel) | — | Región `iad1` (us-east-1), PostgreSQL 18. Solo está conectada al proyecto de la API. |

- **Rutas:** el navegador solo habla con la web. Las rewrites de `next.config.ts` (D-E2-03) reenvían `/api/v1/*` a `API_URL`, y los Server Components y Server Actions llaman a `API_URL` directamente.
- **Por qué dos proyectos y no *Services*:**
  - *Vercel Services* (un proyecto, varios servicios) está en beta y su documentación no incluye ejemplos de Go.
  - El runtime Go exige `go.mod` en la raíz del proyecto, y aquí está en `backend/`.
  - Dos proyectos es la configuración documentada y no obliga a reorganizar el monorepo.
- **Conexión a la base:** la API usa `DATABASE_URL`, que es la cadena **con pooling** (PgBouncer en modo transacción). pgx funciona con ella porque Neon admite *prepared statements* a nivel de protocolo. Migraciones, seeds y scripts usan `DATABASE_URL_UNPOOLED`.

## Variables de entorno (solo en Vercel, nunca en Git)

| Proyecto | Variable | Origen |
|---|---|---|
| API | `DATABASE_URL`, `DATABASE_URL_UNPOOLED`, `PG*`… | Integración Neon |
| API | `AUTH_SECRET` | Nueva (`openssl rand -base64 48`), *sensitive* |
| API y web | `LOGIN_PROXY_TOKEN` | Nueva (`openssl rand -hex 32`), *sensitive*, el mismo valor en los dos proyectos |
| Web | `API_URL` | `https://descubre-barquisimeto-api.vercel.app` |

El puerto lo da Vercel en `PORT`. La API lo usa cuando no hay `API_PORT`.

## Cambios de código para el despliegue

Todos se activan solo con variables nuevas. Sin ellas, la instalación local se comporta igual que en `finalproject-hppy`.

| Cambio | Archivos |
|---|---|
| `PORT` como alternativa a `API_PORT` | `backend/internal/config/config.go` |
| `LoginGuard` en `POST /api/v1/auth/login` (activo con `LOGIN_PROXY_TOKEN`) | `backend/internal/controllers/login_guard.go` |
| El login reenvía el token y la IP de `x-forwarded-for`; mensaje para el error 429 | `frontend/src/services/admin.ts`, `frontend/src/app/admin/actions.ts` |

`LoginGuard`:
- Rechaza con 403 el login que no lleva el token compartido, ya sea contra la URL de la API o desde el navegador vía `/api/v1`.
- Limita a 10 los fallos por IP en 10 minutos.
- Ese límite vive en la memoria de cada instancia: en producción, 12 fallos seguidos no lo activaron porque Vercel reparte las peticiones entre instancias.

El límite efectivo es la regla del firewall de Vercel (WAF), publicada el 20-12-2026 solo en el proyecto web. No afecta a otros proyectos ni a la API:
- **Regla:** «Limitar login admin».
- **Condición:** `POST /admin/login`.
- **Límite:** 10 peticiones por IP cada 600 s, con *fixed window* (respuesta 429).

## Seguridad

- **Datos:** solo de demostración. 11 atractivos con fuente, 3 alojamientos demo y 3 hoteles reales del directorio, sin botón de reserva. La API devuelve 404 `SERVICE_NOT_AVAILABLE` y la base los protege con la restricción `accommodations_booking_authorized_chk`.
- **HTTPS:** lo impone Vercel, con HSTS `max-age=63072000; includeSubDomains; preload`.
- **Cookie de sesión:** `db_admin_session` con `Secure`, `HttpOnly` y `SameSite=Strict`, verificada en producción.
- **Cuenta de administración:** exclusiva de la demo, con contraseña aleatoria nueva. No es la cuenta de desarrollo ni la del README (`admin.demo@example.com` sirve solo en local). Las credenciales se entregan en el formulario de entrega y **no están en el repositorio**.
- **Secretos:** se generaron de nuevo para esta demo. Viven en las variables de Vercel y en una copia local fuera del repositorio, con permisos 600.

## Preparación de la base (reproducible)

```bash
# DATABASE_URL_UNPOOLED: de `vercel env pull <archivo-fuera-del-repo> --environment production`
docker run --rm -e U="$DATABASE_URL_UNPOOLED" -v "$PWD/database:/database:ro" postgres:18-alpine sh -c \
  'for f in $(ls /database/migrations/*.up.sql | sort) $(ls /database/seeds/*.sql | sort); do psql "$U" -v ON_ERROR_STOP=1 -f "$f"; done'
cd backend
DATABASE_URL="$DATABASE_URL_UNPOOLED" ADMIN_NAME="Evaluador Demo" ADMIN_EMAIL=… ADMIN_PASSWORD=… go run ./cmd/create-admin
DATABASE_URL="$DATABASE_URL_UNPOOLED" go run ./cmd/accommodations-directory import  -file ../database/data/accommodation-candidates.csv   -apply
DATABASE_URL="$DATABASE_URL_UNPOOLED" go run ./cmd/accommodations-directory review  -file ../database/data/accommodation-verification.csv -apply
DATABASE_URL="$DATABASE_URL_UNPOOLED" go run ./cmd/accommodations-directory promote -apply
```

Despliegue (CLI de Vercel; cada directorio enlazado a su proyecto): `cd backend && vercel deploy --prod`. Después, con `API_URL` ya definida, `cd frontend && vercel deploy --prod`.

## Verificación en producción (20-12-2026)

| Comprobación | Resultado |
|---|---|
| Recorrido literal del README §1.4.5 (HU-001, HU-002, HU-003) con la cuenta de la demo | 26/26 |
| E2E completa con `WEB_URL` pública y `DATABASE_URL` de Neon | 28 pasan, 3 fallan y 1 se omite (A05). Los 3 fallos fueron `ERR_NETWORK_IO_SUSPENDED` y `ERR_NETWORK_CHANGED`, porque el equipo entró en reposo. Al repetir `admin.spec.ts` y `design.spec.ts` con `caffeinate`: 14/14. |
| Home y Motion | `h1` visible, 26 elementos animados y ninguno oculto tras recorrer la página |
| Móvil (iPhone 13) en `/`, `/atractivos`, `/alojamientos` y `/admin/login` | 200, sin desbordamiento horizontal y sin errores de consola |
| Tres hoteles reales | Biotel Suites, Hotel Trinitarias Suites y Lidotel Barquisimeto, sin «Solicitar reserva» |
| Solicitud demo | Referencia UUID y estado «Pendiente de revisión (PENDING)» |
| Administración | Login, confirmación, filtro «Confirmadas» y cierre de sesión (la cookie desaparece) |
| Login directo contra la API sin token | 403 |
| Logs de la API (30 min, la retención del plan Hobby) | 102 registros, 0 errores y ningún fallo de conexión a PostgreSQL |

Los datos que crearon las pruebas se borraron al terminar: quedaron 0 solicitudes.

### Validación final (20-12-2026, versión `ca0999c`, sin el cintillo de demo)

La web y la API se desplegaron de nuevo desde el mismo árbol que publican las ramas académicas.

| Comprobación | Resultado |
|---|---|
| Recorrido literal del README §1.4.5 (HU-001, HU-002, HU-003) | 26/26 |
| E2E completa contra la URL pública | 32 pasan, 0 fallan y 1 se omite (A05) |
| Cintillo «Demo académica» en `/`, `/atractivos`, `/alojamientos` y `/admin/login` (móvil y escritorio) | No aparece. La cabecera empieza en `top: 0`, sin hueco ni superposiciones. |
| Móvil (iPhone 13) y escritorio | Sin desbordamiento horizontal ni errores de consola. La navegación Inicio → Atractivos → Alojamientos funciona desde la cabecera. |
| Login legítimo | Funciona. La cookie es `Secure`, `HttpOnly` y `SameSite=Strict`. |
| Regla del WAF «Limitar login admin» | Publicada solo en `descubre-barquisimeto`; `vendify`, `tbrf-cli` y la API no tienen reglas. Al superar el límite, `POST /admin/login` responde 429 (`x-vercel-mitigated: deny`), mientras que `GET /admin/login` y el resto del sitio siguen respondiendo 200. Pasada la ventana, el administrador vuelve a entrar. |

**Limitación conocida:** mientras dura el bloqueo, la página de login no muestra el formulario con un mensaje propio, sino la respuesta «Too Many Requests» del firewall. Desaparece al terminar la ventana de 10 minutos.

## Operación y retirada

- **Reinicio de datos:** borrar `booking_requests` desde `DATABASE_URL_UNPOOLED`. Para volver al estado inicial, aplicar de nuevo los seeds.
- **Retirada tras la evaluación:**
  - eliminar los proyectos `descubre-barquisimeto` y `descubre-barquisimeto-api`;
  - eliminar el recurso Neon `descubre-demo-db`.
