# SPEC-EF-04 — Directorio de alojamientos reales

> **Estado:** aprobada por el responsable del proyecto el 2026-12-18 (decisiones en §2; registro en [`prompts.md`](../../prompts.md) §11). **Implementada y certificada** el 2026-12-18: evidencia en [`docs/delivery/evidence/ef4`](../delivery/evidence/ef4/README.md) y fuentes en [`docs/data/accommodations-sources.md`](../data/accommodations-sources.md).
> **Rama:** desarrollada en `feature/alojamientos-reales`, creada desde `959782f`, que se conserva como respaldo local. **Integrada en `final-project-hppy` el 2026-12-18** con un único commit squash, sin traer su historial: el commit `9285226` de esa rama contenía dos nombres de anfitriones en una evidencia (ver [`integracion`](../delivery/evidence/integracion/README.md)). **Publicables tras la revisión de calidad (D-EF-25): 3.** Los otros 4 que antes figuraban como verificados quedan pendientes.
> **Relación con otras specs:**
> - Amplía [SPEC-E2-01](entrega-2-solicitud-alojamiento.md) (HU-002) y [SPEC-EF-00](final-00-decisiones.md) (D-EF-06).
> - Sigue el sistema visual de [SPEC-EF-03](final-03-diseno-frontend.md).

## 1. Objetivo

Hoy `/alojamientos` solo muestra tres alojamientos ficticios. Esta spec añade un **directorio de establecimientos reales de Barquisimeto y Cabudare**. Solo entra lo que esté **verificado en una fuente oficial actual**. El flujo de reservas no cambia de comportamiento.

La prioridad es la confianza, no la cantidad.

- Un establecimiento sin fuente oficial verificable **no se publica**.
- Ningún establecimiento real recibe solicitudes de reserva sin una **autorización expresa documentada**.

## 2. Decisiones aprobadas

| ID | Decisión |
|---|---|
| D-EF-17 | **Dos modalidades** por alojamiento: **`DIRECTORIO`** (ficha informativa con enlace oficial, sin solicitudes) y **`SOLICITUD_HABILITADA`** (admite solicitudes). Los datos demo quedan en `SOLICITUD_HABILITADA` y su comportamiento no cambia. |
| D-EF-18 | **Candidatos separados de los publicados:** la tabla `accommodation_candidates` es la cola de investigación. Ninguna operación de la API la lee. Un candidato solo llega a `accommodations` mediante **promoción explícita**. |
| D-EF-19 | **Las referencias de Airbnb, Booking y plataformas similares quedan excluidas.** El importador las rechaza aunque aparezcan en el CSV. No se copian títulos, imágenes, reseñas, descripciones ni datos personales de anfitriones. |
| D-EF-20 | **Verificación con fuente primaria:** se acepta como fuente el sitio web propio del establecimiento o de su cadena. **Vigencia máxima: 12 meses**; pasado ese plazo, la ficha deja de mostrarse hasta reverificarla. |
| D-EF-21 | **Datos demo:** conservan nombres y UUID. Se marcan con `is_demo = true` y la interfaz los etiqueta como "Demostración". |
| D-EF-22 | **Regla de reservas:** `POST /booking-requests` acepta un alojamiento solo si está activo y en `SOLICITUD_HABILITADA`. Un alojamiento real necesita además una verificación vigente. La base impide registrar un alojamiento real en `SOLICITUD_HABILITADA` sin una referencia de autorización. |
| D-EF-23 | **Deduplicación segura:** la clave normalizada (nombre + localidad) solo sirve para que la importación sea idempotente. **No es prueba de identidad.** Los nombres parecidos se marcan para revisión humana y nunca se fusionan solos. |
| D-EF-25 | **Revisión de calidad (2026-12-18):** una fecha de modificación del sitio **no prueba** que el establecimiento funcione. Para `VERIFICADO` se exige además una publicación independiente, reciente y legible que lo muestre operando (§6, criterio 5). Lo que deja de cumplirlo se retira del directorio, sin borrar su candidato ni su motivo (§9). Migración `000005`, aditiva. |
| D-EF-24 | **Datos mínimos:** se publican nombre, tipo, localidad, zona aproximada (si la fuente oficial la indica), enlace oficial y fecha y método de verificación. No se publican precios, disponibilidad, servicios, fotos, descripciones copiadas, teléfonos ni direcciones exactas de particulares. |

