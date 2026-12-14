# ADR-P01 — Mecanismo de autenticación

| Campo | Valor |
|---|---|
| Estado | **Aceptada** (Entrega Final). *Antes: pendiente, sin mecanismo seleccionado (Entrega 1 y Entrega 2).* |
| Fecha del registro original | 2026-10-19 (ejecución documental de la entrega 1) |
| Fecha de la decisión | 2026-12-14, aprobada por el responsable del proyecto (D-EF-01 en [SPEC-EF-00](../../specs/final-00-decisiones.md)) |
| Fuente | [`README.md`](../../../README.md) §1.2, §2.1, §2.5 y §4; [`security.md`](../security.md#4-evaluación-de-mecanismos-de-autenticación); [SPEC-EF-02](../../specs/final-02-administracion.md) |

## Contexto y problema

Existen dos perfiles autenticados con accesos distintos:

- `TOURIST`: guarda y recupera sus propios recorridos (F07).
- `ADMIN`: consulta y resuelve solicitudes (F05).

El registro público asigna `TOURIST`; las cuentas `ADMIN` se crean solo mediante un procedimiento autorizado (README §2.5). El modelo de datos incluye `users.password_hash`.

El mecanismo elegido condiciona las sesiones, el uso de tokens o cookies, la protección CSRF, el manejo de expiración y cierre de sesión, y las pruebas de 401/403. En el MVP final solo se implementa el perfil `ADMIN` (F07 y las cuentas de turista quedan fuera del alcance).

## Decisión

**Alternativa B de [`security.md` §4](../security.md#4-evaluación-de-mecanismos-de-autenticación): token firmado emitido por el backend**, con estas condiciones:

1. **JWT HS256** con expiración de 8 horas, emitido por `POST /api/v1/auth/login` y verificado por la API en la cabecera `Authorization: Bearer`. Se rechaza cualquier otro algoritmo.
2. **Contraseñas con bcrypt** (coste 12). Nunca se registran ni se devuelven.
3. **El navegador no guarda el token en almacenamiento accesible desde JavaScript.** Next.js lo guarda en una cookie `HttpOnly; SameSite=Strict` (`Secure` con HTTPS) y lo reenvía desde el servidor a la API. Esto mitiga el riesgo de XSS que `security.md` señalaba para la alternativa B.
4. **Autorización por rol:** sin token o con un token inválido → `401`; rol distinto de `ADMIN` → `403`.
5. **Alta de `ADMIN`** mediante un comando de línea (`cmd/create-admin`) que lee las credenciales del entorno. No hay registro público.
6. Secreto de firma en `AUTH_SECRET`, fuera del repositorio.

Decisiones complementarias aprobadas al cerrar F1 (SPEC-EF-00 §5):

7. **Revocación inmediata (D-EF-13):** en cada petición administrativa se comprueba en la base que el usuario existe, está activo y es `ADMIN`. Un JWT válido no da acceso a un usuario desactivado o sin ese rol.
8. **Trazabilidad operativa (D-EF-14):** logs estructurados de los intentos de autenticación, los accesos denegados y las resoluciones, sin contraseñas, tokens ni datos personales innecesarios. No es una auditoría persistente (A4 sigue pendiente).
9. **Secreto obligatorio (D-EF-15):** si falta `AUTH_SECRET` o tiene menos de 32 bytes, la API no arranca.

## Alternativas consideradas

Evaluadas por primera vez en la Entrega 1 ([`security.md` §4](../security.md#4-evaluación-de-mecanismos-de-autenticación)):

| Alternativa | Motivo para no elegirla |
|---|---|
| A — Sesión en servidor con cookie | Necesita almacenar sesiones, y el modelo aprobado de 15 tablas no tiene tabla para ello |
| C — Proveedor de identidad externo | Introduce un servicio externo, que requiere autorización expresa y contradice ADR-D03 (infraestructura propia) |

## Consecuencias positivas

- Encaja con el esquema `BearerAuth` ya contratado y no cambia el modelo de datos más allá de la tabla `users` aprobada.
- La API no lee cookies: una petición entre sitios no lleva credenciales, lo que simplifica la protección CSRF.
- Las pruebas de 401 y 403 se pueden ejecutar contra un mecanismo real.

## Consecuencias negativas

- Dos dependencias Go nuevas: `github.com/golang-jwt/jwt/v5` y `golang.org/x/crypto`.
- Cada petición administrativa hace una consulta adicional a `users` (D-EF-13), a cambio de poder revocar el acceso de inmediato.
- Rotar `AUTH_SECRET` cierra todas las sesiones.

## Riesgos y limitaciones

- Sin rate limiting en el login (C5): riesgo de fuerza bruta, documentado y fuera del MVP.
- Sin recuperación ni cambio de contraseña desde la UI.

## Decisiones relacionadas pendientes

A4 (auditoría persistente), C5 (rate limiting), registro de turistas (F07).

## Criterios de cierre (cumplidos)

1. Evaluación de alternativas aprobada por el responsable: D-EF-01, 2026-12-14.
2. Procedimiento de alta de cuentas `ADMIN`: comando `create-admin` (SPEC-EF-02 §3).
3. Esquema de seguridad actualizado en OpenAPI (`bearerFormat: JWT`) y protección CSRF definida (SPEC-EF-02 §3). Sin CORS: el navegador usa el mismo origen (D-E2-03).
4. Algoritmo de hash: bcrypt.
