# Evidencia de SPEC-EF-04: directorio de alojamientos reales

> **Rama:** `feature/alojamientos-reales`, en un worktree independiente creado desde `959782f`. No se ha publicado.
> **Fecha:** 2026-12-18.
> **Entorno aislado:** base `descubre_alojamientos` (desarrollo) y `descubre_aloj_test` (integración), API en 8086 y web en 3005. No se tocó la base `descubre` ni la iteración de Motion.

## Revisión de calidad (2026-12-18, D-EF-25)

Tras la aprobación funcional se revisaron las siete fuentes.

- **Titularidad:** los siete sitios los publica el propio establecimiento o su cadena. En varios aparece la agencia web que los desarrolló, pero ninguno es un portal de terceros.
- **Nueva exigencia:** una fecha de modificación del sitio no prueba que el establecimiento funcione. Desde esta revisión, cada `VERIFICADO` exige además una publicación independiente, fechada dentro de los 12 meses y leída de primera mano: es el criterio 5 de SPEC-EF-04 §6.
- **Quiénes la cumplen:** solo **Lidotel Barquisimeto, Hotel Trinitarias Suites y Biotel Suites**.
- **Retirados del directorio:** Jirahara, Crepúsculo y las dos sedes de `hotelesaeropuerto.com`. Sus candidatos quedan **pendientes**, con su motivo. El detalle está en [`accommodations-sources.md` §4](../../../data/accommodations-sources.md#4-revisión-de-calidad-2026-12-18).
- **Código nuevo:**
  - migración aditiva `000005`, con `operation_url`, `operation_date` y la restricción DC-26;
  - el comando valida el criterio 5 y rechaza el archivo entero si un `VERIFICADO` no lo cumple;
  - `review` retira un publicado cuya decisión pasa a `PENDIENTE`, en una sola transacción;
  - `report` lista los publicados sin evidencia de operación vigente.
- **Resultados:** la carga está en [`resultados/05-revision-calidad-carga.txt`](resultados/05-revision-calidad-carga.txt) y la auditoría de autorización y datos demo en [`resultados/06-autorizacion-demo.txt`](resultados/06-autorizacion-demo.txt).

## Capturas

Las capturas usan los datos reales del directorio local:

- [`alojamientos-escritorio.png`](alojamientos-escritorio.png): 1280 px.
- [`alojamientos-movil.png`](alojamientos-movil.png): 390 px.
- [`alojamientos-filtro-posada.png`](alojamientos-filtro-posada.png): filtros `type=POSADA&locality=Barquisimeto`.

Las genera `tests/e2e/capture-ef4.mjs`.

## Resultados

Las salidas completas están en [`resultados/`](resultados/).

| Verificación | Resultado |
|---|---|
| `gofmt`, `go vet` | Sin diferencias ni avisos |
| Unitarias Go (`./internal/...`) | ok. Pruebas nuevas: 6 de `directory` (con 11 casos del criterio 5) y 3 del controlador de alojamientos |
| Integración PostgreSQL ×3 | ok en las 3 ejecuciones. Pruebas nuevas: 5. Cubren la retirada y la republicación, el rechazo de la retirada de un real con solicitudes autorizadas, la restricción DC-26 y `000004` y `000005` `up` → `down` → `up` en una base aislada |
| Pruebas de mutación | Al quitar `listing_mode = 'SOLICITUD_HABILITADA'` de la inserción, `POST → 201` y la prueba falla. Lo mismo ocurre sin la validación del criterio 5 y si la retirada no borra la ficha. Las tres reglas están cubiertas |
| E2E (suite completa) | 29 pasan y 1 se omite. El omitido es A05, que necesita `E2E_API_DOWN_URL`, igual que en F8 |
| E2E repetida (`--repeat-each=4 --workers=6`) | 3 rondas de 60 pruebas pasan sin fallos. Antes se corrigió una carrera entre workers (ver el commit `9285226`) |
| Typecheck y build | ok |
| `govulncheck`, `npm audit` | Sin vulnerabilidades |
| `redocly lint` | Válido, con 10 avisos (los mismos 10 que antes del cambio). La copia del README §4 es idéntica |
| Privacidad | Sin URL de Airbnb, sin nombres de anfitriones, sin teléfonos ni correos en los datos y sin dirección, descripción, contacto ni coordenadas en los alojamientos reales |
| Reglas de reservas | **En PostgreSQL**, `accommodations_booking_authorized_chk` rechaza tanto insertar un real reservable sin autorización como convertir un publicado en reservable. **En el backend**, la inserción exige `SOLICITUD_HABILITADA` y una verificación vigente: `POST` a cada publicado devuelve `404 SERVICE_NOT_AVAILABLE`, con 51 solicitudes antes y 51 después. Hay 0 reales reservables |
| Datos demo | Mismos nombres y UUID, sufijo «Demo», `is_demo = true`, insignia «Demostración» y aviso en la página y en el pie. No tienen enlace oficial ni fecha de verificación. Siguen admitiendo solicitudes y el E2E académico de reserva pasa. El «Hotel Crepúsculo» real está pendiente, así que no convive con su homónimo demo |

## Directorio local

Tras la revisión de calidad, `descubre_alojamientos` tiene **3 alojamientos publicados en `DIRECTORIO`**: Lidotel Barquisimeto, Hotel Trinitarias Suites y Biotel Suites. Además hay 44 candidatos pendientes y 3 descartados. El detalle está en [`docs/data/accommodations-sources.md`](../../../data/accommodations-sources.md).

## Integración posterior con la rama de Motion

> **Realizada el 2026-12-18.** Resultado y verificación en [`../integracion/README.md`](../integracion/README.md). El paso 2 no usó `git merge --no-ff`, sino `git merge --squash`: así el historial de `final-project-hppy` no incorpora el commit `9285226`, que contenía dos nombres de anfitriones en una evidencia. Los pasos 3 y 4 se siguieron tal cual. El paso 5 también se hizo: las fichas del directorio usan `Reveal`. El paso 6 sigue pendiente, porque el worktree se conserva como respaldo.

Las dos líneas de trabajo **no comparten ningún archivo**. Lo comprobó `comm` entre `git diff --name-only 959782f..feature/alojamientos-reales` y los cambios sin commit de Motion. No se esperan conflictos textuales.

1. **Cerrar Motion.** En `~/Developer/AI4Devs-finalproject-DBADT`, cuando apruebes Motion, haz su commit en `final-project-hppy`, o en una rama propia si prefieres mantener intacta la rama académica.
2. **Integrar la rama.** Desde la rama elegida: `git merge --no-ff feature/alojamientos-reales`.
3. **Actualizar la base de desarrollo.**

   > **No uses `make db-migrate` sobre una base existente.** Vuelve a ejecutar todas las migraciones desde `000001` y falla al crear tablas que ya existen. Aplica solo las dos nuevas, que son aditivas:

   1. Detén la API.
   2. Aplica las dos migraciones nuevas, una sola vez:

      ```sh
      docker compose exec -T db psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
        -f /database/migrations/000004_accommodation_directory.up.sql
      docker compose exec -T db psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
        -f /database/migrations/000005_directory_operation_evidence.up.sql
      ```
   3. `make db-seed`. Es idempotente; los datos demo ya los marca `000004`.
   4. `make directory-load APPLY=1`.
   5. Arranca de nuevo la API (`make api`) y la web (`make web-prod`).

   **Hasta que no haya código nuevo, no publiques el directorio en una base que use la API antigua.** El código anterior a 000004 no conoce `listing_mode` y aceptaría solicitudes en cualquier alojamiento activo.
4. **Verificar:** `make test-unit test-integration test-e2e`. Hay dos puntos que comprobar después de combinar:
   - Las pruebas de Motion en `design.spec.ts` ("no queda contenido oculto ni recortado" y EF3-AC05 con `getAnimations()`) también recorren `/alojamientos`. La animación nueva `.entry` usa `rise`, que la regla global de `prefers-reduced-motion` desactiva.
   - Si Motion renombró tokens de `globals.css`, `alojamientos.module.css` sigue usando `--dur-base` y `--ease-out`.
5. **Opcional:** envolver las fichas del directorio en `Reveal` (`components/motion`) para alinearlas con la iteración 2 de Motion.
6. **Al terminar,** retirar el worktree: `git worktree remove ../AI4Devs-alojamientos`. La rama se conserva.