## 3. Modelo de datos (migración `000004`, aditiva)

### 3.1. `accommodations`: columnas nuevas

| Columna | Tipo | Regla |
|---|---|---|
| `slug` | `VARCHAR(120) UNIQUE` | Identificador estable de la promoción (idempotencia). Obligatorio en los reales |
| `listing_mode` | `VARCHAR(25) NOT NULL DEFAULT 'SOLICITUD_HABILITADA'` | `DIRECTORIO` \| `SOLICITUD_HABILITADA` |
| `is_demo` | `BOOLEAN NOT NULL DEFAULT FALSE` | `TRUE` solo en los datos sintéticos |
| `locality` | `VARCHAR(80)` | Por ejemplo, `Barquisimeto` o `Cabudare` |
| `zone` | `VARCHAR(120)` | Zona aproximada tal como la publica la fuente oficial; puede ser `NULL` |
| `official_url` | `VARCHAR(500)` | Sitio oficial, siempre `https://` |
| `source_url` | `VARCHAR(500)` | Página en la que se verificó |
| `verified_at` | `DATE` | Fecha de la verificación |
| `verification_method` | `VARCHAR(30)` | `SITIO_OFICIAL` \| `CONTACTO_DIRECTO` |
| `booking_authorization_ref` | `VARCHAR(200)` | Referencia de la autorización escrita del establecimiento. No se expone en la API |

**Tipos:** se amplían con `APARTAHOTEL` y `ALQUILER_TEMPORAL`, sin quitar ninguno de los actuales.

**Restricciones:**

| ID | Regla |
|---|---|
| DC-20 | `listing_mode IN ('DIRECTORIO','SOLICITUD_HABILITADA')` |
| DC-21 | Un alojamiento `DIRECTORIO` tiene `official_url`. |
| DC-22 | Un alojamiento real (`NOT is_demo`) tiene `slug`, `official_url`, `source_url`, `verified_at` y `verification_method`. |
| DC-23 | Un alojamiento real en `SOLICITUD_HABILITADA` tiene `booking_authorization_ref` (D-EF-22). |
| DC-24 | `official_url` y `source_url` empiezan por `https://` o `http://`. |

### 3.2. `accommodation_candidates` (nueva)

| Columna | Regla |
|---|---|
| `id` | UUID |
| `dedupe_key` | `UNIQUE`. Tipo, nombre normalizado y localidad normalizada (§5.1) |
| `name`, `accommodation_type`, `locality`, `zone` | Valores del CSV ya validados. El tipo usa el mismo dominio que `accommodations` |
| `source_url`, `source_kind`, `source_notes` | Procedencia declarada en el CSV. `source_kind` es uno de `DIRECTORIO_HISTORICO`, `DIRECTORIO_PUBLICO`, `AGREGADOR`, `PRENSA`, `SITIO_OFICIAL`, `RED_SOCIAL`, `SIN_FUENTE` u `OTRO` |
| `status` | `CANDIDATO` \| `EN_REVISION` \| `VERIFICADO` \| `PENDIENTE` \| `DESCARTADO` \| `PROMOVIDO` |
| `collision_note` | Coincidencias posibles detectadas (§5.2). `NULL` si no hay |
| `collision_resolution` | Decisión humana sobre la coincidencia. Si hay `collision_note`, es obligatoria para promover |
| `official_url`, `verification_url`, `verified_at`, `verification_method`, `verified_zone`, `evidence`, `review_note`, `reviewed_at` | Resultado de la revisión. `verified_zone` es la zona que publica la fuente oficial; la zona del CSV nunca se publica |
| `accommodation_id` | FK a `accommodations`, una vez promovido |
| `import_batch` | Identificador del lote de importación (reversión §9) |
| `created_at`, `updated_at` | Auditoría básica |

Un candidato `VERIFICADO` o `PROMOVIDO` exige `official_url`, `verified_at`, `verification_method` y `evidence` (DC-25).

