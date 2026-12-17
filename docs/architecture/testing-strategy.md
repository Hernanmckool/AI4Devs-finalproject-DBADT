# Estrategia de pruebas: SDD, TDD y guardrails

> **Prompt de origen:** §2.6, Prompt 1 — Estrategia de testing basada en SDD, TDD y guardrails, en [`prompts.md`](../../prompts.md).
> **Fuente de decisiones aprobadas:** [`README.md`](../../README.md) §2.6; historias en [`docs/user-stories/`](../user-stories/HU001.md).
> **Estado del documento:** estrategia **propuesta**. No existen pruebas, suites, reportes ni mediciones de cobertura. OpenSpec y los guardrails no están configurados.

## 1. Principios

1. La especificación aprobada es la referencia de las pruebas y de la implementación.
2. No se considera válida una prueba que nunca demostró fallar cuando correspondía.
3. Ningún agente altera requisitos aprobados ni rebaja pruebas para obtener un resultado verde.
4. Meta aprobada: **80 % de cobertura del código de servicios de negocio**.
5. Las validaciones automáticas se distinguen de las revisiones que requieren intervención humana (§8).

## 2. SDD con OpenSpec (propuesto)

**Estado:** OpenSpec no está instalado ni ejecutado. Los identificadores de este documento son **provisionales y documentales**, no specs OpenSpec creadas (decisión C7).

```mermaid
flowchart LR
    HU[Criterio de aceptación aprobado] --> REQ[Requisito observable HU-00x-Rxx]
    REQ --> SCN[Escenario WHEN/THEN HU-00x-Sxx]
    SCN --> APR{Aprobación humana HAP-01}
    APR --> TST[Prueba derivada]
    TST --> RED[Evidencia RED]
```

**Conversión propuesta:**

| Paso | Descripción | Resultado |
|---|---|---|
| 1 | Cada criterio de aceptación de HU-001–HU-003 se convierte en un requisito observable | `HU-00x-Rxx` en los archivos de historia |
| 2 | Cada requisito tiene uno o más escenarios Given/When/Then | `HU-00x-Sxx` |
| 3 | Si se adopta OpenSpec, los requisitos aprobados se trasladan a `openspec/specs/` y los cambios a `openspec/changes/` | Specs versionadas |
| 4 | Ninguna spec se considera aprobada sin revisión humana | HAP-01 |

## 3. Proceso TDD: RED → GREEN → REFACTOR

| Fase | Actividad | Responsable | Evidencia exigida |
|---|---|---|---|
| RED | Escribir la prueba desde el escenario aprobado, sin tocar código de producción; ejecutarla y comprobar que falla **por la razón esperada** | Agente de testing | Salida real del fallo |
| GREEN | Implementar lo mínimo para que pase, sin modificar la prueba | Agente implementador | Salida real de la suite en verde |
| REFACTOR | Mejorar el diseño manteniendo la suite en verde | Agente implementador | Suite completa en verde |
| Verificación | Contrastar con la spec y con OpenAPI; ejecutar los guardrails | Automático + revisor | Resultados de GR-03 a GR-10 |
| Revisión | Revisión adversarial y aprobación humana | Revisor + humano | Hallazgos y decisión |

Un fallo por un error de compilación ajeno al requisito no cuenta como RED válido.

## 4. Pirámide de pruebas y herramientas

```mermaid
flowchart TB
    E2E[E2E - Playwright: pocos flujos completos]
    CON[Contrato HTTP - httptest frente a OpenAPI]
    INT[Integración - Go y PostgreSQL de prueba]
    UNIT[Unitarias - Go testing y Vitest con RTL: la base más amplia]
    E2E --- CON
    CON --- INT
    INT --- UNIT
```

| Nivel | Herramienta prevista (README §2.6) | Alcance |
|---|---|---|
| Unitarias de backend | `testing`, `go test` | Services con dobles de repositorio |
| Unitarias de frontend | Vitest + React Testing Library (**no se incorpora en el MVP**, D-EF-10) | Componentes, estados y formularios. En la Entrega Final, los estados de la UI se verifican con Playwright |
| HTTP y contrato | `net/http/httptest` | Controllers: códigos, cuerpos y validación frente al contrato |
| Integración | `go test` con PostgreSQL de prueba aislado | Repositories, restricciones, migraciones y concurrencia |
| E2E | Playwright | Flujos de solicitud y de administración |
| Rendimiento | k6 | Endpoints críticos; sin umbrales asumidos |
| Seguridad de dependencias | `govulncheck` | Backend Go |
| Cobertura | `go test -cover` | Servicios de negocio |

