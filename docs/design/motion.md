# Guía de movimiento — iteración 1 (Home y Atractivos)

> **Estado:** borrador de la primera iteración, pendiente de revisión visual. Aún no se aplica a Alojamientos, Solicitud ni Administración.
> **Código:** `frontend/src/lib/motion.ts`, las variables `--ease-*` y `--dur-*` de `globals.css` y `frontend/src/components/motion/`.

## 1. Principios

1. **El contenido nunca espera a la animación.** El HTML del servidor llega visible. Sin JavaScript no se oculta nada, y lo que está en pantalla al hidratar no se toca.
2. **Sin secuestro del scroll.** Los efectos ligados al scroll (parallax y apertura de la sección oscura) siguen la posición del usuario: si se detiene, se detienen.
3. **Sin animaciones permanentes ni cargadores artificiales.** Las entradas ocurren una vez. Los efectos de scroll solo responden al scroll.
4. **Solo `transform`, `opacity` y `clip-path`:** propiedades que el navegador compone sin recalcular el diseño. Así el CLS es 0.
5. **`prefers-reduced-motion` lo anula todo:** la regla global de CSS y cada componente de Motion lo comprueban.

## 2. Tokens

| Token | Valor | Uso |
|---|---|---|
| `--ease-out-expo` / `EASE_OUT` | `cubic-bezier(0.16, 1, 0.3, 1)` | Entradas y revelados: arrancan rápido y aterrizan suaves |
| `--ease-in-out` / `EASE_IN_OUT` | `cubic-bezier(0.65, 0, 0.35, 1)` | Telones de fotografía |
| `--dur-fast` / `micro` | 150 ms | Hover y color |
| `--dur-ui` / `ui` | 250 ms | Botones, chips, cabecera |
| `--dur-reveal` / `reveal` | 700 ms | Texto y bloques |
| `--dur-hero` | 1000 ms | Palabras del titular |
| `--dur-photo` / `photo` | 1100 ms (zoom ×1,3) | Telón y zoom de las fotos |
| `REVEAL_DISTANCE` | 24 px | Recorrido vertical de entrada |
| `STAGGER` | 70 ms, máximo 6 escalones | Escalonado entre hermanos |

## 3. Componentes y técnica

| Efecto | Componente | Técnica | Motivo |
|---|---|---|---|
| Titular palabra a palabra | `SplitWords` (servidor) | CSS `@keyframes` | Empieza con la primera pintura, sin esperar a la hidratación |
| Entrada del hero, del catálogo y de las tarjetas visibles | CSS | `@keyframes` con `fill-mode: backwards` | Igual. `backwards` no deja estilos que tapen el hover ni el revelado posterior |
| Revelado al hacer scroll (texto y telón de foto con zoom) | `Reveal` (cliente) | `IntersectionObserver` y `animate` de **`motion/mini`** (Web Animations API) | Animación por tiempo con *easing* propio, de unos 3 kB; borra sus estilos al terminar |
| Parallax de fotos | `Parallax` (cliente) | `useScroll`, `useTransform` y `useMotionValueEvent` de **Motion** | Motion mide e interpola el progreso del scroll; solo se escribe un `transform` |
| Apertura de la sección oscura | `Unfold` (cliente) | `useScroll` de Motion, `clip-path` | Transición claro → oscuro ligada al scroll |
| Cabecera transparente → sólida | `HeaderFrame` (cliente) | `useScroll` y `useMotionValueEvent` | Solo cambia un atributo al cruzar el umbral de 32 px: no hay un render por cada píxel |
| Microinteracciones (botones, flechas, chips, zoom de hover) | CSS | `transition` | No requieren JavaScript |

**Descartado:**

- **GSAP:** no hace falta ninguna línea de tiempo compleja.
- **`LazyMotion` y los componentes `m` de Motion:** se probaron y añadían unos 30 kB para escribir dos estilos. Se sustituyeron por los hooks.
- **View Transitions:** son experimentales en Next 16 y suponen un riesgo para los selectores E2E.

## 4. Responsive

- En móvil, los parallax usan el mismo porcentaje sobre fotos más pequeñas, así que el desplazamiento real es menor.
- El zoom de hover solo se aplica con `(hover: hover)`.
- La sección oscura se abre desde un 4 % de margen lateral.
- El hero usa `100svh`, con un mínimo de 620 px y un máximo de 980 px.

## 5. Accesibilidad

- **Contraste:** el texto del hero va sobre un velo de al menos 60 % de verde noche (`#0a1f1c`), y el crédito de la foto queda por encima del velo.
- **Lectores de pantalla:** los titulares divididos siguen siendo texto normal, con los espacios fuera de las máscaras. Las flechas decorativas llevan `aria-hidden`, así que los nombres accesibles no cambian ("Ver alojamientos").
- **Teclado y anclas:** la cabecera fija es compatible con `scroll-padding-top`.
- **Movimiento reducido:** lo verifica la prueba E2E EF3-AC05. Con la preferencia activada no hay animaciones CSS, transiciones, animaciones Web Animations ni estilos de movimiento en línea en `/`, `/atractivos` ni `/alojamientos`.