**Migración `000005` (D-EF-25), aditiva:** añade `operation_url` (https) y `operation_date`, la publicación independiente que muestra que el establecimiento opera. Un candidato `VERIFICADO` o `PROMOVIDO` los exige (DC-26). La restricción se crea `NOT VALID` para poder aplicarse sobre una base que ya tenga candidatos de `000004`; tras el siguiente `review` se puede validar con `ALTER TABLE … VALIDATE CONSTRAINT accommodation_candidates_operation_chk`.

## 4. Contrato

### 4.1. `GET /api/v1/accommodations`

Devuelve los alojamientos **activos** que cumplen al menos una de estas condiciones:

- son demo;
- su verificación tiene **12 meses o menos** (D-EF-20).

Los candidatos nunca aparecen.

`AccommodationSummary` conserva los cinco campos actuales y añade:

| Campo | Tipo |
|---|---|
| `listing_mode` | `DIRECTORIO` \| `SOLICITUD_HABILITADA` |
| `is_demo` | boolean |
| `locality`, `zone` | string \| null |
| `official_url` | string (uri) \| null |
| `verified_at` | string (date) \| null |
| `verification_method` | `SITIO_OFICIAL` \| `CONTACTO_DIRECTO` \| null |

No se exponen `slug`, `booking_authorization_ref`, `contact`, coordenadas ni `is_active`.

**Filtros opcionales**, que se combinan con Y:

| Parámetro | Valores |
|---|---|
| `type` | Un tipo del enum |
| `locality` | Coincidencia exacta, sin distinguir mayúsculas |
| `listing_mode` | Una de las dos modalidades |

- Un valor fuera de enum en `type` o `listing_mode` → `400 VALIDATION_ERROR`.
- Una localidad sin resultados → `200` con `data: []` (igual que D-EF-03).

Orden: `name, id`.

### 4.2. `POST /api/v1/booking-requests`

La comprobación atómica de D-E2-07 pasa a ser la siguiente:

```sql
WHERE a.id = $1 AND a.is_active
  AND a.listing_mode = 'SOLICITUD_HABILITADA'
  AND (a.is_demo OR a.verified_at >= CURRENT_DATE - INTERVAL '12 months')
```

Un alojamiento `DIRECTORIO` responde el mismo **`404 SERVICE_NOT_AVAILABLE`** que uno inexistente o inactivo, y no se crea ninguna fila. No aparecen códigos de error nuevos.

### 4.3. Frontend

**`/alojamientos`** tiene dos secciones y filtros.

1. **"Solicita tu reserva"**, con los alojamientos en `SOLICITUD_HABILITADA`:
   - Conserva la lista accesible "Alojamientos disponibles" y el botón "Solicitar reserva".
   - Los demo llevan la etiqueta **"Demostración"**.
2. **"Directorio verificado"**, con los alojamientos en `DIRECTORIO`:
   - Muestra el tipo y la localidad (y la zona, si existe).
   - Muestra la etiqueta **"Verificado el {fecha} en su sitio oficial"**.
   - Ofrece el enlace **"Sitio oficial"** (`target=_blank`, `rel="noopener noreferrer nofollow"`).
   - **No ofrece botón de reserva.** Una nota indica que la reserva se gestiona directamente con el establecimiento.
3. **Filtros** por tipo y localidad: un formulario `GET` que funciona sin JavaScript y conserva el estado en la URL. Las opciones salen de los datos devueltos.

**`/alojamientos/{id}/solicitar`** responde 404 si el alojamiento no está en `SOLICITUD_HABILITADA`.

## 5. Importación y deduplicación

### 5.1. Clave de idempotencia

Pasos de `normalize(name)`:

1. Pasar a minúsculas.
2. Quitar tildes (NFD, sin marcas diacríticas).
3. Sustituir los signos de puntuación por espacios.
4. Eliminar las palabras de tipo y las de enlace: `hotel`, `posada`, `apartahotel`, `aparta`, `suites`, `suite`, `hostal`, `hosteria`, `la`, `el`, `los`, `las`, `de`, `del`.
5. Colapsar los espacios.