No se incorporan otras herramientas sin aprobación.

## 5. Estrategia por funcionalidad

| Funcionalidad | Unitarias | Integración | Contrato | E2E | Observación |
|---|---|---|---|---|---|
| F01 | Service de atractivos (filtros y paginación); componentes del catálogo | Consulta filtrada sobre PostgreSQL | `GET /api/v1/attractions` | Exploración y filtro | Contrato aprobado |
| F02 | Por derivar | Por derivar | Sin contrato | — | A10 |
| F03 | Por derivar | Por derivar | Sin contrato | — | A10 |
| F04 | Validaciones por tipo de servicio | Inserción y `CHECK` | `POST /api/v1/booking-requests` | Al menos un flujo completo de solicitud (meta aprobada) | Contrato aprobado |
| F05 | Transiciones y autorización | Actualización atómica y concurrencia | `PATCH .../status` | Resolución por `ADMIN` | El listado no tiene contrato (A1) |
| F06 | Por derivar | — | Sin contrato | — | A10 |
| F07 | Por derivar (propiedad, posiciones) | `UNIQUE` de posiciones; atractivos repetidos | Sin contrato | — | A10; las restricciones de datos se prueban en TICKET-003 |

"Por derivar" significa que las pruebas se diseñarán cuando exista una historia o un contrato aprobados. No se inventan aquí.

## 6. Matriz de trazabilidad: requisito → prueba

