# SPEC-EF-01 — Catálogo de atractivos (HU-001)

> **Estado:** aprobada en F1; **implementada en F3** (2026-12-14, revisada y commiteada) y en el frontend en F4; verificada en F8. Decisiones en [SPEC-EF-00](final-00-decisiones.md).
> **Historia:** [HU-001](../user-stories/HU001.md) · **Tickets:** [TICKET-004](../delivery/tickets/TICKET-004.md) (backend), [TICKET-001](../delivery/tickets/TICKET-001.md) (frontend), [TICKET-003](../delivery/tickets/TICKET-003.md) (datos) · **Fases:** F3 (backend y datos), F4 (frontend).

## 1. Flujo cubierto

1. Un visitante sin sesión abre `/atractivos`.
2. Ve los atractivos activos, ordenados por nombre, con nombre, descripción, ubicación, categorías y la foto disponible con su crédito.
3. Busca por nombre, filtra por una categoría o combina ambas cosas. La URL refleja la consulta (`/atractivos?q=…&category=…&page=…`) y se puede compartir.
4. Recorre las páginas de resultados.
5. Si no hay coincidencias, ve un mensaje informativo y una forma de limpiar los filtros.

## 2. Criterios verificables

| ID | Criterio | HU-001 | Prueba |
|---|---|---|---|
| EF1-AC01 | `GET /attractions` responde sin autenticación | R01 | INT-A01, E2E-A01 |
| EF1-AC02 | Solo devuelve atractivos con `is_active = true` | R02 | INT-A02, E2E-A01 |
| EF1-AC03 | `q` filtra por coincidencia parcial en el nombre, sin distinguir mayúsculas; `%` y `_` se tratan como texto | R03 | INT-A03, INT-A04, E2E-A03 |
| EF1-AC04 | `category=<slug>` filtra por categoría; un atractivo con varias categorías aparece una sola vez | R04 | INT-A05, INT-A06, E2E-A02 |
| EF1-AC05 | `q` y `category` combinados aplican ambos filtros (Y) | R03, R04 | INT-A07 |
| EF1-AC06 | Cada elemento incluye `id`, `name`, `description`, `location`, `latitude`, `longitude`, `categories` (por nombre) e `images` (principal primero, luego `display_order`); sin imágenes, `images: []` | R05 | INT-A08, INT-A09 |
| EF1-AC07 | Paginación con `page` (≥ 1, por defecto 1) y `limit` (1–100, por defecto 20); `pagination.total` y `total_pages` correctos; orden estable `name, id` | R06 | INT-A10, E2E-A04 |
| EF1-AC08 | Sin coincidencias, página fuera de rango o categoría inexistente → `200` con `data: []`; la UI muestra un estado vacío sin error técnico | R07 | INT-A11, E2E-A03 |
| EF1-AC09 | `page` < 1, `limit` fuera de 1–100, valores no enteros o `q` de más de 100 caracteres → `400 VALIDATION_ERROR` con `details` por campo | Validaciones | UNIT-A01 |
| EF1-AC10 | `GET /categories` devuelve todas las categorías (`name`, `slug`) ordenadas por nombre, sin autenticación | R04 | INT-A12 |
| EF1-AC11 | Si la API falla, la UI muestra un mensaje comprensible sin detalles técnicos | Errores | E2E-A05 |
| EF1-AC12 | Cada imagen del seed tiene `author`, `license` y `source_url`, y la API los devuelve; la UI los muestra junto a la foto (D-EF-07, D-EF-12) | R05 | INT-A08, E2E-A01 |

## 3. Semántica de la consulta (A16)

Aprobada como D-EF-03.