`dedupe_key = tipo + "|" + normalize(name) + "|" + normalize(locality)`. Incluye el tipo para que dos establecimientos distintos con el mismo nombre normalizado no se pisen; por ejemplo, "Posada La Rotaria" y "Aparta Hotel Rotaria" quedan las dos en `rotaria`. Las coincidencias entre tipos las detecta §5.2. Si el nombre queda vacío tras normalizar, la fila se rechaza.

### 5.2. Colisiones (revisión humana)

Se marcan con `collision_note` y `status = EN_REVISION` (si el candidato aún era `CANDIDATO`) en estos casos:

- **Mismo nombre normalizado en otra localidad.**
- **Nombres parecidos:** similitud de Jaccard de tokens ≥ 0,5, o el conjunto de tokens de uno contenido en el del otro. La comparación se hace contra el resto de candidatos y contra **todos** los alojamientos, demo incluidos.
- **Coincidencia de dominio:** misma `official_url` (host) que otro candidato o alojamiento.

La promoción exige `collision_resolution`. La herramienta **nunca** fusiona registros.

### 5.3. Comando `accommodations-directory`

| Subcomando | Qué hace |
|---|---|
| `import -file X.csv` | Valida e inserta o actualiza en `accommodation_candidates` |
| `review -file Y.csv` | Aplica las decisiones de verificación registradas en el archivo versionado |
| `promote` | Copia los `VERIFICADO` a `accommodations` en modo `DIRECTORIO` (`ON CONFLICT (slug)`) |
| `report` | Cuenta los candidatos por estado, y lista las colisiones y las verificaciones a punto de vencer |

**Comportamiento común:**

- **Simulación por defecto:** todo se ejecuta en una transacción que se **revierte**, salvo con `-apply`, y siempre imprime el informe.
- **Sin red:** no descarga nada (D-EF-19: sin scraping).

**Reglas de `import`:**

- **Se rechazan las filas** sin nombre, sin localidad, con tipo desconocido, con URL mal formada o que son anuncios de plataformas de particulares (`airbnb`, `vrbo`, `homeaway`). De estas últimas no se conserva ni el título en el informe (D-EF-19).
- **Se marcan `AGREGADOR`** las URL de plataformas de reservas o reseñas (`booking.com`, `expedia`, `tripadvisor`, `hotels.com`, `trivago`, `kayak`, `despegar`, `trip.com`, `agoda`). El candidato se conserva, pero esa URL nunca sirve como verificación.
- **Se marcan `SIN_FUENTE`** las filas sin URL. Se importan, pero no pueden publicarse.
- **Una clave repetida** dentro del mismo archivo se cuenta como `duplicado_en_archivo` y se ignora.
- **Al reimportar**, solo se actualizan los campos de procedencia, y solo si el estado sigue siendo `CANDIDATO`. **Nunca cambian el estado ni las decisiones humanas.**

**Reglas de `review`:**

- **Para pasar a `VERIFICADO`** hace falta lo siguiente:
  - `official_url` en `https`;
  - `verified_at` con 12 meses o menos y no futura;
  - método;
  - evidencia no vacía.
- Si hay colisión, hace falta además su resolución.
- **`PENDIENTE` y `DESCARTADO`** exigen un motivo.
- **Un candidato `PROMOVIDO` no retrocede.**

**Reglas de `promote`:**

- El `slug` se forma con el tipo, `normalize(name)` y `normalize(locality)` separados por guiones (`hotel-jirahara-barquisimeto`). Si ya pertenece a otro alojamiento, **no se promueve** y se informa.
- `listing_mode` queda en `DIRECTORIO` y `is_active` en `TRUE`.
- `description`, `address` y `contact` quedan en `NULL` (D-EF-24).

### 5.4. Archivos versionados

| Archivo | Contenido |
|---|---|
| `database/data/accommodation-candidates.csv` | Inventario saneado: los 47 candidatos del CSV de investigación sin las 11 filas de Airbnb, más los encontrados durante la verificación |
| `database/data/accommodation-verification.csv` | Una decisión por candidato: estado, URL oficial, fecha, método, evidencia observable y motivo |
| `docs/data/accommodations-sources.md` | Informe legible de la verificación |

