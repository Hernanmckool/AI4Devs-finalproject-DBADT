# Entrega Final — Descubre Barquisimeto

> **Rama:** `final-project-hppy`, en <https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT/tree/final-project-hppy>.
> **Estado de publicación:** rama publicada en el repositorio público, sin Pull Request. La entrega académica se hace con la URL de la rama y el Typeform (opción A: repositorio con acceso al código).
> **Fecha de cierre:** 2026-12-17. Ampliada el 2026-12-18 con Motion y el directorio de alojamientos; cierre definitivo el 2026-12-19.

## 1. Qué contiene esta carpeta

| Documento | Contenido |
|---|---|
| [`instalacion.md`](instalacion.md) | Instrucciones para ejecutar el proyecto en una máquina nueva, credenciales configurables y comandos de prueba |
| [`guion-demo.md`](guion-demo.md) | Guion de demostración de 2–3 minutos. **No se ha grabado ningún vídeo** |
| [`uso-de-ia.md`](uso-de-ia.md) | Resumen del uso de IA durante el desarrollo |
| [`resultados/`](resultados/) | Salidas reales de las pruebas y verificaciones de F8 |
| [`../evidence/integracion/`](../evidence/integracion/README.md) | Versión integrada (Motion y directorio de alojamientos, 2026-12-18): pruebas, recorrido en navegador y capturas |
| [`../evidence/f2/`](../evidence/f2/README.md) | Capturas de escritorio y móvil de todas las pantallas y tabla de contraste |
| [`../evidence/f4/`](../evidence/f4/README.md) | Capturas del catálogo: estados vacío, error, sin foto |

## 2. Funcionalidades implementadas

| Historia | Qué se puede hacer | Dónde |
|---|---|---|
| **HU-001** Explorar atractivos | Catálogo de 11 atractivos reales de Barquisimeto con 10 fotografías auténticas y su crédito (autor, licencia, original, adaptación). Búsqueda por nombre, filtro por 7 categorías y paginación, todo en la URL. Estados de carga, vacío, fuera de rango y error con reintento | `/atractivos`, `GET /api/v1/attractions`, `GET /api/v1/categories` |
| **HU-002** Solicitar alojamiento | Listado de alojamientos activos, formulario sin registro, validación en la API y confirmación con número de referencia y estado `PENDING`. Desde el 2026-12-18 incluye un directorio de alojamientos reales verificados ([SPEC-EF-04](../../specs/final-04-alojamientos-reales.md)), con enlace oficial y sin reservas, y filtros por tipo y localidad | `/alojamientos`, `/alojamientos/{id}/solicitar`, `POST /api/v1/booking-requests` |
| **HU-003** Gestionar solicitudes | Login de `ADMIN` (JWT HS256 de 8 h en una cookie `HttpOnly`), bandeja con filtros por estado, servicio y fechas, paginación, detalle de contacto, confirmar y rechazar solo `PENDING`, conflicto `409` visible, cierre de sesión | `/admin/login`, `/admin/solicitudes`, `POST /api/v1/auth/login`, `GET /api/v1/booking-requests`, `PATCH /api/v1/booking-requests/{id}/status` |
| Diseño | Home editorial "La Ciudad de los Crepúsculos", fuentes locales (Bricolage Grotesque e Inter), mobile-first, contraste AA, `prefers-reduced-motion`. Animaciones con Motion en Home, Atractivos y el directorio ([`motion.md`](../../design/motion.md)) | Todas las pantallas |

**Seguridad aplicada:**

- Contraseñas con bcrypt (coste 12).
- `AUTH_SECRET` de al menos 32 bytes, obligatorio: sin él la API no arranca.
- El middleware comprueba en la base, en cada petición, que el usuario existe, está activo y es `ADMIN`.
- Respuestas `401` y `403` según el contrato.
- Mismo `401` genérico para cualquier credencial inválida.
- Log JSON sin contraseñas, tokens ni datos de contacto.
- Resolución atómica con un único `UPDATE` condicional, probada con 10 peticiones simultáneas.
- Sin valores por defecto que apunten a puertos de otros proyectos.
- Toolchain Go fijada en go1.26.12: `govulncheck` sin hallazgos.

## 3. Fuera del MVP

Mapa (F06), recorridos del turista (F07), cuentas de turista y registro público, pagos, notificaciones al visitante y motivo de rechazo (A18), recuperación o cambio de contraseña, varios roles administrativos, auditoría persistente (A4), *rate limiting* del login (C5), interfaz pública de tours, fotos de alojamientos, 3D y despliegue en el VPS (Coolify).

## 4. Limitaciones conocidas

