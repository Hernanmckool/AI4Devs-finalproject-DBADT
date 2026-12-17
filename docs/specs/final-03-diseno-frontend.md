# SPEC-EF-03 — Sistema de diseño del frontend

> **Estado:** **implementada en F2** (2026-12-17): rutas de §5, `SiteFooter`, home editorial, `/alojamientos` y formulario rediseñado; criterios §6 verificados con `design.spec.ts` y la tabla de contraste de [`evidence/f2`](../delivery/evidence/f2/README.md). Historial: spec de F1. En F4 (2026-12-17) se implementaron los tokens (§2), las fuentes locales y los componentes base que usa el catálogo (`SiteHeader`, `ButtonLink`, `Notice`, `EmptyState`, `Pagination`, `Photo` y `PhotoPlaceholder`); `Button`, `Field` y `StatusBadge` llegan con F7. En F1 solo se definen los tokens y los componentes base. F3–F7 los usan para las pantallas nuevas; el rediseño completo de todas las pantallas se hace en **F2**, al final (orden aprobado en [SPEC-EF-00 §4](final-00-decisiones.md#4-decisiones-del-responsable-sobre-entrega-y-orden)).
> **Ticket:** [TICKET-008](../delivery/tickets/TICKET-008.md). **Referencias:** [`ux-design.md`](../product/ux-design.md) §8–§11.

## 1. Dirección visual

Estética **editorial turística contemporánea** inspirada en el apodo de la ciudad, "la Ciudad de los Crepúsculos":

- Fotografía protagonista (solo fotos auténticas con crédito, D-EF-07).
- Tipografía sans-serif expresiva en titulares grandes; texto sobrio y legible.
- Composición con rejilla asimétrica, mucho espacio en blanco y metadatos pequeños en versalitas.
- Navegación mínima.
- **Sin** fondos crema predominantes, sin tarjetas genéricas con sombra y sin iconografía turística de catálogo.
- Animaciones sutiles que se desactivan con `prefers-reduced-motion`.

## 2. Tokens

Se definen como variables CSS en `frontend/src/app/globals.css`. Los contrastes se calcularon con la fórmula WCAG 2.x.

### 2.1. Color

| Token | Valor | Uso | Contraste |
|---|---|---|---|
| `--color-bg` | `#FFFFFF` | Fondo principal | — |
| `--color-surface` | `#F3F5F4` | Bandas y superficies secundarias (gris frío, no crema) | — |
| `--color-ink` | `#0E1714` | Texto principal | 18,2:1 sobre `bg`; 16,7:1 sobre `surface` |
| `--color-ink-muted` | `#4A5652` | Texto secundario y metadatos | 7,7:1 sobre `bg`; 7,0:1 sobre `surface` |
| `--color-accent` | `#B83E1C` | Botones primarios, enlaces destacados | 5,6:1 con texto blanco |
| `--color-accent-bright` | `#E2552D` | **Solo decorativo** o texto ≥ 24 px (filetes, numeración grande) | 3,8:1: no apto para texto normal |
| `--color-deep` | `#0F3B36` | Bandas oscuras, cabecera del panel | 12,4:1 con texto blanco |
| `--color-on-deep-accent` | `#FFB59A` | Acento sobre `deep` | 7,3:1 |
| `--color-border` | `#D8DEDB` | Separadores decorativos | No transmite información |
| `--color-control-border` | `#8A9592` | Bordes de campos de formulario | 3,1:1 (WCAG 1.4.11) |
| `--color-focus` | `#1D6FD6` | Anillo de foco | 4,9:1 |
| `--color-danger` | `#B42318` | Errores y "Rechazada" | 6,6:1 |
| `--color-success` | `#1F7A4A` | Éxito y "Confirmada" | 5,3:1 |
| `--color-warning` | `#8A5A00` | "Pendiente" | 5,9:1 |

### 2.2. Tipografía (D-EF-08)

| Token | Valor |
|---|---|
| `--font-display` | Bricolage Grotesque (variable, OFL), `next/font/local`, pesos 600–800 |
| `--font-body` | Inter (variable, OFL), `next/font/local`, pesos 400–600 |
| Escala | `--text-xs` 0,75 rem · `--text-sm` 0,875 · `--text-base` 1 · `--text-lg` 1,25 · `--text-xl` 1,5 · `--text-2xl` 2 · `--text-display` `clamp(2.5rem, 6vw + 1rem, 5.5rem)` |
| Interlineado | Texto 1,6; titulares 1,05; `letter-spacing` −0,02 em en `display` |
| Metadatos | `--text-xs`, mayúsculas, `letter-spacing` 0,08 em |

Los archivos `.woff2` se guardan en `frontend/src/fonts/` con su licencia OFL junto a ellos. Procedencia (F4), documentada en `frontend/src/fonts/README.md`:

- **Inter 4.1:** `InterVariable.woff2` del repositorio oficial `rsms/inter` (etiqueta `v4.1`).
- **Bricolage Grotesque:** el repositorio oficial (`ateliertriay/bricolage`) publica solo TTF y está preparado para Google Fonts, su canal de distribución. El WOFF2 variable (subconjunto latino, suficiente para el español) se tomó de Google Fonts sin modificarlo. La OFL del proyecto no declara nombres reservados.

### 2.3. Espacio, forma y movimiento

| Token | Valor |
|---|---|
| Espaciado | `--space-1` 0,25 rem … `--space-12` 6 rem (escala 4 px) |
| Contenedor | `--container` 1280 px; `--container-text` 68 ch |
| Radios | `--radius-sm` 4 px (campos), `--radius-md` 8 px (botones), `--radius-lg` 16 px (imágenes) |
| Sombras | Ninguna por defecto; elevación solo con superficie y borde |
| Movimiento | `--ease-out` `cubic-bezier(.2,.8,.2,1)`; `--dur-fast` 150 ms; `--dur-base` 250 ms. Con `prefers-reduced-motion: reduce` se anulan transiciones y animaciones |
| Puntos de corte | 640 px, 960 px y 1280 px. Diseño primero para móvil; sin scroll horizontal a 360 px |

## 3. Componentes base

Con CSS Modules (incluidos en Next.js). **Sin Tailwind ni librerías de UI ni de animación.** Ubicación: `frontend/src/components/ui/`.

| Componente | Responsabilidad | Accesibilidad |
|---|---|---|
| `Button` / `ButtonLink` | Variantes `primary`, `secondary` y `ghost`; estado `disabled` y "en curso" | Foco visible; `aria-busy` al enviar |
| `Field` | Etiqueta, control, ayuda y error | `label` asociado, `aria-invalid`, `aria-describedby` (patrón actual de `BookingForm`) |
| `Notice` | Variantes `info`, `success` y `error` | `role="status"` o `role="alert"` según el caso |
| `StatusBadge` | `PENDING`, `CONFIRMED`, `REJECTED` con texto en español e icono | No depende solo del color (ux-design §8) |
| `Pagination` | Anterior, siguiente y página actual | `nav` con `aria-label`; `aria-current="page"` |
| `EmptyState` | Mensaje y acción opcional | Texto informativo, no error |
| `Photo` | `next/image` con `alt`, proporción fija y crédito (autor · licencia · enlace) | `figure` y `figcaption` |
| `SiteHeader`, `SiteFooter` | Marca y navegación mínima (Atractivos, Alojamientos); "Administración" solo en el pie | Enlace "Saltar al contenido" |

Componentes de pantalla que se crearán en F2 sobre esta base: `Hero`, `SearchBar`, `CategoryChips`, `AttractionTile`, `AccommodationRow` y la tabla del panel.

## 4. Reglas de reutilización

- Se conservan `services/api.ts` (separación servidor y navegador, D-E2-03), `types/api.ts` y **toda la lógica** de `BookingForm`: etiquetas, `data-testid`, ARIA y el bloqueo del envío hasta la hidratación. El E2E depende de ellos.
- Las reglas de negocio no se duplican en el frontend: la API valida y la UI muestra sus errores.
- Las pantallas nuevas de F4 y F7 usan los tokens y componentes base desde el principio, para no rehacerlas en F2.

## 5. Rutas

| Ruta | Hasta F2 | Desde F2 (D-EF-09) |
|---|---|---|
| `/` | Listado de alojamientos actual | Home editorial: hero con foto auténtica y crédito, buscador que lleva a `/atractivos?q=`, categorías, atractivos destacados (de la API) y banda hacia alojamientos |
| `/atractivos` | Creada en F4 | Rediseñada |
| `/alojamientos` | — | Listado de alojamientos (se mueve desde `/`); sin fotos, porque el contrato no las incluye y no se usan imágenes ilustrativas como reales |
| `/alojamientos/[id]/solicitar` | Actual | Rediseñada sin cambiar la lógica |
| `/admin/login`, `/admin/solicitudes` | Creadas en F7 | Rediseñadas |

## 6. Criterios de aceptación de F2

| ID | Criterio | Verificación |
|---|---|---|
| EF3-AC01 | Todos los E2E existentes siguen en verde; en `booking-request.spec.ts` solo cambia la URL de entrada | Playwright |
| EF3-AC02 | Uso completo con teclado y foco visible en todos los elementos interactivos | Revisión manual documentada |
| EF3-AC03 | Contraste AA en texto y 3:1 en controles, según la tabla §2.1 | Tabla y revisión |
| EF3-AC04 | Sin scroll horizontal a 360, 768 y 1280 px | Capturas de Playwright en tres tamaños |
| EF3-AC05 | Con `prefers-reduced-motion: reduce` no hay animaciones | Playwright (`reducedMotion: "reduce"`) |
| EF3-AC06 | Toda foto tiene `alt` y crédito visible; no hay imágenes ilustrativas presentadas como reales | Revisión |
| EF3-AC07 | El build no descarga recursos de internet (fuentes locales) | `npm run build` sin red |

## 7. Fuera de alcance

Elementos 3D, vídeo de fondo, mapa, modo oscuro, internacionalización, librerías de componentes y referencias de Stitch incorporadas como código (solo se usan como referencia visual si el responsable las aporta).