## 6. Criterios de verificación y publicación (D-EF-20)

**Un candidato pasa a `VERIFICADO`** si se cumplen las cinco condiciones el día de la comprobación:

1. **Fuente oficial:** el sitio es del propio establecimiento o de su cadena. Lo publica a su nombre: derechos, razón social, RIF o correo de su dominio. Que lo haya desarrollado una agencia web no lo convierte en sitio de terceros, pero un portal que reúne establecimientos ajenos sí lo es. No valen plataformas de reservas, agregadores, directorios ni prensa. Su `robots.txt` permite la consulta.
2. **Identidad:** el sitio nombra el establecimiento y su localidad.
3. **Canal directo:** el sitio ofrece reservas o contacto propios (motor de reservas, formulario, correo o WhatsApp publicados por el propio sitio).
4. **Vigencia:** hay una señal publicada por el propio sitio, de **12 meses o menos**. Vale una de estas dos:
   - **Fecha de modificación de la página.** Puede ser `dateModified` en los datos estructurados, `article:modified_time`, el campo `modified` de la API pública de WordPress o `lastmod` del sitemap.
   - **Formulario o motor de reservas propio** que el sitio sirve con la fecha del día de la comprobación, siempre que ningún contenido fechado de más de 24 meses lo contradiga.

   **El año de copyright del pie de página no cuenta:** muchos sitios lo generan automáticamente, y otros lo dejan sin actualizar aunque modifiquen el contenido.
5. **Operación (D-EF-25):** la vigencia del sitio **no basta**. Hace falta una publicación de un tercero independiente que nombre el establecimiento y su localidad y lo muestre operando: una nota de prensa, una institución o el organizador de un evento celebrado allí. Debe estar fechada dentro de los **12 meses** y poder leerse de primera mano respetando el `robots.txt`. No valen:
   - el propio sitio ni sus redes sociales;
   - plataformas de reservas, reseñas o anuncios, ni siquiera sus reseñas fechadas;
   - directorios sin fecha;
   - una nota que solo aparece en un buscador y cuyo sitio rechaza la consulta.

   El registro guarda la URL y la fecha en `url_operacion` y `fecha_operacion`. El comando rechaza el archivo entero si un `VERIFICADO` no las trae o no cumplen estas reglas.

**Queda `PENDIENTE`, con el motivo,** en cualquiera de estos casos:

- solo hay un directorio histórico, una publicación antigua o una red social que no puede consultarse sin iniciar sesión;
- el sitio oficial no muestra vigencia;
- no hay evidencia independiente de operación que cumpla el criterio 5;
- el sitio no responde o su `robots.txt` no lo permite.

**Queda `DESCARTADO`** si está fuera del ámbito geográfico (Barquisimeto y Cabudare), o si hay evidencia de cierre o de que es otro establecimiento.

**Límite declarado:** la verificación es documental. Confirma que el establecimiento mantiene un canal oficial vigente, **no** que tenga disponibilidad. La interfaz lo dice explícitamente.

## 7. Criterios de aceptación

