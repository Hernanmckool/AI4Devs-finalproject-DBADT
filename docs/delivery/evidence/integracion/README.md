# Evidencias — Versión integrada: Motion y directorio de alojamientos (2026-12-18)

Rama `final-project-hppy`. Servicios locales:

| Servicio | URL |
|---|---|
| Web | `http://localhost:3002` |
| API | `http://localhost:8081` |
| PostgreSQL | puerto `5434`, base `descubre`, contenedor `descubre-db` |

## 1. Cómo se integró

| Paso | Commit | Detalle |
|---|---|---|
| Motion | `df2ad83` | Los 22 cambios sin commit de la iteración de movimiento, sin modificarlos. Antes del commit: typecheck, build, `npm audit` 0 y E2E 27 de 27; con `--repeat-each=3`, 81 de 81 |
| Directorio | `7920168` | `git merge --squash feature/alojamientos-reales`, revisado archivo por archivo, con un único conflicto (`prompts.md`) resuelto conservando ambos textos |
| Ajustes | commit siguiente | Ver la sección 2 |

**Por qué squash y no merge:** el commit `9285226` de la rama de alojamientos contenía, en una evidencia, los nombres de pila de dos anfitriones de Airbnb.

- Un merge habría llevado ese commit al historial de la rama final. El squash solo incorpora el estado final de la rama, que no contiene esos nombres.
- Comprobación: `git grep` sobre el árbol y `git log -p` sobre los commits nuevos de `final-project-hppy`: 0 coincidencias.
- La rama `feature/alojamientos-reales` se conserva en local como respaldo y **no debe publicarse**.

## 2. Ajustes de la integración

- **`/alojamientos` con Motion.** El directorio suele quedar bajo el pliegue, donde la animación CSS de carga terminaba sin verse. Su cabecera y sus fichas ahora se revelan al hacer scroll con `Reveal`, igual que en Atractivos. Con `prefers-reduced-motion` no anima.
- **`design.spec.ts`.** La prueba "no queda contenido oculto ni recortado" también recorre `/alojamientos`.
- **Nueva prueba `EF4-AC13` en `directory.spec.ts`.** Lee de la API los alojamientos reales publicados y comprueba en `/alojamientos` que cada uno:
  - aparece con su enlace oficial;
  - no tiene botón de reserva ni etiqueta de demostración;
  - devuelve 404 en su página `/solicitar`.

  También comprueba que los demo llevan «Demostración». En una instalación sin directorio cargado, la prueba se omite y Playwright la informa como *skipped*.
- **`tests/e2e/capture-integracion.mjs`.** Hace el recorrido en el navegador y las capturas de esta carpeta. Usa `ADMIN_EMAIL` y `ADMIN_PASSWORD` de `.env` y no imprime credenciales.

## 3. Base de datos de desarrollo

1. **Diagnóstico.** `/alojamientos` en 3002 mostraba solo los dos demo por dos motivos:
   - la API en 8081 ejecutaba el código anterior al directorio;
   - la base `descubre` no tenía las migraciones `000004` y `000005` ni datos del directorio. Esos datos solo estaban en la base aislada `descubre_alojamientos`.
2. **Comprobaciones previas.** El `.env` apunta a `localhost:5434/descubre`. `docker compose ps` muestra solo `descubre-db` (proyecto `ai4devs-finalproject-dbadt`). No se tocaron contenedores ni bases de otros proyectos.
3. **Respaldo.** Antes de cambiar nada: `pg_dump -Fc` en `~/Developer/AI4Devs-backups/descubre-antes-integracion-20261218.dump`, con 3 alojamientos, 68 solicitudes y 1 usuario.
4. **Migración.** Con la API detenida, se aplicaron solo `000004` y `000005`. Se validó la restricción DC-26 (`VALIDATE CONSTRAINT`).
5. **Carga.** `make db-seed` dio `INSERT 0 0` en todo (idempotente, sin duplicados). Después, `make directory-load APPLY=1`:
   - 50 candidatos;
   - 3 publicados, 44 pendientes y 3 descartados.
6. **Instalación desde cero.** En una base temporal se aplicaron todas las migraciones, los seeds dos veces y los tres pasos del directorio. Resultado: 3 en el directorio, 2 demo activos y 1 demo inactivo. La base temporal se borró al terminar.

### Alojamientos publicados

| Tipo | Alojamiento | Modo | Reserva |
|---|---|---|---|
| Real | Lidotel Barquisimeto | `DIRECTORIO` | No: 404 `SERVICE_NOT_AVAILABLE` |
| Real | Hotel Trinitarias Suites | `DIRECTORIO` | No: 404 `SERVICE_NOT_AVAILABLE` |
| Real | Biotel Suites | `DIRECTORIO` | No: 404 `SERVICE_NOT_AVAILABLE` |
| Demo | Hotel Crepúsculo Demo | `SOLICITUD_HABILITADA` | Sí (201 `PENDING`) |
| Demo | Posada Cardenalito Demo | `SOLICITUD_HABILITADA` | Sí (201 `PENDING`) |

**Pendientes**, con su motivo en [`accommodations-sources.md` §4](../../../data/accommodations-sources.md):
- Hotel Jirahara.
- Hotel Crepúsculo.
- Hotel Aeropuerto y Posada Aeropuerto del Este, de `hotelesaeropuerto.com`.

Los cuatro figuraban antes como verificados, pero les falta una publicación independiente reciente (D-EF-25).