- **Solo local:** no hay despliegue ni URL pública.
- **Datos de demostración:** alojamientos y tour son ficticios y están marcados como tales. Los atractivos son reales y verificables ([`attractions-sources.md`](../../data/attractions-sources.md)).
- **Tours:** la API acepta solicitudes de tour y el panel las muestra, pero no hay pantalla pública para solicitarlos.
- **Sesión:** cerrar sesión borra la cookie; el JWT sigue siendo válido hasta que caduca (8 h) si alguien lo hubiera copiado. Desactivar la cuenta lo revoca al instante (D-EF-13); rotar `AUTH_SECRET` cierra todas las sesiones.
- **Cookie `Secure`:** se activa cuando la petición llega por HTTPS, según `x-forwarded-proto` u `Origin`. Detrás de un proxy, este debe enviar `X-Forwarded-Proto`.
- **Login:** sin límite de intentos (C5).
- **Trazabilidad:** el log es operativo, no una auditoría persistente; RN-35 está cubierta parcialmente.
- **Búsqueda:** no ignora tildes ("Bolivar" no encuentra "Bolívar", D-EF-16).
- **Pruebas de frontend:** se hacen con Playwright, sin Vitest ni React Testing Library (D-EF-10). No hay CI.
- **E2E-A05:** necesita una segunda instancia de Next.js con la API inaccesible (`E2E_API_DOWN_URL`).
- **E2E de administración:** necesitan Go en el `PATH`, porque crean su `ADMIN` con `cmd/create-admin`.
- **Modo desarrollo:** `next dev` compila cada ruta en su primera visita. La verificación se hizo con `make web-prod`.

## 5. Resultados de pruebas (F8, 2026-12-17)

Ejecutados en macOS 15 (Apple Silicon), Docker Desktop, Go 1.26.12, Node 24, con los servicios en 5434, 8081 y 3002. Salidas completas en [`resultados/`](resultados/).

| Verificación | Resultado |
|---|---|
| `go vet ./...`, `gofmt -l` | Sin hallazgos |
| Unitarias Go (`make test-unit`) | 22 pruebas de nivel superior, todas pasan (con subcasos), en 3 paquetes |
| Integración Go + PostgreSQL 16 (`make test-integration`) | 30 pruebas pasan; 3 ejecuciones consecutivas en verde |
| E2E Playwright (`make test-e2e`) | 25 tests: **24 pasan y 1 se omite** (E2E-A05). Con `E2E_API_DOWN_URL`: **25 de 25**. Con `--repeat-each=3`: **75 de 75** |
| Typecheck (`npm run typecheck`) y build (`make web-prod`) | Sin errores; el build no referencia fuentes remotas (EF3-AC07) |
| `govulncheck` v1.1.4 | Con go1.26.5: 16 vulnerabilidades de la biblioteca estándar. Se fijó `toolchain go1.26.12`. Ahora: **No vulnerabilities found** |
| `npm audit` (frontend, E2E) | 0 vulnerabilidades |
| Lint OpenAPI (`@redocly/cli@1.25.0`) | Válido, 10 advertencias de estilo; copia de README §4 idéntica |
| Migraciones en base aislada | `up` → `down` (0 tablas) → `up` (8 tablas); seeds idempotentes |
| Secretos | Sin `.env` versionado; `.env.example` sin valores secretos; los secretos locales no aparecen en el historial |
| Responsive y accesibilidad básica | Sin scroll horizontal a 360, 768 y 1280 px en 5 pantallas; teclado y `prefers-reduced-motion` probados; contraste AA calculado |
| Cobertura de `internal/services` (unitarias) | 90,8 % de sentencias (objetivo: 80 %). Casi toda llega desde las pruebas HTTP de controllers |
| Mutación (INT-S03/S04) | Quitar `AND status = 'PENDING'` hace fallar 3 pruebas: las pruebas detectan la carrera |

## 6. Commits de la Entrega Final

| Commit | Fase |
|---|---|
| `d349d64` | F0/F1: entorno reproducible y especificaciones |
| `039987f` | F3: catálogo de atractivos (backend y datos reales) |
| `d847bc9` | F4: catálogo en el frontend, diseño editorial y configuración segura |
| `8f9b002` | F5: autenticación administrativa |
| `6842c50` | F6: bandeja y resolución atómica |
| `7f9b72e` | F7: panel administrativo |
| `c6d9183` | F2: rediseño visual |
| `959782f` | F8: certificación, documentación y evidencias |
| `bb2ecf7` | Auditoría final sobre un clon limpio |
| `df2ad83` | Iteración de movimiento con Motion (Home y Atractivos) |
| `7920168` | Directorio de alojamientos reales (SPEC-EF-04), integrado con squash |
| *(este commit)* | Ajustes de integración, prueba EF4-AC13 y evidencias de la versión integrada ([`integracion`](../evidence/integracion/README.md)) |

## 7. Typeform

Datos para completar el formulario de entrega, según los campos que pida:

- **URL del repositorio:** <https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT>
- **URL de la rama:** <https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT/tree/final-project-hppy>.
- **Documento principal:** `README.md` de la rama. Esta carpeta resume la entrega.
- **Prompts:** `prompts.md`.
- **Demo pública:** https://descubre-barquisimeto.vercel.app. Usa Vercel (web Next.js y API Go) y Neon (PostgreSQL), con solo datos de demostración. Arquitectura, seguridad y verificación en [`despliegue-vercel.md`](despliegue-vercel.md). Las credenciales de administración de la demo se entregan en el formulario y no están en el repositorio.
- **Evidencia de funcionamiento:** opción A, repositorio con acceso al código. El README §1.4 permite instalar y verificar las tres historias desde cero. Las capturas están en `docs/delivery/evidence/`. No hay vídeo grabado; hay un guion en [`guion-demo.md`](guion-demo.md).