| ID | Criterio | Prueba |
|---|---|---|
| EF4-AC01 | La migración `000004` es aditiva: `up` → `down` → `up` funciona sobre una base con datos, y los datos demo conservan su UUID y comportamiento | INT `TestMigration000004_Reversible` |
| EF4-AC02 | Importar dos veces el mismo CSV deja los mismos totales y no cambia las decisiones humanas | INT `TestDirectoryImport_Idempotent` |
| EF4-AC03 | Las filas de Airbnb y de otras plataformas excluidas se rechazan y no se guardan | UNIT `TestParseCandidates_*`, INT |
| EF4-AC04 | Los nombres parecidos y los de los datos demo se marcan para revisión; nada se fusiona | UNIT `TestCollisions_*`, INT |
| EF4-AC05 | Solo se promueve un `VERIFICADO` con evidencia completa y colisión resuelta | UNIT `TestValidateDecision_*`, INT |
| EF4-AC06 | `GET /accommodations` no expone candidatos, `slug` ni `booking_authorization_ref`, e incluye los campos nuevos | INT, UNIT del controlador |
| EF4-AC07 | `POST /booking-requests` sobre un alojamiento `DIRECTORIO` → `404` y ninguna fila nueva | INT `TestBooking_DirectoryRejected`, E2E |
| EF4-AC08 | La base rechaza un alojamiento real en `SOLICITUD_HABILITADA` sin autorización, un `DIRECTORIO` sin URL y un real sin verificación | INT `TestDirectoryConstraints` |
| EF4-AC09 | Una verificación de más de 12 meses deja de listarse y no admite solicitudes | INT `TestDirectory_ExpiredVerificationHidden` |
| EF4-AC10 | `/alojamientos` separa "Solicita tu reserva" y "Directorio verificado"; las fichas de directorio tienen enlace oficial y no tienen botón de reserva; los datos demo llevan "Demostración" | E2E `directory.spec.ts` |
| EF4-AC11 | Los filtros por tipo y localidad funcionan sin JavaScript y conservan el estado en la URL | E2E |
| EF4-AC12 | `/alojamientos/{id}/solicitar` de un alojamiento de directorio → 404 | E2E |
| EF4-AC13 | Sin regresiones: todas las pruebas de E2-01, EF-01, EF-02 y EF-03 siguen pasando | Toda la suite |

## 8. Pruebas

- **Unitarias (Go)** en `internal/directory`:
  - normalización;
  - clave de idempotencia;
  - similitud;
  - lectura y validación del CSV (tipos, URL, plataformas excluidas, filas sin nombre);
  - validación de decisiones (vigencia, fecha futura, evidencia, colisión).
- **Controlador:** los campos nuevos, los filtros y el `400` por un valor fuera del enum.
- **Integración (PostgreSQL)** en `tests/integration/directory_test.go`, sobre la base de prueba:
  - recorrido completo `import` → `review` → `promote`;
  - idempotencia;
  - restricciones;
  - regla de reservas;
  - vencimiento.
  - La reversibilidad de la migración se prueba en una base aislada aparte (`<test>_mig_test`) que la prueba crea y elimina.
- **E2E:** `tests/e2e/directory.spec.ts` crea su propio alojamiento de directorio ficticio ("Directorio E2E", `example.com`), lo comprueba en la interfaz y lo borra al terminar. Las pruebas académicas existentes no cambian.

## 9. Reversión

| Necesidad | Acción |
|---|---|
| Ocultar el directorio al instante, sin borrar nada | `UPDATE accommodations SET is_active = FALSE WHERE NOT is_demo;` |
| Deshacer un lote importado | `DELETE FROM accommodation_candidates WHERE import_batch = '<lote>' AND status <> 'PROMOVIDO';` |
| Retirar un publicado que deja de cumplir §6 | Cambiar su decisión a `PENDIENTE` o `DESCARTADO`, con el motivo, y ejecutar `review -apply`. El comando borra la ficha de directorio y desvincula el candidato en la misma transacción; el candidato conserva el motivo. Si vuelve a verificarse, `promote` lo publica de nuevo. Una ficha con solicitudes habilitadas por autorización no se retira por archivo: se rechaza y su baja es manual |
| Despublicar todo lo promovido | Borrar los alojamientos promovidos y devolver sus candidatos a `VERIFICADO`. Los de directorio no pueden tener solicitudes (D-EF-22), así que no hay claves foráneas que lo impidan |
| Revertir la evidencia de operación | `000005.down.sql`. Solo quita dos columnas del registro de candidatos |
| Revertir el esquema | `000004.down.sql`. Antes borra los alojamientos reales que no tengan solicitudes asociadas; si alguno las tiene, **falla y no borra nada** |
| Git | Todo el trabajo está en `feature/alojamientos-reales`. `final-project-hppy` no se toca |

## 10. Fuera de alcance

- Fichas de detalle, fotos, servicios, precios, disponibilidad, mapas y reseñas.
- Un panel administrativo para gestionar candidatos: se usa el comando.
- Habilitar solicitudes para un alojamiento real: requiere una autorización escrita que aún no existe.
- Cualquier descarga automatizada de plataformas de terceros.