**Reservas a los reales, comprobadas por las dos vías:**
- Desde la API: un `POST` a cada uno devolvió 404 y no se guardó nada. El total pasó de 68 a 70 solicitudes por las dos aceptadas de los demo.
- Desde el frontend: su página `/solicitar` devuelve 404.

## 4. Pruebas de la versión integrada

| Verificación | Resultado |
|---|---|
| `gofmt -l`, `go vet ./...` | Sin hallazgos |
| Unitarias Go | 4 paquetes ok; 31 pruebas de nivel superior pasan y 0 fallan u omitidas ([`resultados/backend-unitarias.txt`](resultados/backend-unitarias.txt)) |
| Integración PostgreSQL ×3 | 35 pasan, 0 fallan y 0 omitidas en cada ejecución (`resultados/integracion-{1,2,3}.txt`) |
| E2E (`make test-e2e`) con `E2E_API_DOWN_URL` | 33 de 33 ([`resultados/e2e-con-a05.txt`](resultados/e2e-con-a05.txt)). Sin la segunda instancia, A05 se omite |
| E2E `--repeat-each=3 --workers=4` | 99 de 99 |
| Typecheck y build de Next.js | Sin errores. Build con `.env` cargado: `API_URL=http://localhost:8081` |
| `govulncheck` v1.1.4 | No vulnerabilities found |
| `npm audit` (frontend y E2E) | 0 vulnerabilidades |
| `redocly lint` 1.25.0 | Válido, con 10 advertencias de estilo (las mismas que antes). La copia del README §4 es idéntica |
| Privacidad | 0 URL de Airbnb, 0 nombres de anfitriones, 0 teléfonos, correos o RIF en `database/data` |
| Secretos | Sin `.env` versionado. Los valores locales de `AUTH_SECRET`, `ADMIN_EMAIL` y `ADMIN_PASSWORD` no aparecen en los cambios |

## 5. Recorrido en el navegador

Chromium con Playwright contra 3002. Salida en [`resultados/recorrido-navegador.txt`](resultados/recorrido-navegador.txt):

1. **Home.** 7 animaciones activas al cargar. Los fotogramas `home-0000ms`, `home-0300ms` y `home-1500ms` muestran la entrada del titular y del buscador. Tras el scroll, la cabecera pasa de transparente a sólida.
2. **Catálogo.** `?q=obelisco` devuelve un resultado, «Obelisco de Barquisimeto».
3. **Alojamientos.** 3 en el directorio (Biotel Suites, Hotel Trinitarias Suites y Lidotel Barquisimeto), 0 botones de reserva entre ellos, y 2 demo con la etiqueta «Demostración».
4. **Reserva demo.** Con el formulario de Posada Cardenalito Demo aparece la referencia y el estado `PENDING`.
5. **Panel ADMIN.**
   - Login correcto y la solicitud nueva aparece en pendientes.
   - Confirmarla funciona: la base la registra como `CONFIRMED`.
   - Al cerrar sesión, `/admin/solicitudes` redirige a `/admin/login`.

**Capturas:**
- `escritorio-home.png` y `movil-home.png`;
- `escritorio-alojamientos.png` y `movil-alojamientos.png`;
- `escritorio-reserva-demo.png` y `escritorio-admin-bandeja.png`;
- los fotogramas del hero.

Las de Atractivos están en [`../motion/`](../motion/README.md).

## 6. Limitaciones

- Las pruebas E2E de reservas dejan sus solicitudes en la base de desarrollo. Es su comportamiento previo; las de administración sí borran las suyas.
- Los cuatro pendientes no se publicarán hasta que tengan una fuente independiente leída de primera mano.

## 7. Limpieza previa a la publicación (2026-12-19)

- **Solicitudes de prueba.** La base de desarrollo tenía 78 solicitudes, todas sintéticas sin ambigüedad: dominios reservados `example.com` y `example.test`, sin teléfono ni observaciones.

  | Origen | Nombre | Correo | Cantidad |
  |---|---|---|---|
  | E2E de reservas | «Visitante E2E» | `e2e+<marca de tiempo>@example.com` | 71 |
  | Recorridos de verificación | «Visitante Verificación» / «Verificacion Integracion» | `verificacion@example.com` / `verif@example.test` | 5 |
  | Script de capturas de F2 | «Captura F2» | `captura-f2@example.com` | 2 |

  Antes de borrar se exportaron a CSV, fuera del repositorio. Se eliminaron con un filtro exacto por nombre y correo, y no quedó ninguna solicitud real ni ambigua. Las que dejó la última ronda de pruebas se borraron con el mismo filtro. Resultado: 0 solicitudes.
- **Comprobación tras la limpieza:**
  - los 3 reales siguen publicados y devuelven `404 SERVICE_NOT_AVAILABLE` en la API y 404 en `/solicitar`;
  - los 2 demo aceptan solicitudes (201 `PENDING`);
  - E2E 33 de 33 con A05 e integración 35 de 35.
- **Evidencias.** Las de Motion e integración suman unos 40 MB, de los que 6 MB son los dos vídeos. La documentación cita todos los archivos, por su nombre o sin la extensión, así que no se eliminó ninguno.
  - Una cuantización a paleta, con mismos nombres y dimensiones, bajaría los PNG de 32 a 10 MB sin pérdida visible.
  - No se aplicó en un commit nuevo: los originales ya están en `df2ad83` y `3581ba9`, y el push enviaría ambas versiones (unos 62 MB en lugar de 52 MB).
  - La única forma de reducir el peso publicado es reescribir esos commits locales antes del primer push. Queda a decisión del responsable.