| Parámetro | Regla |
|---|---|
| `q` | Se recortan los espacios. Vacío = sin filtro. Máximo 100 caracteres. Coincidencia parcial en `attractions.name` con `ILIKE '%' \|\| q \|\| '%'`, escapando `\`, `%` y `_`. No ignora tildes (D-EF-16) |
| `category` | `slug` de `categories`. Vacío = sin filtro. Un slug inexistente no es un error: devuelve `data: []` |
| Texto válido | `q` y `category` deben ser UTF-8 válido y sin byte nulo; si no, `400` con «Contiene caracteres no válidos.» en `details` (añadido en la revisión de F3: PostgreSQL rechaza esos textos y la petición acababa en `500`) |
| `page`, `limit` | Enteros. `page` ≥ 1; `limit` entre 1 y 100. Una página posterior a la última devuelve `data: []` con el `total` real |
| Orden | `name ASC, id ASC`, estable entre páginas |
| Combinación | `q` Y `category` |

## 4. Contrato

Fuente canónica: [`openapi.yaml`](../api/openapi.yaml), sincronizado con README §4.

- `GET /api/v1/attractions`: **ya contratado** en la Entrega 1. F1 solo concreta el `400` con los campos posibles en `details`, admite rutas relativas en `image_url` (D-EF-11) y añade `author`, `license` y `source_url` a `AttractionImage` (D-EF-12).
- `GET /api/v1/categories`: **nuevo** (D-EF-04). Respuesta `200 {"data": [{"name": "Histórico", "slug": "historico"}]}`; `500` en error interno.

## 5. Modelo de datos (migración `000002_attractions`)

Se ajusta al diccionario de [`data-model.md`](../data/data-model.md) §3.2–3.5, con los tipos físicos de D-E2-06.

| Tabla | Columnas | Restricciones e índices |
|---|---|---|
| `categories` | `id UUID PK DEFAULT gen_random_uuid()`, `name VARCHAR(100) NOT NULL`, `slug VARCHAR(100) NOT NULL` | DC-03 `UNIQUE (slug)` (IX-02) |
| `attractions` | `id`, `name VARCHAR(200) NOT NULL`, `description TEXT NOT NULL`, `location VARCHAR(300) NOT NULL`, `latitude NUMERIC(9,6)`, `longitude NUMERIC(9,6)`, `is_active BOOLEAN NOT NULL DEFAULT true` | DC-04 rangos de coordenadas. IX-13: índice parcial `(name, id) WHERE is_active` |
| `attraction_categories` | `attraction_id UUID FK`, `category_id UUID FK` | DC-06 PK compuesta; IX-04 índice en `category_id`. FK con `ON DELETE RESTRICT` (A20 sigue abierta para otros casos) |
| `attraction_images` | `id`, `attraction_id UUID NOT NULL FK`, `image_url VARCHAR(500) NOT NULL`, `is_primary BOOLEAN NOT NULL DEFAULT false`, `display_order INTEGER NOT NULL DEFAULT 0`; atribución (D-EF-12): `author VARCHAR(200)`, `license VARCHAR(100)`, `source_url VARCHAR(500)` | DC-07 `display_order >= 0`; DC-08/IX-08 índice único parcial `(attraction_id) WHERE is_primary`; IX-07 `(attraction_id, display_order)` |

La migración `down` elimina las cuatro tablas en orden inverso. `make db-reset` debe funcionar de ida y vuelta.

**Decisiones físicas tomadas en F3:**

- `description` y `location` son `NOT NULL` porque el contrato las declara como texto no nulo; así la base no puede producir una respuesta que lo incumpla.
- IX-13 incluye `id` para cubrir el orden `name, id` de D-EF-03.
- Las FK usan `ON DELETE RESTRICT`. La reversión (`000002_attractions.down.sql`) elimina las cuatro tablas en orden inverso y es destructiva: borra los datos del catálogo.

## 6. Datos (seed) y fuentes

**Categorías** (las de F01 en el PRD): Cultural (`cultural`), Histórico (`historico`), Religioso (`religioso`), Deportivo (`deportivo`), Gastronómico (`gastronomico`), Naturaleza (`naturaleza`) y Entretenimiento (`entretenimiento`).

**Atractivos** (D-EF-06): solo lugares reales de Barquisimeto y alrededores, con contenido verificable.

- Cada atractivo del seed tiene una fila en [`docs/data/attractions-sources.md`](../data/attractions-sources.md) con la fuente de su descripción y, si tiene foto, el archivo, el autor, la licencia y el enlace de origen.
- Las descripciones son breves (1–3 frases), factuales y redactadas por el proyecto, no copiadas.
- `latitude` y `longitude` quedan `NULL`: no se publican coordenadas sin verificar.
- Las fotos (D-EF-07) se guardan en `frontend/public/images/attractions/<slug>.<ext>`, redimensionadas a un ancho máximo de 1600 px. Sin foto válida, el atractivo se registra sin imagen y la UI muestra un estado visual alternativo (sin foto de relleno).
- El responsable valida la lista y las fuentes **antes del commit de F3**.

**Resultado de F3:** 11 atractivos, 7 categorías, 17 asociaciones y 10 fotos ([registro completo](../data/attractions-sources.md)). Huecos asumidos:

- **Gastronómico** queda sin atractivos: no se encontró un lugar verificable y no se inventó uno. El filtro devuelve `[]` (EF1-AC08).
- **Parque Zoológico y Botánico Bararida** no tiene foto con licencia adecuada: `images: []`. La UI (F4) mostrará el estado visual alternativo.
- La búsqueda no ignora tildes (D-EF-16): `q=bolivar` no encuentra «Plaza Bolívar». Es una limitación aceptada.

**Sin datos ficticios en el catálogo:** el seed no incluye atractivos inventados. Los casos de prueba que necesitan un atractivo inactivo o sin imagen los crean las propias pruebas, con el prefijo "Prueba", en la base de prueba (integración) o en una transacción que limpian al terminar (E2E).

## 7. Interfaz (F4)

F4 entrega la pantalla con su diseño definitivo sobre los tokens y componentes de [SPEC-EF-03](final-03-diseno-frontend.md); F2 solo la integra con la home.

**Datos y URL**

- Ruta `/atractivos` (Server Component). Los filtros viven en la URL (`q`, `category`, `page`, `limit`): toda búsqueda se puede compartir y funciona sin JavaScript.
- La página pide `GET /attractions` y `GET /categories` en paralelo y reenvía los parámetros tal como llegan; la API los valida (sin duplicar reglas en la UI, salvo `maxLength=100` en el campo de búsqueda).
- Búsqueda: formulario `GET` (`next/form`) con un campo etiquetado; conserva la categoría y el `limit` y vuelve a la página 1.
- Categorías: enlaces «Todas» + una por categoría (no un `select`), con `aria-current="page"` en la activa; conservan `q` y `limit` y vuelven a la página 1.
- Resumen de resultados con el total (`aria-live="polite"`).

**Resultados**

- Lista (`ul` con `aria-label="Atractivos"`) en rejilla editorial asimétrica: el primero de cada página destaca a ancho completo y el resto alterna anchos y proporciones. Una columna en móvil.
- Cada elemento: número de orden, categorías, nombre (`h2`), ubicación, descripción y foto.
- Foto: `alt` = nombre del atractivo; crédito visible bajo la imagen con autor, licencia enlazada a su texto oficial, enlace «Ver original» a `source_url` y la indicación «Adaptada» cuando el archivo es una copia local modificada (§6). Si falta algún dato de atribución, se omite ese fragmento; nunca se inventa.
- Sin imagen: panel tipográfico con el nombre y el texto «Sin fotografía disponible». No se usa una foto de relleno.

**Estados**

- Carga: `loading.tsx` con un esqueleto de la rejilla y «Cargando atractivos…» para lectores de pantalla.
- Vacío: «No encontramos atractivos que coincidan con tu búsqueda» y «Limpiar filtros». Página fuera de rango: «No hay atractivos en esta página» y «Ir a la primera página».
- `400` (URL manipulada): aviso «Los filtros de la dirección no son válidos» y «Volver al catálogo».
- API no disponible o error inesperado: «No pudimos cargar los atractivos en este momento» y «Reintentar», sin detalles técnicos. `error.tsx` cubre los errores no previstos.

**Navegación y accesibilidad**

- Cabecera con enlace «Saltar al contenido», marca y navegación mínima (Atractivos, Alojamientos). `/` no cambia hasta F2 (D-EF-09).
- Todo se usa con teclado y foco visible; animaciones de entrada discretas, anuladas con `prefers-reduced-motion`.

## 8. Pruebas

| ID | Tipo | Caso |
|---|---|---|
| UNIT-A01 | Unitaria Go (`httptest`) | `page=0`, `limit=0`, `limit=101`, `page=abc`, `q` de 101 caracteres, byte nulo o UTF-8 inválido en `q` o `category` → `400` con `details` |
| INT-A01 | Integración | `GET /attractions` sin cabeceras → `200` |
| INT-A02 | Integración | Un atractivo inactivo de prueba no aparece |
| INT-A03 | Integración | `q` en mayúsculas o minúsculas encuentra el mismo atractivo |
| INT-A04 | Integración | `q=%` no devuelve todo el catálogo |
| INT-A05 | Integración | `category=historico` solo devuelve atractivos de esa categoría |
| INT-A06 | Integración | Un atractivo con dos categorías aparece una vez y lista ambas |
| INT-A07 | Integración | `q` + `category` combinados |
| INT-A08 | Integración | Imágenes ordenadas: principal primero y luego `display_order` |
| INT-A09 | Integración | Atractivo sin imágenes → `images: []` |
| INT-A10 | Integración | Dos páginas con `limit=2` no repiten ni omiten elementos; `total_pages` correcto |
| INT-A11 | Integración | Página fuera de rango y categoría inexistente → `200` con `[]` |
| INT-A12 | Integración | `GET /categories` ordenado por nombre |
| INT-A13 | Integración | Restricciones: segunda imagen principal, `display_order` negativo y coordenadas fuera de rango son rechazadas por PostgreSQL |
| INT-A14 | Integración | Integridad del seed real: todo atractivo tiene categoría, toda foto tiene autor, licencia y origen y su archivo existe en `frontend/public`, y ninguna coordenada se publica |
| E2E-A01 | Playwright | Catálogo con los atractivos del seed; cada foto tiene `alt`, autor, licencia enlazada, «Ver original» y «Adaptada»; el atractivo sin foto muestra el panel alternativo |
| E2E-A02 | Playwright | Filtrar por «Histórico» desde los enlaces de categoría; la URL lo refleja y «Todas» lo quita |
| E2E-A03 | Playwright | Búsqueda con resultado y sin resultados → estado vacío y "Limpiar filtros"; la búsqueda conserva la categoría |
| E2E-A04 | Playwright | Paginación con `?limit=4`: tres páginas sin repetir ni omitir; página fuera de rango → estado vacío |
| E2E-A05 | Playwright | Error de API: una segunda instancia de Next.js del mismo build, en otro puerto libre, con `API_URL` apuntando a un puerto cerrado. Se ejecuta si existe `E2E_API_DOWN_URL`; no detiene ningún servicio |
| E2E-A06 | Playwright | URL manipulada (`?page=0`) → aviso y «Volver al catálogo» |
| E2E-A07 | Playwright | Sin scroll horizontal y créditos visibles a 360, 768 y 1280 px |
| E2E-A08 | Playwright | Teclado: «Saltar al contenido» y foco en los filtros; sin animaciones con `reducedMotion: "reduce"` |

Las pruebas existentes (3 unitarias, 5 de integración y 3 E2E) deben seguir en verde.

## 9. Fuera de este corte

Ficha de detalle del atractivo (no hay `GET /attractions/{id}` en el contrato), mapa, coordenadas, búsqueda sin tildes (D-EF-16), galería con varias fotos (se muestra la principal), administración de contenido.
