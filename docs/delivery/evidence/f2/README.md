# Evidencias de F2 — Rediseño visual (SPEC-EF-03, TICKET-008)

Capturas reales tomadas con Playwright/Chromium el 2026-12-17 contra `http://localhost:3002`, con la API y PostgreSQL locales. Escritorio a 1280 × 860 y móvil a 390 × 844.

| Archivo (`desktop-` / `movil-`) | Pantalla |
|---|---|
| `01-home`, `01b-home-completo` | Home editorial: hero con la foto auténtica de la Catedral y su crédito (leídos de la API), buscador, temas, destacados y banda de alojamientos |
| `02-atractivos` | Catálogo `/atractivos` (F4) |
| `03-alojamientos` | `/alojamientos` (movido desde `/`, D-EF-09), sin fotos porque el contrato no las incluye |
| `04-solicitud` | Formulario de solicitud |
| `05-solicitud-error` | Error de la API (salida anterior a la entrada) en el aviso y en el campo |
| `06-confirmacion` | Solicitud recibida con referencia y estado `PENDING` |
| `07-admin-login` | Inicio de sesión de administración |
| `08-admin-bandeja` | Bandeja de solicitudes pendientes |

Las solicitudes de las capturas `06` son filas de prueba reales en la base de desarrollo, con correo `captura-f2@example.com`.

## Contraste (EF3-AC03)

Calculado con la fórmula de luminancia relativa de WCAG 2.x:

| Par | Contraste | Mínimo |
|---|---|---|
| Texto del pie `#e6efec` sobre `#0f3b36` | 10.55:1 | 4.5 |
| Nota del pie `#c9d8d3` sobre `#0f3b36` | 8.38:1 | 4.5 |
| Acento del pie `#ffb59a` sobre `#0f3b36` | 7.26:1 | 4.5 |
| Estado Pendiente `#8a5a00` sobre `#fff7e6` | 5.56:1 | 4.5 |
| Estado Confirmada `#1f7a4a` sobre `#e8f5ec` | 4.75:1 | 4.5 |
| Estado Rechazada `#b42318` sobre `#fdecea` | 5.75:1 | 4.5 |
| Final del degradado del título `#e2552d` sobre blanco (texto ≥ 24 px) | 3.77:1 | 3.0 |
| Error de campo `#b42318` sobre blanco | 6.57:1 | 4.5 |
| Texto secundario `#4a5652` sobre `#f3f5f4` | 6.99:1 | 4.5 |
| Borde de control `#8a9592` sobre blanco | 3.09:1 | 3.0 |
| Botón primario blanco sobre `#b83e1c` | 5.61:1 | 4.5 |

## Verificación automática

`design.spec.ts`:

- home y navegación;
- "Administración" solo en el pie;
- sin scroll horizontal en 5 pantallas a 360, 768 y 1280 px (EF3-AC04);
- sin animaciones con `prefers-reduced-motion` (EF3-AC05);
- página 404 propia.

Resultado de `make test-e2e` tras F2: **24 passed, 1 skipped** (E2E-A05).