> **Entrega Final:** la matriz operativa de HU-001 y HU-003 está en [SPEC-EF-01 §8](../specs/final-01-atractivos.md#8-pruebas) y [SPEC-EF-02 §6](../specs/final-02-administracion.md#6-pruebas). Las filas que indican Vitest/RTL se cubren con Playwright (D-EF-10).

Los requisitos se definen en [`HU001.md`](../user-stories/HU001.md), [`HU002.md`](../user-stories/HU002.md) y [`HU003.md`](../user-stories/HU003.md).

| Requisito | Prueba a derivar | Nivel y herramienta |
|---|---|---|
| HU-001-R01 Sin registro (las pruebas de R03, R04 y R06 dependen de A16, requisito previo de HU-001) | La petición sin credenciales devuelve `200` | Contrato (`httptest`), E2E |
| HU-001-R02 Solo activos | Los atractivos inactivos no aparecen | Service (unitaria), integración |
| HU-001-R03 Búsqueda por nombre | `q` devuelve coincidencias | Service, integración |
| HU-001-R04 Filtro por categoría | `category` devuelve solo esa categoría | Service, integración, E2E |
| HU-001-R05 Datos mostrados | Tarjeta con nombre, descripción, ubicación e imágenes en orden | Vitest/RTL |
| HU-001-R06 Paginación | `page` y `limit` respetados; `limit` fuera de rango devuelve `400` | Contrato, integración |
| HU-001-R07 Sin coincidencias | `data` vacío y estado vacío en la interfaz, sin error | Contrato, Vitest/RTL |
| HU-002-R01 Sin registro | `POST` sin credenciales devuelve `201` | Contrato |
| HU-002-R02 Servicio activo | Servicio inactivo o inexistente devuelve `404` y no persiste | Service, integración |
| HU-002-R03 Campos requeridos | Falta de nombre, correo, fecha o personas devuelve `400` | Contrato, Service |
| HU-002-R04 Opcionales | Sin teléfono ni observaciones devuelve `201` | Contrato |
| HU-002-R05 Fechas de alojamiento | Salida menor o igual que la entrada devuelve `400` y no persiste | Service, integración (`CHECK`) |
| HU-002-R06 Fecha de tour | Tour con `end_date` devuelve `400` | Service, contrato |
| HU-002-R07 Mensajes de validación | La interfaz muestra un error por campo | Vitest/RTL |
| HU-002-R08 Estado `PENDING` | La fila persistida queda en `PENDING` | Integración |
| HU-002-R09 Referencia | La respuesta incluye `id` | Contrato, E2E |
| HU-002-R10 Sin pago ni disponibilidad | El mensaje de recepción no afirma confirmación | Vitest/RTL, E2E |
| HU-003-R01 Sesión requerida | Sin credenciales devuelve `401` | Contrato |
| HU-003-R02 Solo `ADMIN` | `TOURIST` recibe `403` | Service, contrato |
| HU-003-R03, R04, R05 Consulta, filtros y detalle | **Sin contrato (A1)**; no se derivan pruebas de API | — |
| HU-003-R06 Nuevas en `PENDING` | Cubierto por HU-002-R08 | Integración |
| HU-003-R07 Transiciones válidas | `PENDING` pasa a `CONFIRMED` o `REJECTED` con `200` | Service, integración |
| HU-003-R08 Estados finales | Cambiar una solicitud resuelta devuelve `409` sin modificarla | Service, integración |
| HU-003-R09 Concurrencia | Dos resoluciones simultáneas: una `200` y otra `409` | Integración con PostgreSQL |
| HU-003-R10 Errores sin efectos | Tras `400`, `403`, `404` o `409` el estado no cambia | Integración |

## 7. Escenarios críticos

| Área | Escenario | Por qué es crítico |
|---|---|---|
| Solicitudes | Alojamiento y tour a la vez, o ninguno | Integridad del modelo (`CHECK`) |
| Solicitudes | Servicio desactivado entre la consulta y la inserción | Condición de carrera ([`data-model.md`](../data/data-model.md#71-solicitudes-de-reserva)) |
| Solicitudes | Fechas límite: salida igual a la entrada | Borde de RN-14 |
| Autorización | `TOURIST` y anónimo frente al `PATCH` | Elevación de privilegios |
| Autorización | Credencial expirada o manipulada | Depende de A5; diseño pendiente |
| Concurrencia | Dos `ADMIN` resuelven la misma solicitud | RN-33 |
| Transiciones | `CONFIRMED → REJECTED`, `REJECTED → CONFIRMED`, `PENDING → PENDING` | RN-31 y RN-32 |
| Transiciones | Estado inexistente en el cuerpo (`"CANCELLED"`) | Validación de enumeración (`400`) |
| Recorridos | Posición duplicada frente a atractivo repetido | RN-41 y RN-42 |

## 8. Validaciones automáticas frente a revisiones humanas

| Verificación | Tipo |
|---|---|
| Pruebas, compilación, lint y cobertura | Automática (GR-03, GR-04, GR-08) |
| Lint del contrato OpenAPI | Automática (GR-05) |
| Vulnerabilidades de Go | Automática (GR-09) |
| Evidencia RED válida | Humana, con evidencia (GR-02) |
| Adecuación de la spec a la historia | Humana (HAP-01) |
| Justificación de cambios en pruebas | Humana (HAP-02) |
| Hallazgos de la revisión adversarial | Humana (GR-11) |
| Accesibilidad y responsive | Mixta: pruebas E2E más revisión humana; no se declara conformidad WCAG |

Catálogo completo de guardrails: [`sdd-harness.md`](../ai/sdd-harness.md#7-catálogo-de-guardrails).

## 9. Criterios de calidad para aprobar una entrega con código

1. Todos los requisitos de las historias incluidas tienen pruebas trazables (§6).
2. Hay evidencia RED de cada regla nueva.
3. La suite unitaria y la de integración están en verde en un entorno aislado.
4. Cobertura de servicios de negocio igual o mayor al 80 %, medida con `go test -cover`.
5. El contrato OpenAPI pasa el lint y coincide con las rutas implementadas.
6. `govulncheck` no informa vulnerabilidades sin tratar.
7. Al menos un flujo E2E completo de solicitud de reserva.
8. Los hallazgos adversariales están resueltos o justificados, y existe aprobación humana.

**Estado en la Entrega Final (F8, 2026-12-17)** — resultados en [`docs/delivery/final/resultados/`](../delivery/final/resultados/):

| Criterio | Estado |
|---|---|
| 1 | Cumplido |
| 2 | **No cumplido.** Pruebas y código se escribieron juntos, sin evidencia RED por regla. La mutación de INT-S03/S04 muestra que detectan la carrera |
| 3 | Cumplido |
| 4 | Cumplido: 90,8 % con `-coverpkg=./internal/services/` |
| 5 | Cumplido: lint válido; las 7 operaciones implementadas |
| 6 | Cumplido: sin vulnerabilidades, con `toolchain go1.26.12` |
| 7 | Cumplido |
| 8 | Sin revisión adversarial independiente. La aprobación humana de las fases F4–F8 queda pendiente antes de publicar |

## 10. Decisiones pendientes

| Decisión | Referencia |
|---|---|
| Adopción de OpenSpec | [`sdd-harness.md`](../ai/sdd-harness.md#10-decisiones-pendientes) |
| Pruebas de F02, F03, F06 y F07 | A10 |
| Contrato del listado de HU-003 | A1 |
| Pruebas de autenticación | A5 |
| Umbrales de rendimiento | Sin línea base; no se asumen |
| Ubicación de las pruebas del frontend | [`repository-structure.md`](repository-structure.md#4-convenciones-de-pruebas-readme-23) |

## Anexo: E2E del catálogo con la API caída (E2E-A05, F4)

El estado de error del catálogo se prueba sin detener ningún servicio compartido. Se levanta una **segunda instancia** de Next.js con el mismo build, en un puerto libre, y con `API_URL` apuntando a un puerto cerrado. La instancia principal y la API siguen funcionando.

```bash
# Con el build hecho (make web-prod o npm run build con .env cargado):
cd frontend && API_URL=http://127.0.0.1:9 npx next start -p 3004 &
# Desde tests/e2e, con .env cargado:
E2E_API_DOWN_URL=http://localhost:3004 npx playwright test attractions.spec.ts
```

Si no se define `E2E_API_DOWN_URL`, la prueba se omite y Playwright la informa como *skipped*: no se da por superada. El puerto 3004 es un ejemplo; antes de usarlo hay que comprobar que esté libre (`lsof -iTCP:3004 -sTCP:LISTEN`).

**Las *rewrites* de Next.js se fijan al compilar.** El build debe hacerse con `.env` cargado, como hace `make web-prod`. En F4, un build sin `.env` dejó el proxy apuntando al valor por defecto de entonces (`http://localhost:8080`), que en el equipo de desarrollo era la API de otro proyecto.

**Salvaguardas desde F4:**

| Punto | Comportamiento |
|---|---|
| `frontend/next.config.ts`, `services/api.ts` | `API_URL` obligatoria, sin valor por defecto; el build y el servidor se detienen con un mensaje claro |
| `tests/e2e/playwright.config.ts` | Exige `WEB_URL` o `WEB_PORT` |
| `tests/e2e/global-setup.ts` | Antes de cualquier test, y solo leyendo, comprueba que `GET /api/v1/categories` del frontend responde con las categorías de este proyecto y que `DATABASE_URL` tiene las tablas `booking_requests` y `attraction_images`. Si algo no cuadra, no se ejecuta ningún test |
| `Makefile` | `api`, `web`, `web-prod` y `test-e2e` exigen sus variables (sin `WEB_PORT ?= 3000`) |

**Inventario E2E (F2):** 25 tests en 4 archivos.

| Ejecución | Pasan | Omitidas |
|---|---|---|
| `make test-e2e` | 24: 3 de reservas, 9 del catálogo (E2E-A01 a A04, A06, A07 en 3 anchos y A08), 5 de administración (E2E-ADM01 a ADM05 y la cookie inválida) y 7 de diseño (home, pie, EF3-AC04 en 3 anchos, EF3-AC05 y 404) | 1: E2E-A05, que necesita `E2E_API_DOWN_URL` |
| `make test-e2e E2E_API_DOWN_URL=http://localhost:3004` (con la segunda instancia en marcha) | 25 | 0 |

`admin.spec.ts` crea su propio `ADMIN` con `go run ./cmd/create-admin` (contraseña aleatoria por ejecución) y tres solicitudes en una fecha única de 2033; al terminar borra ambos. Necesita Go en el `PATH`.
