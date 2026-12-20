# Descubre Barquisimeto — Agencia Digital de Turismo

## 0. Ficha del proyecto

**0.1. Nombre completo:** Hernan Perez

**0.2. Título del proyecto:** Descubre Barquisimeto — Agencia Digital de Turismo

**0.3. Descripción breve:**

**Descubre Barquisimeto** es una plataforma web de turismo orientada a promover los atractivos culturales, históricos, religiosos, deportivos, gastronómicos y recreativos de Barquisimeto y sus alrededores, en Venezuela. Permite explorar destinos turísticos, consultar alojamientos, descubrir tours y realizar solicitudes de reserva mediante una experiencia digital moderna e interactiva.

El MVP está desarrollado con **Next.js y TypeScript** para el frontend, **Go (Golang) con Chi v5** para el backend y **PostgreSQL** como base de datos, utilizando una arquitectura por capas para facilitar el mantenimiento, las pruebas y la evolución del sistema.

**0.4. URL del proyecto:** https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT

**0.5. URL del repositorio:** https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT

> **Estado del proyecto (Entrega Final, actualizado el 2026-12-18):** MVP ejecutable en local. Cubre las tres historias representativas:
>
> - **HU-001:** catálogo de 11 atractivos reales con fotografías auténticas y su crédito, búsqueda, filtros y paginación, en `/atractivos`.
> - **HU-002:** solicitud de alojamiento sin registro, en `/alojamientos`. La misma página muestra además un **directorio de alojamientos reales verificados** (SPEC-EF-04): Lidotel Barquisimeto, Hotel Trinitarias Suites y Biotel Suites. Solo enlazan a su sitio oficial y **no admiten solicitudes**. Las solicitudes siguen limitadas a los alojamientos de demostración.
> - **HU-003:** panel `ADMIN` con login, bandeja filtrable y confirmación o rechazo atómicos, en `/admin/solicitudes`.
>
> Home y Atractivos usan animaciones con Motion que respetan `prefers-reduced-motion` ([`docs/design/motion.md`](docs/design/motion.md)).
>
> Rama: `final-project-hppy`, publicada en GitHub. **Demo pública:** https://descubre-barquisimeto.vercel.app (Vercel + Neon, solo datos de demostración; ver [`docs/delivery/final/despliegue-vercel.md`](docs/delivery/final/despliegue-vercel.md)). También se ejecuta en local siguiendo §1.4. Funcionalidades, limitaciones, resultados de pruebas y guion de demostración en [`docs/delivery/final/`](docs/delivery/final/README.md). Mapa, recorridos, cuentas de turista y pagos siguen documentados pero fuera del MVP. La documentación de las Entregas 1 y 2 se conserva como base.

### 0.6. Documentación del proyecto

Este README presenta la definición del producto, la arquitectura, el modelo de datos, el contrato REST, las historias de usuario y los tickets representativos. La información de diseño aprobada se distingue de los mecanismos todavía propuestos y de la implementación futura.

| Documento | Contenido |
|---|---|
| [`prompts.md`](prompts.md) | Prompts de diseño y planificación del proyecto. |
| [`docs/README.md`](docs/README.md) | Índice de la documentación técnica y decisiones pendientes. |
| [`docs/product/prd.md`](docs/product/prd.md) | PRD. Flujos de negocio en [`business-flows.md`](docs/product/business-flows.md) y diseño UX en [`ux-design.md`](docs/product/ux-design.md). |
| [`docs/architecture/architecture.md`](docs/architecture/architecture.md) | Arquitectura. ADR en el [índice de decisiones](docs/architecture/decisions/README.md); despliegue, seguridad y pruebas en [`deployment.md`](docs/architecture/deployment.md), [`security.md`](docs/architecture/security.md) y [`testing-strategy.md`](docs/architecture/testing-strategy.md). |
| [`docs/data/data-model.md`](docs/data/data-model.md) | Diccionario completo de las 15 tablas, restricciones e índices. |
| [`docs/api/openapi.yaml`](docs/api/openapi.yaml) | Contrato OpenAPI 3.0.3 canónico. |
| [`docs/user-stories/HU001.md`](docs/user-stories/HU001.md) | Historia HU-001; también [`HU002.md`](docs/user-stories/HU002.md), [`HU003.md`](docs/user-stories/HU003.md) y [`validation-report.md`](docs/user-stories/validation-report.md), con criterios Gherkin y validación. |
| [`docs/delivery/tickets/README.md`](docs/delivery/tickets/README.md) | Índice de tickets; proceso previsto de Pull Requests en [`pr-process.md`](docs/delivery/pull-requests/pr-process.md). |
| [`docs/ai/traceability.md`](docs/ai/traceability.md) | Trazabilidad entre los prompts y los documentos generados. |
| [`docs/specs/entrega-2-solicitud-alojamiento.md`](docs/specs/entrega-2-solicitud-alojamiento.md) | **Entrega 2:** spec del flujo implementado, criterios verificables y decisiones mínimas D-E2-01 a D-E2-10. |
| [`docs/delivery/final/README.md`](docs/delivery/final/README.md) | **Entrega Final:** funcionalidades, limitaciones, resultados de F8, instalación en máquina nueva, guion de demo y uso de IA. |
| [`docs/specs/final-00-decisiones.md`](docs/specs/final-00-decisiones.md) | **Entrega Final:** alcance, decisiones D-EF-01 a D-EF-16 y tickets. Specs hijas: [atractivos](docs/specs/final-01-atractivos.md), [administración](docs/specs/final-02-administracion.md) y [diseño frontend](docs/specs/final-03-diseno-frontend.md). |

## 1. Descripción general del producto

### 1.1. Objetivo

#### Propósito del producto

Desarrollar una plataforma digital de turismo dedicada a Barquisimeto y sus alrededores, que centralice y promueva sus principales atractivos turísticos, culturales, históricos, religiosos, deportivos y gastronómicos. La plataforma permitirá a los visitantes descubrir lugares de interés, explorar opciones de alojamiento, conocer tours y experiencias guiadas, y realizar solicitudes de reserva, ofreciendo un espacio integral para conocer y planificar una visita a la región.

#### Qué valor aporta

Ofrecer a los visitantes una experiencia digital centralizada, intuitiva y accesible para descubrir y organizar actividades turísticas en Barquisimeto, facilitando el acceso a información sobre destinos, alojamientos y experiencias. Al mismo tiempo, brindar mayor visibilidad a los prestadores de servicios turísticos de la región y facilitar la conexión con potenciales clientes.

#### Qué soluciona

Soluciona la dispersión y dificultad de acceso a información turística de Barquisimeto y sus alrededores, donde los visitantes deben consultar múltiples fuentes para conocer destinos, encontrar alojamientos y descubrir actividades. Además, simplifica el proceso de planificación de viajes y solicitudes de reserva, facilitando la conexión entre los turistas y los prestadores de servicios de la región.

#### Para quién

La plataforma está dirigida a turistas nacionales e internacionales, visitantes y residentes interesados en descubrir y disfrutar los atractivos de Barquisimeto y sus alrededores. También está orientada a agencias de turismo, hoteles, posadas, operadores turísticos y prestadores de servicios locales que buscan promocionar sus ofertas, ampliar su alcance y conectar con potenciales clientes.

**Perfiles y necesidades identificadas**

| Perfil | Necesidad principal | Acceso y alcance |
|---|---|---|
| Visitante anónimo | Conocer lugares, alojamientos, tours y solicitar una reserva | Consulta pública; puede enviar solicitudes sin iniciar sesión. |
| Turista registrado (`TOURIST`) | Guardar y recuperar recorridos personalizados | Acceso a las capacidades públicas y a sus propios planes; la autenticación se definirá técnicamente más adelante. |
| Personal de la agencia (`ADMIN`) | Revisar y resolver solicitudes de reserva | Acceso autenticado a funciones administrativas y cambios de estado autorizados. |
| Prestadores turísticos | Dar visibilidad a sus alojamientos y experiencias mediante la agencia | **Beneficiarios indirectos**: no existe un rol ni un portal de autogestión de prestadores aprobado en el MVP. |

**Objetivos de valor (cualitativos, sin métricas inventadas):** reunir información turística dispersa, reducir pasos para conocer y solicitar experiencias y facilitar la gestión interna de las solicitudes. No existe una línea base de visitantes, conversión o reservas; los indicadores cuantitativos se definirán cuando haya datos medibles.

### 1.2. Características y funcionalidades

#### F01 — Exploración de Atractivos Turísticos

- Catálogo con los principales atractivos de Barquisimeto y sus alrededores.
- Clasificación por cultura, historia, religión, deportes, gastronomía, naturaleza y entretenimiento.
- Búsqueda por nombre y filtros por categorías e intereses.
- Fichas con fotografías, descripciones, ubicación e información relevante.
- Navegación para facilitar el descubrimiento de destinos.

#### F02 — Catálogo de Hoteles, Posadas y Alojamientos

- Directorio de hoteles, posadas y otras alternativas de hospedaje.
- Búsqueda y filtros por ubicación, tipo de alojamiento y servicios o características.
- Fichas con fotografías, descripción, ubicación, servicios e información de contacto.
- Información sobre instalaciones, comodidades y características de cada establecimiento.
- Posibilidad de iniciar una solicitud de reserva sin pago en línea ni verificación automática de disponibilidad.

#### F03 — Tours y Experiencias Turísticas

- Catálogo de tours, excursiones y experiencias turísticas de la región.
- Clasificación por categorías culturales, históricas, religiosas, gastronómicas, naturales y de aventura.
- Información sobre itinerario descriptivo, duración, lugares de interés y actividades previstas.
- Fichas con fotografías, punto de encuentro y datos relevantes.
- Búsqueda y filtros por tipo, ubicación y duración.
- Solicitudes de reserva, sin procesar pagos ni consultar disponibilidad en tiempo real en esta etapa.

#### F04 — Solicitudes de Reserva

- Formulario para expresar interés en reservar un alojamiento o tour.
- Registro de fechas, cantidad de personas, datos de contacto y observaciones opcionales.
- Validación de datos obligatorios y coherencia de fechas.
- Confirmación de recepción con número de referencia.
- Estados de solicitud: `PENDING`, `CONFIRMED` y `REJECTED`.
- La confirmación de disponibilidad corresponde a la agencia; no hay pagos en línea ni confirmación automática de reservas.

#### F05 — Gestión de Solicitudes por la Agencia

- Panel administrativo de acceso restringido al personal autorizado.
- Consulta de solicitudes por visitante, servicio, fechas, cantidad de personas y estado.
- Filtros por servicio, estado y fechas.
- Detalle de datos de contacto y observaciones.
- Confirmación o rechazo de solicitudes pendientes.
- Control de acceso y seguimiento del estado de cada solicitud.

#### F06 — Mapa Turístico Interactivo

- Mapa de Barquisimeto y alrededores.
- Marcadores para monumentos, sitios históricos y culturales, espacios deportivos, parques, hoteles y posadas.
- Filtros de visualización por categoría.
- Información contextual de cada ubicación: nombre, fotografía y descripción breve.
- Acceso desde el mapa a la ficha correspondiente del catálogo.
- Interacción mediante zoom y desplazamiento.

#### F07 — Planificador Personalizado de Recorridos

- Creación de itinerarios personales a partir de atractivos del catálogo.
- Organización de visitas por días y orden de recorrido.
- Visualización del nombre, descripción e información relevante de cada lugar.
- Posibilidad de agregar, quitar y reordenar atractivos.
- Resumen del recorrido organizado.
- **Cuenta de turista obligatoria** para guardar y recuperar recorridos en distintos accesos.
- Se permite repetir un atractivo en diferentes posiciones o días.
- No incluye, en esta etapa, generación automática de itinerarios mediante IA ni optimización de rutas.

**Alcance aprobado, secuenciación y dependencias**

Las siete funcionalidades anteriores constituyen el **alcance funcional definido del producto**, pero no implican que todas deban estar desarrolladas en la segunda entrega. Para la documentación académica se seleccionaron **tres historias representativas**: HU-001 (F01), HU-002 (F04) y HU-003 (F05). La prioridad definitiva y la planificación por sprints **no están aprobadas**.

| Capacidad | Dependencia funcional relevante | Estado |
|---|---|---|
| F01 — Atractivos | Datos y categorías de atractivos | **Implementada** (HU-001) |
| F02 — Alojamientos | Fichas y servicios de alojamientos | Listado de activos implementado; fichas y servicios fuera del MVP |
| F03 — Tours | Fichas y descripción textual de itinerarios | Definida; fuera de las 3 HU representativas |
| F04 — Solicitudes | Datos de un alojamiento **o** tour activo; datos de contacto | **Implementada** para alojamientos (HU-002); la API admite tours |
| F05 — Administración | Solicitudes F04 y autorización `ADMIN` | **Implementada** (HU-003) |
| F06 — Mapa | Coordenadas geográficas y fichas del catálogo | Definida; implementación aún pendiente |
| F07 — Recorridos | Atractivos F01 y cuenta del turista para persistirlos | Definida; implementación aún pendiente |

**Límites del MVP:** no se incluye cobro en línea, integración obligatoria con operadores, comprobación automática de disponibilidad, generación de itinerarios con IA ni optimización de rutas. La atención posterior de una solicitud corresponde a la agencia. **Roadmap por versiones y prioridades MoSCoW:** pendiente de validación; no se atribuye una priorización que aún no se decidió.

**Riesgos y supuestos de negocio**

| Riesgo o dependencia | Consecuencia | Tratamiento previsto |
|---|---|---|
| Información turística desactualizada | Consultas con datos incorrectos | Curación editorial y control de contenido por la agencia; frecuencia pendiente. |
| El visitante interpreta `PENDING` como reserva confirmada | Expectativas equivocadas | Mensaje explícito de **recepción de solicitud**, sin garantía de disponibilidad. |
| Falta de definición del mecanismo de autenticación | Bloqueo del acceso a planes guardados y administración | Resolver antes de implementar F05/F07, sin inventar una tecnología. |
| Funcionalidades F01–F07 tratadas como implementación simultánea | Riesgo de alcance excesivo | Ejecutar incrementalmente; la prioridad se decidirá durante el refinamiento. |

**Decisiones pendientes de producto:** priorización del desarrollo, criterios para mantener actualizadas las fichas turísticas y detalles de interacción del panel. En las solicitudes de reserva también siguen pendientes el formato del número de referencia, el comportamiento ante fechas pasadas y el mecanismo de comunicación posterior con el visitante; no se asume ningún mecanismo de notificación. Ninguna de esas decisiones altera las siete capacidades acordadas.

### 1.3. Diseño y experiencia de usuario

**Descubre Barquisimeto** ofrecerá una experiencia web moderna, visual e intuitiva, enfocada en facilitar el descubrimiento de destinos turísticos y la planificación de visitas. El diseño será adaptable a dispositivos móviles, tablets y computadoras, priorizando la navegación sencilla y el contenido visual de la región.

**Experiencia del visitante**

- **Página de inicio:** imágenes destacadas de la región, atractivos recomendados y accesos a alojamientos, tours y experiencias.
- **Exploración turística:** navegación por categorías, búsquedas y filtros para descubrir destinos.
- **Detalle de destinos:** fichas con fotografías, descripciones y ubicaciones.
- **Alojamientos y tours:** catálogos con información para comparar opciones y conocer experiencias disponibles.
- **Solicitud de reserva:** formulario de fechas, personas y contacto, con confirmación de recepción.
- **Mapa y planificador:** exploración geográfica y organización de recorridos personalizados; para guardar recorridos se requiere una cuenta de turista.

**Experiencia de la agencia**

- Panel administrativo de acceso autorizado para consultar, filtrar y gestionar las solicitudes de reserva recibidas.

**Documentación visual**

- Durante el desarrollo se incorporarán capturas de pantalla o video que permitan observar los principales flujos de uso de la plataforma.

**Recorridos funcionales propuestos para el diseño de pantallas**

| Flujo | Recorrido y resultado | Condiciones y excepciones |
|---|---|---|
| Descubrir un atractivo | Inicio/catálogo → búsqueda o filtro → ficha y ubicación | Consulta anónima; sin resultados muestra estado vacío; error de API genera aviso recuperable. |
| Solicitar alojamiento o tour | Catálogo → ficha → formulario → validaciones → confirmación de **recepción** con referencia | Un solo servicio por solicitud; fechas según tipo; respuesta en `PENDING`; no hay pago ni disponibilidad garantizada. |
| Resolver solicitud | Acceso `ADMIN` → consulta de pendientes → detalle → confirmar o rechazar | Solo transición desde `PENDING`; intentos repetidos o simultáneos se rechazan con conflicto. |
| Guardar un recorrido | Catálogo/mapa → selección de atractivos → organización por día y orden → guardar | Requiere cuenta `TOURIST`; sin autenticación solo puede consultarse la información pública. |

**Vistas previstas:** inicio, listados y fichas de atractivos/alojamientos/tours, mapa turístico, formulario de solicitudes, acceso a recorridos personales y área administrativa. Esta organización es una **propuesta de experiencia**, no un diseño visual ya construido ni una definición definitiva del menú.

**Componentes reutilizables sugeridos:** tarjetas de atractivo/alojamiento/tour, controles de búsqueda y filtros, paginación, galería de imágenes, estados de carga/error/vacío, campos de formulario con validación y presentación de marcadores del mapa. Son propuestas de UX a validar durante el diseño; no hay biblioteca de componentes seleccionada.

**Estados de interfaz que deberán diseñarse y probarse:** `loading` (carga de datos), `empty` (sin resultados), `error` (fallo de comunicación), validación de campos y confirmación de recepción. Las páginas públicas deben ser utilizables sin autenticarse; la persistencia del plan y el panel administrativo exigen permisos.

**Accesibilidad a validar:** etiquetas y mensajes comprensibles, navegación con teclado, foco visible, contraste legible, textos alternativos de imágenes e indicaciones que no dependan exclusivamente del color. La referencia será WCAG aplicable, sin declarar conformidad ni pruebas realizadas en esta etapa.

**Material visual:** captura real de la confirmación de recepción, tomada por la prueba E2E de la Entrega 2 contra API y PostgreSQL locales. La referencia mostrada es el UUID de la fila `PENDING` persistida. Los wireframes del resto de vistas siguen pendientes.

![Confirmación de solicitud recibida](docs/delivery/evidence/entrega-2-confirmacion-solicitud.png)

### 1.4. Instrucciones de instalación

**Estado (Entrega Final, F8):** instrucciones verificadas en local en **macOS 15 (Apple Silicon)** y, en la Entrega 2, en **WSL2 Ubuntu**, ambos con Docker Desktop. Cubren el flujo implementado: [SPEC-E2-01](docs/specs/entrega-2-solicitud-alojamiento.md). No hay despliegue.

#### Requisitos previos

| Herramienta | Mínimo | Versiones verificadas |
|---|---|---|
| Docker con Compose v2 (`docker compose up --wait`) | Compose ≥ 2.1 | macOS: Docker 24.0.1, Compose 2.24.5 · WSL2: Docker 28.5.1 |
| Go | 1.21+ con red: `backend/go.mod` fija `toolchain go1.26.12`, que se descarga automáticamente (con `GOTOOLCHAIN=local`, instala ≥ 1.26.12) | macOS: 1.26.5 local → go1.26.12 · WSL2 (Entrega 2): 1.27.3 |
| Node.js / npm | Node 24 | macOS: Node 24.16 / npm 11.13 · WSL2: Node 24.18 / npm 11.16 |
| GNU Make | 3.81 | macOS: 3.81 (la de Apple) · WSL2: 4.3. Opcional: cada objetivo del `Makefile` es un comando corto que también puede ejecutarse a mano |

En Windows, los comandos se ejecutan dentro de WSL2. Conviene clonar el repositorio en el disco de Linux (`~/`) y no en `/mnt/c`, porque la compilación de Next.js es mucho más lenta allí (ver paso 4).

#### Puertos

Todos los puertos se configuran en `.env`, que no se versiona. Los valores por defecto son:

| Servicio | Variable | Por defecto | Notas |
|---|---|---|---|
| PostgreSQL (Docker) | `POSTGRES_PORT` | 5433 | Debe coincidir con el puerto de `DATABASE_URL` y `TEST_DATABASE_URL` |
| API Go | `API_PORT` | 8080 | Debe coincidir con el puerto de `API_URL` |
| Frontend Next.js | `WEB_PORT` | 3000 | Lo usan `make web`, `make web-prod` y, si no se define `WEB_URL`, el E2E |

Si alguno está ocupado por otro proyecto, cambia el valor en `.env` y en las URL que dependen de él. Ejemplo verificado en macOS, con otro proyecto usando 5433, 8080 y 3000:

```bash
POSTGRES_PORT=5434
DATABASE_URL=postgres://descubre:descubre_dev@localhost:5434/descubre?sslmode=disable
TEST_DATABASE_URL=postgres://descubre:descubre_dev@localhost:5434/descubre_test?sslmode=disable
API_PORT=8081
API_URL=http://localhost:8081
WEB_PORT=3002
```

`API_URL` se fija al compilar el frontend (`rewrites` de Next.js). Si la cambias, vuelve a ejecutar `make web-prod`. Para comprobar qué ocupa un puerto: `lsof -nP -iTCP:<puerto> -sTCP:LISTEN` y `docker ps`.

#### 1. Configuración

```bash
git clone https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT.git
cd AI4Devs-finalproject-DBADT
git switch final-project-hppy
cp .env.example .env          # credenciales solo de desarrollo; .env no se versiona. Ajusta los puertos si hace falta
```

**Credenciales de demostración (solo para una instalación local aislada).** El repositorio no incluye ninguna cuenta creada: la crea `make admin-create` (paso 2) con los valores de tu `.env`. Para evaluar en local, edita `.env` y completa estas tres variables:

```bash
ADMIN_EMAIL=admin.demo@example.com
ADMIN_PASSWORD=Demo-Local-2026
AUTH_SECRET=<pega aquí la salida de: openssl rand -base64 48>
```

| Campo | Valor de demostración |
|---|---|
| Correo | `admin.demo@example.com` |
| Contraseña | `Demo-Local-2026` (15 caracteres; el mínimo es 12) |

> **Advertencia:** estos datos son ficticios y públicos, porque están en este README. Úsalos solo en tu máquina, con la base local de Docker. **No los uses en ningún despliegue público ni en una base compartida:** allí cualquiera podría entrar al panel. En un despliegue, define una cuenta propia con `ADMIN_EMAIL` y `ADMIN_PASSWORD` como variables secretas de la plataforma. Escribe los valores sin comillas ni espacios: `make` y `set -a; . ./.env` leen el mismo archivo.

`AUTH_SECRET` firma las sesiones. Es obligatorio, debe tener al menos 32 bytes, y sin él la API no arranca: genera el tuyo y no lo compartas.

La parte pública (atractivos, alojamientos, solicitud) no requiere iniciar sesión. PostgreSQL local usa las credenciales de desarrollo de `.env.example`: usuario `descubre`, contraseña `descubre_dev`, base `descubre`.

#### 2. Base de datos: arranque, migración y datos de prueba

```bash
make db-up        # docker compose up -d --wait db  (postgres:16-alpine)
make db-migrate   # aplica database/migrations/*.up.sql en orden
make db-seed      # carga database/seeds/*.sql (sintéticos, idempotente)
```

Cuenta de administración (HU-003). No hay registro público: completa `ADMIN_EMAIL` y `ADMIN_PASSWORD` (≥ 12 caracteres) en `.env` y ejecuta:

```bash
make admin-create # crea el ADMIN con bcrypt; si el correo ya existe, falla sin modificarlo
```

El seed crea dos alojamientos activos (*Hotel Crepúsculo Demo*, *Posada Cardenalito Demo*), uno inactivo y un tour. Todos son ficticios y llevan la etiqueta «Demostración».

**Directorio de alojamientos reales (opcional, SPEC-EF-04).** Carga los establecimientos verificados desde `database/data/`:

```bash
make directory-load APPLY=1   # importa candidatos, aplica el registro de verificación y publica los VERIFICADO
```

Sin `APPLY=1`, el comando solo simula. Resultado esperado: 3 publicados en el directorio, 44 pendientes y 3 descartados. Sin este paso, `/alojamientos` muestra solo los dos demo. Los reales nunca admiten solicitudes: lo impiden la base de datos (`accommodations_booking_authorized_chk`) y la API (`404 SERVICE_NOT_AVAILABLE`). Si la base ya existía antes de las migraciones `000004` y `000005`, no uses `make db-migrate`: sigue [`docs/delivery/evidence/ef4/README.md`](docs/delivery/evidence/ef4/README.md#integración-posterior-con-la-rama-de-motion). Para volver a empezar: `make db-reset`, que es **destructivo** porque ejecuta los `*.down.sql`.

#### 3. API Go (terminal 1)

```bash
# .env necesita AUTH_SECRET (≥ 32 bytes; sin ella la API no arranca, D-EF-15):
#   openssl rand -base64 48   → pégalo en AUTH_SECRET=
make api          # cd backend && go run ./cmd/api  (lee DATABASE_URL, API_PORT y AUTH_SECRET de .env)
curl -s localhost:8080/healthz                     # {"status":"ok"}  (usa tu API_PORT)
curl -s localhost:8080/api/v1/accommodations       # 2 demo (+ 3 del directorio si ejecutaste directory-load)
```

#### 4. Frontend Next.js (terminal 2)

```bash
cd frontend && npm ci && cd ..
make web-prod     # npm run build && next start -p $WEB_PORT → http://localhost:3000  (camino verificado)
```

Next.js reenvía `/api/v1/*` a `API_URL` (D-E2-03). **`API_URL` es obligatoria y no tiene valor por defecto**: las *rewrites* se fijan al compilar, y un puerto supuesto podría ser la API de otro proyecto. Sin ella, `make web-prod` y `npm run build` se detienen con un mensaje claro. `make` carga `.env` automáticamente; si ejecutas `npm run build` a mano, exporta antes las variables (`set -a; . ../.env; set +a`).

**Modo desarrollo (`make web`, `next dev`):** arranca y sirve el flujo, y lo comprobé de forma manual. Tiene una limitación: cada ruta se compila en su primera visita. Con el repositorio en un disco de Windows montado en WSL (`/mnt/c`), esa compilación tardó más de 5 s y el E2E falló en la primera ejecución, mientras que la siguiente pasó. Por eso el E2E y la verificación de esta entrega usan `make web-prod`.

#### 5. Verificación manual de las tres historias

Requisitos: pasos 1 a 4 completados, con la API y la web en marcha. Abre `http://localhost:3000`, o tu `WEB_PORT`. La cabecera enlaza a **Atractivos** y **Alojamientos**, y el pie a **Administración**.

**HU-001 — Explorar atractivos (sin iniciar sesión)**

1. Pulsa **Atractivos** en la cabecera, o abre `/atractivos`. Aparecen los 11 atractivos reales, cada uno con nombre, descripción, ubicación y fotografía con su crédito (autor, licencia y enlace «Ver original»).
2. **Buscar.** Escribe `obelisco` en «Buscar por nombre» y pulsa **Buscar**. Solo aparece «Obelisco de Barquisimeto», y la URL incluye `q=obelisco`.
3. **Filtrar.** Vuelve al catálogo completo pulsando **Atractivos** en la cabecera y elige la categoría **Histórico**. Aparecen 4 atractivos (entre ellos el Obelisco y la Plaza Bolívar), la URL incluye `category=historico` y la categoría queda marcada. **Todas** quita el filtro.
4. **Paginar.** Con 11 atractivos caben todos en una página, porque el tamaño por defecto es 20. Para ver la paginación, abre `/atractivos?limit=4`: aparece «Página 1 de 3». Pulsa **Siguiente**: la URL cambia a `page=2` y se muestran otros 4. En la página 3 ya no aparece **Siguiente**. Una página inexistente, como `/atractivos?limit=4&page=99`, muestra «No hay atractivos en esta página» y el enlace **Ir a la primera página**.
5. **Sin resultados.** Busca `zzz sin coincidencias`. Aparece un mensaje informativo, no un error técnico, y **Limpiar filtros** vuelve al catálogo completo.

**HU-002 — Solicitar un alojamiento demo (sin iniciar sesión)**

1. Pulsa **Alojamientos** en la cabecera, o abre `/alojamientos`. En «Solicita tu reserva» aparecen dos alojamientos con la etiqueta **«Demostración»**: *Hotel Crepúsculo Demo* y *Posada Cardenalito Demo*. El demo inactivo no se muestra.
   - Si ejecutaste `make directory-load APPLY=1`, debajo aparece el «Directorio verificado» con 3 establecimientos reales: Biotel Suites, Hotel Trinitarias Suites y Lidotel Barquisimeto. Solo tienen el enlace «Sitio oficial» y **no tienen botón de reserva**.
   - Los filtros «Tipo» y «Localidad» quedan en la URL.
2. **Caso de error.** Pulsa **Solicitar reserva** en *Posada Cardenalito Demo* y completa:
   - **Nombre completo:** `Visitante Prueba`;
   - **Correo electrónico:** `visitante@example.com`;
   - **Fecha de entrada:** una fecha futura;
   - **Fecha de salida:** la misma fecha o una anterior;
   - **Cantidad de personas:** `2`.

   Pulsa **Enviar solicitud**. El formulario muestra «La fecha de salida debe ser posterior a la fecha de entrada.» y no se crea ninguna solicitud.
3. **Solicitud válida.** Corrige la **Fecha de salida** para que sea posterior a la entrada y pulsa **Enviar solicitud**. La pantalla muestra **Solicitud recibida**, el **Número de referencia** (un UUID) y el **Estado** «Pendiente de revisión (PENDING)». Aclara que no confirma disponibilidad ni genera pagos. Anota los primeros 8 caracteres de la referencia.
4. **Comprobar la persistencia** (opcional):
   ```bash
   docker compose exec db psql -U descubre -d descubre \
     -c "SELECT id, status, start_date, end_date, people_count FROM booking_requests ORDER BY created_at DESC LIMIT 1;"
   ```
   El `id` coincide con la referencia y `status` es `PENDING`.

**HU-003 — Administrar solicitudes (requiere la cuenta de demostración)**

1. **Sin sesión.** Abre `/admin/solicitudes`: redirige a `/admin/login`.
2. **Iniciar sesión.** Completa «Correo electrónico» y «Contraseña» con la cuenta de demostración (`admin.demo@example.com` / `Demo-Local-2026`, o los valores de tu `.env`) y pulsa **Iniciar sesión**. Se abre «Solicitudes de reserva», filtrada por **Pendientes**. Con una contraseña incorrecta aparece «Correo o contraseña incorrectos.» y no se entra.
3. **Consultar.** La solicitud de HU-002 aparece entre las pendientes, con servicio, fechas, personas y estado «Pendiente». Despliega **Contacto y observaciones** para ver el nombre y el correo. Los filtros «Estado», «Servicio», «Llegada desde» y «Llegada hasta» se aplican con **Aplicar filtros**.
4. **Confirmar o rechazar.** Pulsa **Confirmar** o **Rechazar** en esa solicitud. Aparece el aviso «Solicitud *xxxxxxxx* confirmada.» o «… rechazada.», y la solicitud sale de pendientes.
5. **Comprobar el estado.** En «Estado» elige **Confirmadas** (o **Rechazadas**) y pulsa **Aplicar filtros**: la solicitud aparece con su estado y ya no tiene botones, porque no admite más cambios. Si otro administrador la hubiera resuelto antes, el panel avisa de que «ya fue resuelta» (conflicto `409`).
6. **Cerrar sesión.** Pulsa **Cerrar sesión**. Al volver a abrir `/admin/solicitudes`, redirige al login.

#### 6. Pruebas automatizadas

```bash
make test-unit          # Go: controller + service con repositorio doble (sin BD)
make test-integration   # Go + PostgreSQL real; RECREA la base de TEST_DATABASE_URL (debe terminar en _test)
# E2E: requiere db, api y web-prod en marcha (pasos 2-4)
cd tests/e2e && npm ci && npx playwright install chromium && cd ../..
make test-e2e           # usa WEB_URL o http://localhost:$WEB_PORT; 33 tests: 32 pasan y E2E-A05 se omite
                        # salvo con E2E_API_DOWN_URL (docs/architecture/testing-strategy.md)
```

Resultados obtenidos en la Entrega Final en [§2.6](#26-tests) y en [`docs/delivery/final/resultados/`](docs/delivery/final/resultados/).

## 2. Arquitectura del Sistema

### 2.1. Diagrama y arquitectura del sistema

**Stack implementado** (versiones fijadas en `backend/go.mod`, `frontend/package.json`, `tests/e2e/package.json` y `docker-compose.yml`):

| Capa | Tecnología |
|---|---|
| Frontend | Next.js 16.4.6 (App Router), React 19.3.1, TypeScript 5.9.3, CSS Modules y Motion 15.0.3 para las animaciones |
| Backend | Go 1.26 (`toolchain go1.26.12`), Chi v5.5.0, pgx v5.13.0, golang-jwt v5.4.0 y bcrypt (`golang.org/x/crypto`) |
| Base de datos | PostgreSQL 16 (`postgres:16-alpine`) en Docker Compose; migraciones SQL `000001` a `000005` y seeds idempotentes |
| Pruebas | Go `testing`/`httptest`, integración contra PostgreSQL real y Playwright 1.65.1 (Chromium) |

**Patrón general:** arquitectura cliente-servidor, con frontend y backend independientes y un backend organizado en capas **Controller → Service → Repository**.

```mermaid
flowchart TB
    VISITANTE[Turistas y visitantes]
    ADMIN[Personal de la agencia]
    FE[Frontend web - Next.js y TypeScript]
    ROUTER[API REST - Go y Chi v5]
    CONTROLLER[Controllers]
    SERVICE[Services]
    REPOSITORY[Repositories]
    DB[(PostgreSQL)]

    VISITANTE --> FE
    ADMIN --> FE
    FE -->|HTTPS / REST JSON| ROUTER
    ROUTER --> CONTROLLER
    CONTROLLER --> SERVICE
    SERVICE --> REPOSITORY
    REPOSITORY --> DB
```

**Justificación de la arquitectura**

- La separación entre interfaz web, lógica de negocio y persistencia facilita el mantenimiento y la evolución del producto.
- Los controladores administran las solicitudes y respuestas HTTP; los servicios concentran las reglas de negocio y los repositorios gestionan el acceso a PostgreSQL.
- Next.js permite desarrollar una experiencia web adaptable a distintos dispositivos y Go + Chi v5 ofrece una API REST independiente.

**Ventajas**

- Separación de responsabilidades entre presentación, negocio y datos.
- Posibilidad de probar los servicios de manera aislada.
- Mantenibilidad y extensibilidad de funcionalidades sin acoplar la lógica de negocio a HTTP o SQL.
- Desarrollo y despliegue independientes de frontend y backend.

**Limitaciones**

1. **Mayor coordinación:** frontend y backend requieren contratos API claros y consistentes para garantizar una comunicación correcta entre ambos componentes.
2. **Mantenimiento de dos entornos:** Go y Next.js tienen procesos de compilación, ejecución y despliegue diferentes que deben administrarse de manera independiente.

**Secuencia de referencia — envío de solicitud de reserva (diseño, no ejecución)**

```mermaid
sequenceDiagram
    actor V as Visitante
    participant FE as Next.js
    participant C as Go/Chi Controller
    participant S as Service
    participant R as Repository
    participant DB as PostgreSQL
    V->>FE: Completa y envía formulario
    FE->>C: POST /api/v1/booking-requests
    C->>C: Valida formato y campos HTTP
    C->>S: Solicitar registro
    S->>S: Valida reglas por tipo de servicio
    S->>R: Crear solicitud PENDING
    R->>DB: INSERT con restricciones
    DB-->>R: Identificador persistido
    R-->>S: Solicitud creada
    S-->>C: Resultado
    C-->>FE: 201 + identificador + PENDING
    FE-->>V: Recepción registrada, no reserva confirmada
    Note over C,DB: En errores de validación o persistencia no se confirma la solicitud
```

**Riesgos arquitectónicos reconocidos:** frontend y backend necesitan un contrato coherente; un solo VPS concentra riesgo de disponibilidad; la autenticación es una decisión técnica todavía abierta; y la forma de comunicación entre Next.js y Go no está definida. Hay dos alternativas pendientes: API accesible desde el navegador mediante HTTPS, o API privada consumida a través del servidor Next.js. Los diagramas no representan una elección entre ellas. Las reglas de permisos, transiciones de estado y consistencia se ejecutan en Go/PostgreSQL, no exclusivamente en el navegador.

**Registro resumido de decisiones (formato ADR documental)**

| Decisión | Contexto y decisión aprobada | Consecuencias y límites | Alternativas / estado |
|---|---|---|---|
| ADR-D01 — Stack | Interfaz Next.js/TypeScript y API Go/Chi v5, conectados mediante REST/JSON | Separación de frontend/backend y testing; requiere coordinar dos ciclos de compilación y despliegue | No se reconstruye una comparación histórica formal de alternativas. **Aprobada**. |
| ADR-D02 — Estructura del backend | Capas `Controller → Service → Repository` con PostgreSQL | Responsabilidades diferenciadas; riesgo de sobrefragmentar servicios si se aplican capas sin criterio | Microservicios y otras arquitecturas no forman parte del diseño adoptado. **Aprobada**. |
| ADR-D03 — Infraestructura | Docker/Coolify en VPS KVM 4 propio | Costos y operación centralizados; punto único de falla y responsabilidad de backups | No se afirma haber realizado pruebas comparativas de proveedores. **Aprobada y no desplegada**. |
| ADR-D04 — Organización del repositorio | Monorepo con `frontend/`, `backend/`, `database/`, `tests/e2e/` y `docs/` (ver 2.3) | Cambios de contrato revisables en un único PR; conviven dos ecosistemas de dependencias | Registro de una decisión ya aprobada; sin comparación histórica de alternativas. **Aprobada**. |
| ADR-P01 — Autenticación | Existen usuarios `TOURIST` y `ADMIN` con accesos diferentes | Su mecanismo definirá sesiones, tokens/cookies y protecciones relacionadas | **Pendiente**: no se selecciona JWT, cookie ni proveedor. |

Estas fichas resumen decisiones existentes para revisar su impacto. No se presentan como deliberaciones históricas documentadas. Las fichas completas están en el [índice de ADR](docs/architecture/decisions/README.md).

### 2.2. Componentes principales

| Componente | Tecnología | Responsabilidad |
|---|---|---|
| **Frontend web** | Next.js + TypeScript | Presentación de destinos, alojamientos, tours, reservas, mapa, planificador y panel administrativo; consume la API mediante REST/JSON. |
| **Router y controllers** | Go + Chi v5 | Definición de rutas, lectura y validación inicial de solicitudes y construcción de respuestas HTTP. |
| **Services** | Go | Reglas de negocio: solicitudes de reserva, estados, filtros, permisos y recorridos personalizados. |
| **Repositories** | Go | Acceso a datos y consultas parametrizadas a PostgreSQL. |
| **Base de datos** | PostgreSQL | Persistencia de usuarios, categorías, atractivos, alojamientos, servicios, tours, imágenes, solicitudes y recorridos. |

La API seguirá un contrato REST/JSON. El backend se organizará bajo un enfoque por capas, sin introducir microservicios ni arquitecturas hexagonales que no hayan sido definidas para el proyecto.

**Trazabilidad entre capacidades y componentes**

| Función | Frontend Next.js | Service Go | Repository / PostgreSQL |
|---|---|---|---|
| F01 Atractivos | Catálogo, filtros y fichas | Filtrado de activos y paginación | `attractions`, categorías e imágenes |
| F02 Alojamientos | Catálogo y detalle | Reglas de consulta y activación | `accommodations`, servicios e imágenes |
| F03 Tours | Catálogo y detalle | Consultas y reglas de publicación | `tours`, categorías e imágenes |
| F04 Solicitudes | Formulario y recepción | Validación y alta `PENDING` | `booking_requests` |
| F05 Administración | Vistas de gestión | Autorización `ADMIN` y transiciones atómicas | `booking_requests` |
| F06 Mapa | Marcadores y navegación geográfica | Consulta de coordenadas autorizadas | Datos geográficos de catálogos |
| F07 Recorridos | Editor de días y orden | Permisos de propietario y reglas del plan | `travel_plans`, `travel_plan_items` |

**Dependencias entre capas (diseño)**

```mermaid
flowchart LR
    UI[Next.js] -->|REST JSON| C[Controllers Go]
    C --> S[Services Go]
    S --> R[Repositories Go]
    R --> DB[(PostgreSQL)]
```

El controlador valida el contrato HTTP; el servicio aplica reglas y autorización; el repositorio encapsula consultas y transacciones. La capa de presentación puede validar para ayudar al usuario, pero **no sustituye** las verificaciones de seguridad ni las reglas de negocio del servidor. No existen llamadas directas desde el navegador a PostgreSQL.

### 2.3. Estructura de carpetas y patrones arquitectónicos

Se utilizará un único repositorio (**monorepo**) con separación entre frontend, backend, base de datos, documentación y pruebas. La estructura prevista es:

```text
AI4Devs-finalproject-DBADT/
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── app/
│   │   ├── components/
│   │   ├── hooks/
│   │   ├── lib/
│   │   ├── services/
│   │   └── types/
│   └── package.json
├── backend/
│   ├── cmd/api/
│   ├── internal/
│   │   ├── controllers/
│   │   ├── services/
│   │   ├── repositories/
│   │   ├── models/
│   │   ├── middleware/
│   │   ├── config/
│   │   └── dto/
│   ├── tests/integration/
│   └── go.mod
├── database/
│   ├── migrations/
│   └── seeds/
├── tests/e2e/
├── docs/
├── README.md
└── prompts.md
```

**Patrones utilizados**

- **Layered Architecture:** organización de la lógica backend por capas Controller, Service y Repository.
- **Service Layer:** concentración de la lógica de negocio fuera de los controladores HTTP.
- **Repository:** encapsulación del acceso a PostgreSQL.
- **Monorepo:** gestión conjunta de los componentes en un repositorio, manteniendo sus dependencias y procesos de ejecución separados.

**Organización de las pruebas**

- Pruebas unitarias de Go en archivos `*_test.go` junto al código correspondiente.
- Pruebas de integración backend y PostgreSQL en `backend/tests/integration/`.
- Pruebas de extremo a extremo en `tests/e2e/`.
- Pruebas funcionales HTTP para validar contratos y respuestas de la API.

La estructura es la **organización planificada**: su presencia en este documento no implica que todos los directorios o archivos ya estén creados.

**Desarrollo asistido por IA (propuesto):** en las siguientes entregas se evaluará el uso de instrucciones persistentes para agentes, subagentes especializados, skills, hooks, especificaciones OpenSpec y controles automáticos. Ninguno de estos mecanismos está instalado o implementado en esta entrega. Sus responsabilidades, límites y puntos de aprobación humana se documentan en [`docs/ai/sdd-harness.md`](docs/ai/sdd-harness.md).

### 2.4. Infraestructura y despliegue

#### Despliegue definitivo: Vercel + Neon (implementado)

La demo pública está en **https://descubre-barquisimeto.vercel.app**. Detalle completo en [`docs/delivery/final/despliegue-vercel.md`](docs/delivery/final/despliegue-vercel.md).

| Componente | Servicio | Detalle |
|---|---|---|
| Web Next.js | Proyecto Vercel `descubre-barquisimeto` (raíz `frontend/`) | Único punto de entrada. Reenvía `/api/v1/*` a la API con sus rewrites. |
| API Go/Chi | Proyecto Vercel `descubre-barquisimeto-api` (raíz `backend/`) | Runtime Go de Vercel; el mismo `cmd/api`, que escucha en `PORT`. |
| PostgreSQL | Neon `descubre-demo-db` (integración de Vercel, `iad1`) | Base independiente. La API usa la conexión con *pooling*; las migraciones y los seeds, la directa. |

**Seguridad del despliegue:**
- **HTTPS:** con HSTS.
- **Cookie de sesión:** `Secure`, `HttpOnly` y `SameSite=Strict`.
- **Secretos nuevos:** solo en variables de Vercel.
- **Cuenta de administración:** exclusiva de la demo y fuera del repositorio.
- **Login:**
  - Solo se acepta desde la web, con el token compartido `LOGIN_PROXY_TOKEN`; contra la URL de la API responde 403.
  - La regla del firewall de Vercel «Limitar login admin» permite 10 `POST /admin/login` por IP cada 10 minutos.
- **Reservas:** los hoteles reales del directorio siguen sin admitir solicitudes.

La adaptación se activa solo con variables de entorno: en local, §1.4 funciona igual. El plan con Coolify que sigue fue el diseño original y no se implementó.

#### Infraestructura autohospedada con Coolify (diseño original, no implementado)

La plataforma se desplegará en un servidor VPS administrado mediante **Coolify**, centralizando la ejecución del frontend, backend y base de datos en una misma infraestructura.

**Servicios principales**

| Componente | Tecnología | Descripción |
|---|---|---|
| Servidor | VPS KVM 4 | Infraestructura de alojamiento |
| Gestión de despliegues | Coolify | Administración de aplicaciones y contenedores |
| Frontend | Next.js + TypeScript | Aplicación web |
| Backend | Go + Chi v5 | API REST y lógica de negocio |
| Base de datos | PostgreSQL | Persistencia de información |
| Código fuente | GitHub | Repositorio monorepo y control de versiones |
| Contenedores | Docker | Aislamiento y ejecución de aplicaciones |

**Especificaciones del servidor**

| Recurso | Capacidad |
|---|---|
| CPU | 4 vCPU |
| RAM | 16 GB |
| Almacenamiento | 200 GB NVMe |
| Transferencia | 16 TB |

**Arquitectura de despliegue**

```mermaid
flowchart TB
    USERS[Turistas / Agencia]
    GH[GitHub - Monorepo DBADT]

    subgraph VPS[VPS KVM 4 - Coolify]
        PROXY[Proxy HTTPS]
        FE[Frontend - Next.js y TypeScript]
        API[Backend - Go y Chi v5]
        DB[(PostgreSQL - Volumen persistente)]
        PROXY --> FE
        FE -->|API REST / JSON| API
        API -->|Red privada| DB
    end

    USERS -->|HTTPS| PROXY
    GH -.->|Despliegues| VPS
```

El diagrama no decide la exposición de la API. Sigue pendiente elegir entre publicarla en el proxy para que el navegador la consuma mediante HTTPS, o mantenerla privada y consumida solo por el servidor Next.js.

**Proceso de despliegue propuesto**

1. **Control de versiones:** el código fuente se administra en GitHub, dentro de un único repositorio.
2. **Integración con Coolify:** se configura el repositorio y los directorios correspondientes al frontend y backend.
3. **Construcción:** Coolify construye las aplicaciones a partir de sus respectivas configuraciones de Docker.
4. **Despliegue:** los contenedores del frontend y backend se publican en el VPS.
5. **Persistencia:** PostgreSQL se ejecuta con almacenamiento persistente y conectividad privada con el backend.
6. **Verificación:** se comprueba que las aplicaciones estén disponibles y puedan comunicarse correctamente.

**Estrategia de despliegue**

- Despliegue independiente del frontend y backend.
- Gestión de variables de entorno desde Coolify, sin almacenar credenciales en Git.
- HTTPS para las conexiones públicas.
- Health checks para verificar el estado de los servicios.
- Versionado de imágenes para identificar las versiones desplegadas.
- Procedimiento de recuperación o restauración de una versión anterior, pendiente de definir.

**Monitoreo y observabilidad**

- Logs de aplicación para consultar errores y eventos del frontend y backend.
- Estado de los contenedores desde Coolify.
- Verificación de disponibilidad de los servicios.
- Monitoreo de CPU, RAM y almacenamiento del VPS.

**Respaldos**

**Requisito aprobado:** PostgreSQL debe disponer de respaldos almacenados **fuera del VPS principal**. El mecanismo, el proveedor, la frecuencia, la retención y el procedimiento de recuperación están pendientes y se definirán antes del despliegue productivo. No se selecciona ni contrata ningún servicio externo.

> **Estado:** infraestructura aprobada y planificada. La instalación de Coolify, los despliegues y las verificaciones operativas todavía no se declaran realizados.

**Riesgos operativos y decisiones de despliegue pendientes**

| Aspecto | Riesgo en VPS único | Medida prevista / decisión pendiente |
|---|---|---|
| Disponibilidad | Falla del host afecta interfaz, API y base | Health checks y procedimiento de recuperación; objetivos RTO/RPO pendientes. |
| Datos | Fallo del disco o borrado accidental | Backups restaurables fuera del VPS principal (requisito aprobado); mecanismo, proveedor, frecuencia, retención y prueba de restauración pendientes. |
| Capacidad | Procesos compiten por CPU/RAM/almacenamiento | Métricas y pruebas de carga antes de ajustar recursos. |
| Actualización | Un despliegue defectuoso interrumpe el servicio | Versionado de artefactos y rollback probado antes de producción. |
| Secretos | Filtración por repositorio o logs | Variables gestionadas en Coolify y accesos mínimos. |

**Separación prevista por ambiente:** las configuraciones, credenciales y datos de desarrollo/pruebas no se reutilizarán en producción. La topología exacta de entornos, horarios de backup, dominios y política de rollback **no han sido aprobados aún**. Ninguna de estas medidas se declara operativa.

### 2.5. Seguridad

La plataforma **Descubre Barquisimeto** contemplará medidas de seguridad para proteger los datos de los visitantes, controlar las operaciones administrativas y garantizar la integridad de la información. Las prácticas siguientes están **previstas**, no se presentan como implementadas.

#### Seguridad de la aplicación

**1. Autenticación y autorización**

- Acceso administrativo protegido mediante autenticación del personal de la agencia.
- Control de autorización para restringir la consulta y modificación de solicitudes de reserva.
- Gestión segura de sesiones.
- Protección de endpoints administrativos mediante verificación de identidad y permisos en Go.
- Los usuarios registrados públicamente obtendrán el rol `TOURIST`; las cuentas `ADMIN` se crearán mediante un procedimiento administrativo autorizado.

**2. Validación de entradas y protección de API**

- Validación en Go de campos obligatorios, formatos, longitudes y reglas de negocio.
- Consultas SQL parametrizadas para reducir el riesgo de inyección SQL.
- Rate limiting frente a solicitudes excesivas y abuso.
- Límites de tamaño y tiempo de petición para reducir el consumo excesivo de recursos.
- Manejo controlado de errores que evite revelar información interna.

**3. Protección del frontend**

- Prevención de XSS mediante tratamiento seguro del contenido dinámico.
- Protección CSRF en operaciones que utilicen autenticación basada en cookies, si se adopta dicho mecanismo.
- Configuración de CORS restringida a orígenes autorizados cuando corresponda.
- Cabeceras HTTP de seguridad apropiadas.

#### Protección de datos

**1. Información personal de visitantes**

- Recopilación mínima de información necesaria para gestionar solicitudes de reserva.
- Acceso restringido a los datos de contacto.
- Prevención del registro innecesario de información personal en logs.
- Uso de datos sintéticos en entornos de desarrollo y pruebas.

**2. Seguridad de PostgreSQL**

- Comunicación privada entre backend y base de datos.
- Credenciales protegidas, fuera del repositorio.
- Permisos de acceso limitados según las necesidades de cada componente.
- Claves foráneas y restricciones de integridad.
- Respaldos almacenados fuera del VPS principal (requisito aprobado); mecanismo y recuperación por definir.

#### Seguridad de infraestructura — Coolify

**1. Comunicaciones y credenciales**

- HTTPS con certificados TLS para las conexiones públicas.
- Variables de entorno administradas desde Coolify.
- Servicios aislados en contenedores Docker.
- PostgreSQL sin exposición pública, accesible solo desde componentes autorizados.

**2. Seguridad de despliegues**

- Imágenes base mantenidas y actualizadas.
- Revisión de dependencias de Go y Next.js.
- Control de acceso al repositorio y a Coolify.
- Health checks de los servicios.

#### Monitoreo y auditoría

- Logs estructurados para errores y eventos relevantes.
- Auditoría de accesos administrativos y operaciones sobre solicitudes.
- Monitoreo de disponibilidad de frontend, backend y PostgreSQL.
- Identificación de intentos reiterados de autenticación fallida y otros eventos sospechosos.
- Revisión de incidencias de seguridad.

#### Implementación técnica prevista

Durante las siguientes entregas se incorporarán ejemplos reales de **validación de solicitudes en Go**, **rate limiting compatible con Chi** y **autorización administrativa**. No se incluyen fragmentos ficticios presentados como código ya implementado.

**Matriz de permisos por perfil (requisito funcional, mecanismo pendiente)**

| Operación | Visitante | `TOURIST` | `ADMIN` |
|---|---|---|---|
| Explorar atractivos, alojamientos y tours | Sí | Sí | Sí |
| Enviar solicitud de reserva | Sí | Sí | Sí |
| Guardar/editar sus propios recorridos | No | Sí | No definido como función del administrador |
| Consultar y resolver solicitudes de terceros | No | No | Sí |
| Crear cuentas administrativas | No | No | Solo procedimiento autorizado; flujo técnico pendiente |

Los controles de seguridad, la comparación de alternativas de autenticación y la matriz completa de riesgos están desarrollados en [`docs/architecture/security.md`](docs/architecture/security.md).

**Implementado en la Entrega Final (SPEC-EF-02, D-EF-11 a D-EF-15):**

- Un único rol operativo, `ADMIN`. La cuenta se crea con `make admin-create`; no hay registro público.
- Contraseñas con bcrypt (coste 12).
- JWT HS256 de 8 h firmado con `AUTH_SECRET`, que es obligatorio y de al menos 32 bytes.
- Next.js guarda el token en la cookie `db_admin_session`: `HttpOnly`, `SameSite=Strict` y `Secure` bajo HTTPS. El JavaScript del navegador no puede leerlo.
- En cada petición, la API comprueba firma, emisor y expiración, y consulta en la base que el usuario exista, esté activo y sea `ADMIN`. Responde `401` o `403`.
- Los logs JSON no incluyen contraseñas, tokens ni datos de contacto.
- Pendiente: límite de intentos de login (C5) y auditoría persistente (A4).

### 2.6. Tests

**Pruebas de la versión integrada (Motion y directorio de alojamientos, 2026-12-18):** unitarias Go, 31 pruebas de nivel superior en 4 paquetes; integración, 35 pruebas en 3 de 3 ejecuciones; E2E, 32 pasan y 1 se omite (A05); con `E2E_API_DOWN_URL`, 33 de 33; con `--repeat-each=3`, 99 de 99. Typecheck, build, `govulncheck`, `npm audit` y lint OpenAPI sin hallazgos. Detalle en [`docs/delivery/evidence/integracion/`](docs/delivery/evidence/integracion/README.md).

**Pruebas ejecutadas en la Entrega Final (F8, 2026-12-17)**, con las salidas completas en [`docs/delivery/final/resultados/`](docs/delivery/final/resultados/):

| Suite | Resultado |
|---|---|
| `go vet ./...` y `gofmt -l` | Sin hallazgos |
| Unitarias Go (`make test-unit`: config, controllers, services) | ✅ 22 pruebas de nivel superior con sus subcasos |
| Integración Go + PostgreSQL 16 (`make test-integration`) | ✅ 30 pruebas, incluidas 10 resoluciones simultáneas × 5 rondas; 3 ejecuciones consecutivas |
| E2E Playwright (`make test-e2e`): reservas, catálogo, administración y diseño | ✅ 24 pasan y 1 se omite (E2E-A05); con `E2E_API_DOWN_URL`, 25 de 25; con `--repeat-each=3`, 75 de 75 |
| Typecheck y build del frontend | ✅ sin errores |
| `govulncheck` v1.1.4 | ✅ "No vulnerabilities found" con `toolchain go1.26.12`. Con go1.26.5 había 16 de la biblioteca estándar |
| `npm audit` | ✅ 0 vulnerabilidades |
| Lint OpenAPI y copia de §4 | ✅ válido, 10 advertencias de estilo; copia idéntica |
| Migraciones `up` → `down` → `up` en una base aislada; seeds dos veces | ✅ 8 → 0 → 8 tablas; idempotentes |
| Auditoría de secretos | ✅ sin `.env` ni secretos versionados |

| Cobertura de `internal/services` con las unitarias (`-coverpkg`) | ✅ 90,8 % (objetivo 80 %) |

No hay Vitest/RTL (D-EF-10), k6 ni CI.

**Limitaciones conocidas (estado actual):**

- **Solo local:** no hay despliegue ni URL pública.
- **Datos ficticios:** los alojamientos con solicitud y el tour son ficticios y llevan la etiqueta «Demostración».
- **Directorio:** los 3 alojamientos reales solo enlazan a su sitio oficial. No admiten solicitudes ni muestran precios o disponibilidad. Cada verificación dura 12 meses: pasado ese plazo, un real deja de listarse hasta que se reverifique.
- **Tours:** la API acepta solicitudes de tour y el panel las muestra, pero no hay pantalla pública para solicitarlos. Las fechas pasadas se aceptan (A12).
- **Sesión y login:** el JWT sigue siendo válido hasta que caduca (8 h) aunque se cierre sesión; desactivar la cuenta lo revoca. El login no limita los intentos (C5).
- **Auditoría y búsqueda:** el log es operativo, no una auditoría persistente. La búsqueda no ignora tildes (D-EF-16).
- **Pruebas:**
  - no hay CI;
  - E2E-A05 necesita una segunda instancia de Next.js con la API inaccesible (`E2E_API_DOWN_URL`);
  - las E2E de administración necesitan Go en el `PATH`;
  - las E2E de reservas dejan sus solicitudes en la base de desarrollo.

Detalle completo en [`docs/delivery/final/README.md`](docs/delivery/final/README.md#4-limitaciones-conocidas).

**Plan original de la Entrega 1:** el proyecto seguirá **TDD (RED → GREEN → REFACTOR)**, derivando pruebas de criterios de aceptación y de especificaciones funcionales aprobadas. No hay pruebas de código ejecutadas ni resultados de cobertura en esta primera entrega.

| Nivel | Alcance | Herramientas previstas |
|---|---|---|
| Unitario backend | Reglas de negocio, fechas, permisos y transiciones | Go `testing`, `go test` |
| HTTP e integración | Contratos API, persistencia y restricciones PostgreSQL | `net/http/httptest`, PostgreSQL aislado |
| Unitario frontend | Componentes, interacción y estados de carga/error | Vitest, React Testing Library |
| End-to-end | Exploración, solicitud y gestión administrativa | Playwright |
| Rendimiento | Concurrencia, tiempos de respuesta, recursos | k6 |
| Seguridad | Validaciones, permisos y vulnerabilidades | Tests de seguridad, `govulncheck` |

**Objetivo de cobertura aprobado:** 80 % del código de servicios de negocio. Se exige al menos un flujo E2E del proceso principal durante la entrega de código correspondiente.

**SDD y guardrails (propuestos):** se evaluará OpenSpec para versionar requisitos y escenarios verificables; la implementación futura seguirá la secuencia especificación revisada → aprobación humana → test RED → GREEN → REFACTOR → controles automáticos → revisión independiente. OpenSpec, los hooks, la CI y los agentes no están instalados ni se han ejecutado como controles del software.

La estrategia detallada y la matriz requisito → prueba están en [`docs/architecture/testing-strategy.md`](docs/architecture/testing-strategy.md).

**Pruebas ejecutadas en la Entrega 2** (19-11-2026, en local). La verificación final partió de una base vacía (`docker compose down -v`) y siguió los pasos 1 a 6 de [§1.4](#14-instrucciones-de-instalación) tal como están escritos:

| Suite | Ubicación | Casos | Resultado |
|---|---|---|---|
| Unitarias HTTP (controller + service, repositorio doble) | `backend/internal/controllers/booking_controller_test.go` | 1 válido, 14 de validación `400`, 1 `404` | ✅ PASS |
| Integración Go + PostgreSQL 16 | `backend/tests/integration/booking_requests_test.go` | `GET /accommodations` devuelve solo activos y exactamente los 5 campos de `AccommodationSummary`; alojamiento válido persistido `PENDING` con todos sus datos; tour sin `end_date`; 4 rechazos sin filas nuevas; 4 violaciones de `CHECK` rechazadas por PostgreSQL | ✅ PASS (5 pruebas, 8 subcasos) |
| E2E Playwright (Chromium) contra `make web-prod` | `tests/e2e/booking-request.spec.ts` | Recorrido completo con comprobación de la fila `PENDING` en BD; error de fechas visible en el formulario; alojamiento inactivo → 404 | ✅ PASS (3), en dos ejecuciones consecutivas |
| E2E contra `make web` (modo dev) | ídem | — | ⚠️ Con la caché de desarrollo vacía falló el primer test por *timeout*: la ruta tardó más de 5 s en compilarse. Lo reproduje dos veces; la ejecución siguiente pasó. Ver §1.4 paso 4 |
| Migraciones ida y vuelta | `make db-reset` | `down` → `up` → `seed` | ✅ sin errores |
| Build y tipado del frontend | `npm run typecheck`; `npm run build` (dentro de `make web-prod`) | — | ✅ sin errores |
| Contrato OpenAPI | `redocly lint docs/api/openapi.yaml` (`@redocly/cli@1.25.0`, la misma versión de la Entrega 1) y `diff` con el YAML de §4 | 4 operaciones | ✅ válido; copia idéntica. Advertencias solo de estilo: `operationId` e `info-license` (ya presentes en la Entrega 1) y `operation-4xx-response` en `GET /accommodations`, que no tiene parámetros |

**No ejecutado en este corte:** Vitest/RTL, k6, `govulncheck`, medición de cobertura y CI. Las pruebas se escribieron junto al código con asistencia de IA: no hay evidencia de un ciclo RED → GREEN estricto por prueba (ver `prompts.md` §8).

## 3. Modelo de Datos

El modelo de datos planificado utilizará **PostgreSQL** e incluye **15 tablas**. El diseño responde a las funcionalidades F01–F07 y a las decisiones de negocio aprobadas.

> **Implementado en el código (migraciones `000001` a `000005`):** 9 tablas.
>
> - 8 de las 15 del modelo: `accommodations`, `tours`, `booking_requests`, `categories`, `attractions`, `attraction_categories`, `attraction_images` y `users`.
> - `accommodation_candidates`, nueva y fuera del modelo original: es la cola de investigación del directorio (SPEC-EF-04), y la API no la expone.
> - `000004` y `000005` añaden a `accommodations` el modo de publicación (`listing_mode`), la marca `is_demo`, la verificación oficial y la regla de autorización de reservas (`accommodations_booking_authorized_chk`).
>
> Las otras 7 tablas siguen en el modelo aprobado, fuera del MVP. El diccionario completo y las restricciones implementadas están en [`docs/data/data-model.md`](docs/data/data-model.md).


### 3.1. Diagrama del modelo de datos

```mermaid
erDiagram
    USERS {
        uuid id PK
        varchar name
        varchar email UK
        varchar password_hash
        varchar role
        boolean is_active
        timestamp created_at
    }

    CATEGORIES {
        uuid id PK
        varchar name
        varchar slug UK
    }

    ATTRACTIONS {
        uuid id PK
        varchar name
        text description
        varchar location
        decimal latitude
        decimal longitude
        boolean is_active
    }

    ATTRACTION_CATEGORIES {
        uuid attraction_id PK,FK
        uuid category_id PK,FK
    }

    ATTRACTION_IMAGES {
        uuid id PK
        uuid attraction_id FK
        varchar image_url
        boolean is_primary
        integer display_order
    }

    ACCOMMODATIONS {
        uuid id PK
        varchar name
        varchar accommodation_type
        text description
        varchar address
        decimal latitude
        decimal longitude
        varchar contact
        boolean is_active
    }

    AMENITIES {
        uuid id PK
        varchar name UK
    }

    ACCOMMODATION_AMENITIES {
        uuid accommodation_id PK,FK
        uuid amenity_id PK,FK
    }

    ACCOMMODATION_IMAGES {
        uuid id PK
        uuid accommodation_id FK
        varchar image_url
        boolean is_primary
        integer display_order
    }

    TOURS {
        uuid id PK
        varchar name
        text description
        text itinerary
        integer duration_minutes
        varchar meeting_point
        boolean is_active
    }

    TOUR_CATEGORIES {
        uuid tour_id PK,FK
        uuid category_id PK,FK
    }

    TOUR_IMAGES {
        uuid id PK
        uuid tour_id FK
        varchar image_url
        boolean is_primary
        integer display_order
    }

    BOOKING_REQUESTS {
        uuid id PK
        uuid accommodation_id FK
        uuid tour_id FK
        varchar contact_name
        varchar contact_email
        varchar contact_phone
        date start_date
        date end_date
        integer people_count
        text observations
        varchar status
        timestamp created_at
    }

    TRAVEL_PLANS {
        uuid id PK
        uuid user_id FK
        varchar name
        timestamp created_at
        timestamp updated_at
    }

    TRAVEL_PLAN_ITEMS {
        uuid id PK
        uuid travel_plan_id FK
        uuid attraction_id FK
        integer day_number
        integer item_order
    }

    USERS ||--o{ TRAVEL_PLANS : crea
    TRAVEL_PLANS ||--o{ TRAVEL_PLAN_ITEMS : contiene
    ATTRACTIONS ||--o{ TRAVEL_PLAN_ITEMS : incluye

    ATTRACTIONS ||--o{ ATTRACTION_CATEGORIES : tiene
    CATEGORIES ||--o{ ATTRACTION_CATEGORIES : clasifica
    ATTRACTIONS ||--o{ ATTRACTION_IMAGES : tiene

    ACCOMMODATIONS ||--o{ ACCOMMODATION_AMENITIES : ofrece
    AMENITIES ||--o{ ACCOMMODATION_AMENITIES : clasifica
    ACCOMMODATIONS ||--o{ ACCOMMODATION_IMAGES : tiene

    TOURS ||--o{ TOUR_CATEGORIES : tiene
    CATEGORIES ||--o{ TOUR_CATEGORIES : clasifica
    TOURS ||--o{ TOUR_IMAGES : tiene

    ACCOMMODATIONS |o--o{ BOOKING_REQUESTS : recibe
    TOURS |o--o{ BOOKING_REQUESTS : recibe
```

### 3.2. Entidades y reglas de integridad

El modelo relacional contiene **exactamente 15 tablas**. Las principales reglas aprobadas son:

- Usuarios `TOURIST` y `ADMIN`; correos únicos y permisos aplicados por el backend.
- Categorías compartidas por atractivos y tours mediante relaciones N:M.
- Galerías de imágenes para atractivos, alojamientos y tours, con máximo una imagen principal por entidad.
- Solicitudes de reserva asociadas **a un alojamiento o a un tour, nunca a ambos**. El estado inicial es `PENDING` y solo admite transición a `CONFIRMED` o `REJECTED` mediante una operación administrativa atómica.
- Para alojamientos, la salida debe ser posterior a la entrada; para tours se requiere solo la fecha de actividad y `end_date` es `NULL`.
- Los recorridos turísticos pertenecen a usuarios registrados y pueden repetir atractivos en posiciones distintas.
- Los elementos desactivados se excluyen de nuevas operaciones públicas cuando corresponda, preservando las referencias históricas.

**Diccionario de datos consolidado (diseño, no DDL ejecutado)**

| Tabla | PK / claves de relación | Atributos representativos y tipos conceptuales |
|---|---|---|
| `users` | `id` UUID | `email` VARCHAR único, `password_hash` VARCHAR, `role` VARCHAR, `is_active` BOOLEAN |
| `categories` | `id` UUID | `name` VARCHAR, `slug` VARCHAR único |
| `attractions` | `id` UUID | `name` VARCHAR, `description` TEXT, `latitude/longitude` DECIMAL, `is_active` BOOLEAN |
| `attraction_categories` | (`attraction_id`, `category_id`) UUID | Dos FK; combinación única |
| `attraction_images` | `id` UUID, FK `attraction_id` | `image_url` VARCHAR, `is_primary` BOOLEAN, `display_order` INTEGER |
| `accommodations` | `id` UUID | `accommodation_type` VARCHAR, `address` VARCHAR, `contact` VARCHAR, `is_active` BOOLEAN |
| `amenities` | `id` UUID | `name` VARCHAR único |
| `accommodation_amenities` | (`accommodation_id`, `amenity_id`) UUID | Dos FK; combinación única |
| `accommodation_images` | `id` UUID, FK `accommodation_id` | `image_url` VARCHAR, `is_primary` BOOLEAN, `display_order` INTEGER |
| `tours` | `id` UUID | `itinerary` TEXT, `duration_minutes` INTEGER, `meeting_point` VARCHAR |
| `tour_categories` | (`tour_id`, `category_id`) UUID | Dos FK; combinación única |
| `tour_images` | `id` UUID, FK `tour_id` | `image_url` VARCHAR, `is_primary` BOOLEAN, `display_order` INTEGER |
| `booking_requests` | `id` UUID, FK opcionales a alojamiento/tour | `contact_email` VARCHAR, `start_date/end_date` DATE, `status` VARCHAR |
| `travel_plans` | `id` UUID, FK `user_id` | `name` VARCHAR, `created_at/updated_at` TIMESTAMP |
| `travel_plan_items` | `id` UUID, FK `travel_plan_id` y `attraction_id` | `day_number/item_order` INTEGER |

La cardinalidad y el resto de campos se describen en el DER y en las fichas de las 15 entidades de [`docs/data/data-model.md`](docs/data/data-model.md#3-diccionario-de-datos). Los tamaños de `VARCHAR`, decisiones de `TIMESTAMP` con zona horaria y valores por defecto físicos se concretarán al escribir migraciones; no se inventan DDL o índices ya aplicados.

**Migraciones previstas:** versionado incremental de cambios de esquema, orden de creación según FK, migraciones reversibles cuando sea seguro y verificación en base de pruebas independiente. Antes de ejecutar una migración destructiva habrá evaluación de impacto y aprobación; no existen migraciones ejecutadas en la primera entrega.

## 4. Especificación de la API

API **REST/JSON** desarrollada en **Go (Golang) con Chi v5**, bajo el prefijo `/api/v1`. Permite consultar atractivos turísticos, registrar solicitudes de reserva y gestionar su estado desde el panel administrativo.

**Convenciones generales:**

- **Autenticación:** los endpoints públicos de consulta y solicitud de reserva no requieren iniciar sesión. Las operaciones administrativas requieren un usuario autenticado con rol `ADMIN`. El mecanismo definitivo de autenticación está pendiente de definición; se representa provisionalmente mediante Bearer Token.
- **Errores:** respuestas JSON con los campos `error`, `message` y `details` cuando corresponda. Se utilizan códigos HTTP `400` (validación), `401` (no autenticado), `403` (sin permisos), `404` (recurso inexistente), `409` (conflicto) y `500` (error interno).
- **Validación:** el backend verifica formatos, campos obligatorios, reglas de negocio y permisos antes de persistir información.
- **Reservas:** no se procesan pagos ni se confirma disponibilidad en tiempo real. Toda solicitud nueva se registra en estado `PENDING`.
- **Seguridad:** se contemplan HTTPS, validación de entradas, control de acceso y rate limiting, de acuerdo con la sección 2.5.
- **Infraestructura prevista:** backend Go y PostgreSQL a desplegar mediante Coolify en el VPS aprobado; despliegue aún no realizado.
- **Base URL:** pendiente de despliegue y configuración del dominio.
- **Versión:** `v1`.
- **Formato:** JSON.

A continuación se resumen las **4 operaciones** del contrato, especificadas mediante **OpenAPI 3.0.3**. Las 3 primeras de la lista se aprobaron en la Entrega 1 y la consulta de alojamientos en la Entrega 2 (D-E2-01):

1. `GET /api/v1/attractions` — Consultar atractivos turísticos.
2. `POST /api/v1/booking-requests` — Registrar solicitudes de reserva.
3. `PATCH /api/v1/booking-requests/{id}/status` — Confirmar o rechazar una solicitud (solo `ADMIN`).
4. `GET /api/v1/accommodations` — Consultar los alojamientos activos para iniciar una solicitud.

**Resumen de operaciones documentadas**

| Método y ruta | Acceso | Entrada | Resultado esperado | Errores representativos |
|---|---|---|---|---|
| `GET /api/v1/attractions` | Público | `q`, `category`, `page`, `limit` | `200` con colección paginada de atractivos activos | `400` parámetros inválidos, `500` error interno |
| `POST /api/v1/booking-requests` | Público | Tipo de recurso por referencia exclusiva a alojamiento o tour; contacto, fechas y participantes | `201`, identificador y `PENDING` | `400` validación, `404` recurso ausente/inactivo, `500` error interno |
| `PATCH /api/v1/booking-requests/{id}/status` | Solo `ADMIN` | UUID y nuevo estado `CONFIRMED` o `REJECTED` | `200` estado actualizado de manera atómica | `400`, `401`, `403`, `404`, `409`, `500` |
| `GET /api/v1/accommodations` | Público | `type`, `locality` (opcionales) | `200` con los alojamientos activos: demo con solicitud habilitada y reales del directorio con `official_url` y `verified_at` (SPEC-EF-04) | `500` error interno |
| `GET /api/v1/categories` | Público | — | `200` con todas las categorías (`name`, `slug`) ordenadas por nombre (D-EF-04) | `500` error interno |
| `POST /api/v1/auth/login` | Público | `email`, `password` | `200` con un JWT con expiración (D-EF-01, D-EF-02) | `400` validación, `401` credenciales no válidas, `500` |
| `GET /api/v1/booking-requests` | Solo `ADMIN` | `status`, `service_type`, `from`, `to`, `page`, `limit` | `200` con solicitudes paginadas, contacto y observaciones (D-EF-02) | `400`, `401`, `403`, `500` |

**Contrato canónico:** [`docs/api/openapi.yaml`](docs/api/openapi.yaml). Contiene las estructuras de datos, parámetros, códigos de respuesta, ejemplos y validaciones de las siete operaciones anteriores. Las tres últimas se añadieron en la Entrega Final ([SPEC-EF-00](docs/specs/final-00-decisiones.md)); las siete están implementadas en `backend/` (F3, F5 y F6). El bloque YAML de esta sección es una copia exacta de ese archivo: ante cualquier cambio se modifica primero el archivo canónico y después se replica aquí.

El contrato de solicitud usa `oneOf` para representar que se solicita exactamente un alojamiento o un tour, y define un formato común para errores. Estas precisiones no incorporan nuevas rutas ni modifican las reglas de negocio. La documentación ampliada y el detalle de las correcciones están en [`docs/api/api-reference.md`](docs/api/api-reference.md).

**Contrato OpenAPI 3.0.3 (copia exacta de `docs/api/openapi.yaml`)**

```yaml
openapi: 3.0.3

# Fuente canónica del contrato REST API de Descubre Barquisimeto (corrección CC-6).
# README.md §4 reproduce este archivo de forma exacta; ante cualquier cambio,
# se edita este archivo y se sincroniza la copia del README.
# Origen: prompts.md §4, Prompt 1 — Diseño y documentación del contrato REST API.
# Diferencias respecto del contrato inicial del README: docs/api/api-reference.md §7.
# Estado: contrato de siete operaciones. GET /accommodations se incorporó en la
# Entrega 2 (decisión D-E2-01, aprobada; docs/specs/entrega-2-solicitud-alojamiento.md).
# Entrega Final (F1): GET /categories, POST /auth/login y GET /booking-requests
# (D-EF-02 y D-EF-04, aprobadas; docs/specs/final-00-decisiones.md). AttractionImage
# admite rutas relativas e incluye la atribución de la foto (D-EF-11 y D-EF-12, aprobadas).
# SPEC-EF-04 (D-EF-17 a D-EF-24, aprobadas): AccommodationSummary incluye los campos del
# directorio de alojamientos reales, GET /accommodations admite filtros opcionales y
# POST /booking-requests solo acepta alojamientos en SOLICITUD_HABILITADA.
# Implementadas en backend/ las siete operaciones: GET /accommodations y
# POST /booking-requests (Entrega 2); GET /attractions y GET /categories (F3);
# POST /auth/login (F5); GET /booking-requests y PATCH /booking-requests/{id}/status (F6).
# Nada desplegado.

info:
  title: Descubre Barquisimeto API
  version: 1.1.0
  description: >
    API REST para catálogo turístico y gestión de reservas.
    Documenta las tres operaciones aprobadas en la entrega 1, la consulta
    mínima de alojamientos activos aprobada en la entrega 2 (D-E2-01) y las
    operaciones del MVP final: categorías, login administrativo y listado
    administrativo de solicitudes (D-EF-02, D-EF-04).
    No incluye pagos ni disponibilidad en tiempo real.

servers:
  - url: /api/v1

components:
  securitySchemes:
    BearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
      description: >
        Token JWT HS256 emitido por POST /auth/login, con expiración de 8 horas
        (ADR-P01 aceptada, D-EF-01). Solo usuarios con rol ADMIN activos.
        Sin token o con un token inválido, expirado o de un usuario desactivado
        la API responde 401; con un rol distinto de ADMIN, 403.

  schemas:
    Error:
      type: object
      required: [error, message]
      description: >
        Formato estándar de error. Los valores de `error` mostrados en los
        ejemplos son ilustrativos; el catálogo de códigos está pendiente (A17).
      properties:
        error:
          type: string
          example: VALIDATION_ERROR
        message:
          type: string
        details:
          type: object
          additionalProperties: true

    Category:
      type: object
      properties:
        name: { type: string }
        slug: { type: string }

    AttractionImage:
      type: object
      properties:
        image_url:
          type: string
          format: uri-reference
          description: >
            Ruta relativa al sitio (por ejemplo /images/attractions/obelisco.jpg)
            o URL absoluta (D-EF-11).
        is_primary: { type: boolean }
        display_order: { type: integer }
        author:
          type: string
          nullable: true
          description: Autor de la fotografía, tal como exige su licencia (D-EF-12).
        license:
          type: string
          nullable: true
          description: Licencia, por ejemplo "CC BY-SA 4.0" (D-EF-12).
        source_url:
          type: string
          format: uri
          nullable: true
          description: Página de origen de la fotografía y de su licencia (D-EF-12).

    Pagination:
      type: object
      required: [page, limit, total, total_pages]
      properties:
        page: { type: integer }
        limit: { type: integer }
        total: { type: integer }
        total_pages: { type: integer }

    Attraction:
      type: object
      properties:
        id: { type: string, format: uuid }
        name: { type: string }
        description: { type: string }
        location: { type: string }
        latitude: { type: number, nullable: true }
        longitude: { type: number, nullable: true }
        categories:
          type: array
          items:
            $ref: "#/components/schemas/Category"
        images:
          type: array
          items:
            $ref: "#/components/schemas/AttractionImage"

    AccommodationSummary:
      type: object
      description: >
        Vista pública mínima de un alojamiento activo (D-E2-01). Con
        listing_mode SOLICITUD_HABILITADA admite solicitudes; con DIRECTORIO es
        una ficha informativa de un establecimiento real verificado en su fuente
        oficial, sin solicitudes (SPEC-EF-04, D-EF-17). No expone contacto,
        coordenadas, imágenes, servicios, precios, disponibilidad, is_active,
        slug ni la referencia de autorización.
      required: [id, name, accommodation_type, address, description, listing_mode, is_demo,
                 locality, zone, official_url, verified_at, verification_method]
      properties:
        id: { type: string, format: uuid }
        name: { type: string }
        accommodation_type:
          $ref: "#/components/schemas/AccommodationType"
        address: { type: string, nullable: true }
        description: { type: string, nullable: true }
        listing_mode:
          $ref: "#/components/schemas/ListingMode"
        is_demo:
          type: boolean
          description: Datos sintéticos de demostración (D-EF-21)
        locality: { type: string, nullable: true, example: Barquisimeto }
        zone:
          type: string
          nullable: true
          description: Zona aproximada tal como la publica la fuente oficial
        official_url:
          type: string
          format: uri
          nullable: true
          description: Sitio oficial del establecimiento (obligatorio en DIRECTORIO)
        verified_at:
          type: string
          format: date
          nullable: true
          description: >
            Fecha de la última verificación. Un alojamiento real con más de 12
            meses no se lista ni admite solicitudes (D-EF-20). null en los demo.
        verification_method:
          type: string
          nullable: true
          enum: [SITIO_OFICIAL, CONTACTO_DIRECTO]

    AccommodationType:
      type: string
      enum: [HOTEL, POSADA, APARTAHOTEL, APARTAMENTO, CASA_VACACIONAL, ALQUILER_TEMPORAL, OTRO]

    ListingMode:
      type: string
      enum: [DIRECTORIO, SOLICITUD_HABILITADA]

    BookingRequestBase:
      type: object
      description: Campos comunes a las solicitudes de alojamiento y de tour.
      required:
        - contact_name
        - contact_email
        - start_date
        - people_count
      properties:
        contact_name:
          type: string
          minLength: 1
        contact_email:
          type: string
          format: email
        contact_phone: { type: string }
        start_date:
          type: string
          format: date
        people_count:
          type: integer
          minimum: 1
        observations: { type: string }

    AccommodationBookingRequest:
      description: >
        Solicitud de alojamiento. Requiere accommodation_id y end_date;
        end_date debe ser posterior a start_date (regla validada por el backend).
        tour_id debe omitirse o ser null.
      allOf:
        - $ref: "#/components/schemas/BookingRequestBase"
        - type: object
          required:
            - accommodation_id
            - end_date
          properties:
            accommodation_id:
              type: string
              format: uuid
            tour_id:
              type: string
              format: uuid
              nullable: true
              enum: [null]
            end_date:
              type: string
              format: date

    TourBookingRequest:
      description: >
        Solicitud de tour. Requiere tour_id. accommodation_id y end_date
        deben omitirse o ser null.
      allOf:
        - $ref: "#/components/schemas/BookingRequestBase"
        - type: object
          required:
            - tour_id
          properties:
            tour_id:
              type: string
              format: uuid
            accommodation_id:
              type: string
              format: uuid
              nullable: true
              enum: [null]
            end_date:
              type: string
              format: date
              nullable: true
              enum: [null]

    BookingRequestCreate:
      description: >
        Se informa exactamente uno entre accommodation_id y tour_id.
        Los alojamientos requieren end_date posterior a start_date.
        Para tours, end_date debe omitirse o ser null.
      oneOf:
        - $ref: "#/components/schemas/AccommodationBookingRequest"
        - $ref: "#/components/schemas/TourBookingRequest"

    BookingCreated:
      type: object
      properties:
        id: { type: string, format: uuid }
        status:
          type: string
          enum: [PENDING]
        message: { type: string }
        created_at:
          type: string
          format: date-time

    BookingRequestAdmin:
      type: object
      description: Solicitud tal como la ve la administración (D-EF-02).
      required: [id, status, service, contact_name, contact_email, start_date, people_count, created_at]
      properties:
        id: { type: string, format: uuid }
        status:
          type: string
          enum: [PENDING, CONFIRMED, REJECTED]
        service:
          type: object
          required: [type, id, name]
          properties:
            type:
              type: string
              enum: [ACCOMMODATION, TOUR]
            id: { type: string, format: uuid }
            name: { type: string }
        contact_name: { type: string }
        contact_email: { type: string, format: email }
        contact_phone: { type: string, nullable: true }
        start_date: { type: string, format: date }
        end_date: { type: string, format: date, nullable: true }
        people_count: { type: integer }
        observations: { type: string, nullable: true }
        created_at: { type: string, format: date-time }

    LoginRequest:
      type: object
      required: [email, password]
      properties:
        email: { type: string, format: email }
        password: { type: string, minLength: 1 }

    LoginResponse:
      type: object
      required: [access_token, token_type, expires_at]
      properties:
        access_token: { type: string }
        token_type:
          type: string
          enum: [Bearer]
        expires_at: { type: string, format: date-time }

    BookingStatusUpdate:
      type: object
      required: [status]
      additionalProperties: false
      properties:
        status:
          type: string
          enum: [CONFIRMED, REJECTED]

    BookingStatusResponse:
      type: object
      properties:
        id: { type: string, format: uuid }
        status:
          type: string
          enum: [CONFIRMED, REJECTED]
        message: { type: string }

paths:
  /attractions:
    get:
      tags: [Attractions]
      summary: Consultar atractivos turísticos
      description: >
        Retorna atractivos activos de Barquisimeto y alrededores.
        Permite búsqueda por nombre, filtros por categoría y
        paginación. No requiere autenticación. Semántica (D-EF-03):
        q es una coincidencia parcial en el nombre sin distinguir
        mayúsculas; category es el slug de la categoría; ambos se
        combinan con Y; orden estable por nombre e id. Una categoría
        inexistente o una página fuera de rango devuelven data vacío.
      security: []
      parameters:
        - name: q
          in: query
          description: Texto a buscar en el nombre. Vacío equivale a no filtrar.
          schema: { type: string, maxLength: 100 }
        - name: category
          in: query
          description: Slug de la categoría (GET /categories).
          schema: { type: string }
        - name: page
          in: query
          schema:
            type: integer
            minimum: 1
            default: 1
        - name: limit
          in: query
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 20
      responses:
        "200":
          description: Listado paginado de atractivos
          content:
            application/json:
              schema:
                type: object
                properties:
                  data:
                    type: array
                    items:
                      $ref: "#/components/schemas/Attraction"
                  pagination:
                    $ref: "#/components/schemas/Pagination"
              example:
                data:
                  # Registro real del seed (docs/data/attractions-sources.md).
                  # Sin coordenadas verificadas: latitude y longitude son null (D-EF-06).
                  - id: "ae34319c-1dc9-4822-a93a-51847b41d6f3"
                    name: "Obelisco de Barquisimeto"
                    description: "Torre de 75 metros de altura construida en 1952 para conmemorar los 400 años de la fundación de la ciudad. Es uno de los íconos más representativos del estado Lara y tiene ascensor interno y un reloj en su parte superior."
                    location: "Oeste de Barquisimeto"
                    latitude: null
                    longitude: null
                    categories:
                      - name: "Cultural"
                        slug: "cultural"
                      - name: "Histórico"
                        slug: "historico"
                    images:
                      - image_url: "/images/attractions/obelisco-de-barquisimeto.webp"
                        is_primary: true
                        display_order: 0
                        author: "Miguel Ahiezer Salcedo"
                        license: "CC BY-SA 3.0"
                        source_url: "https://commons.wikimedia.org/wiki/File:Obelisco_de_barquisimeto_vista_frontal.jpg"
                pagination:
                  page: 1
                  limit: 20
                  total: 1
                  total_pages: 1
        "400":
          description: Parámetros de consulta inválidos
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: VALIDATION_ERROR
                message: "Los parámetros de consulta no son válidos."
                details:
                  limit: "Debe estar entre 1 y 100."
        "500":
          description: Error interno del servidor
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INTERNAL_ERROR
                message: "Ocurrió un error inesperado. Inténtalo más tarde."

  /categories:
    get:
      tags: [Attractions]
      summary: Consultar categorías
      description: >
        Devuelve todas las categorías (nombre y slug), ordenadas por nombre,
        para construir el filtro del catálogo (D-EF-04). No requiere
        autenticación.
      security: []
      responses:
        "200":
          description: Categorías disponibles
          content:
            application/json:
              schema:
                type: object
                required: [data]
                properties:
                  data:
                    type: array
                    items:
                      $ref: "#/components/schemas/Category"
              example:
                data:
                  - name: "Histórico"
                    slug: "historico"
                  - name: "Religioso"
                    slug: "religioso"
        "500":
          description: Error interno del servidor
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INTERNAL_ERROR
                message: "Ocurrió un error inesperado. Inténtalo más tarde."

  /auth/login:
    post:
      tags: [Auth]
      summary: Iniciar sesión administrativa
      description: >
        Valida correo y contraseña de un usuario ADMIN activo y devuelve un
        token JWT con expiración (D-EF-01, D-EF-02). Ante credenciales
        incorrectas, usuario inexistente o desactivado responde siempre el
        mismo 401, sin revelar si el correo existe.
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: "#/components/schemas/LoginRequest"
            example:
              email: "admin@example.com"
              password: "una-contraseña-larga"
      responses:
        "200":
          description: Sesión iniciada
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/LoginResponse"
              example:
                access_token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
                token_type: Bearer
                expires_at: "2027-01-10T20:00:00Z"
        "400":
          description: Cuerpo inválido
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: VALIDATION_ERROR
                message: "Revisa los datos de acceso."
                details:
                  email: "El correo electrónico es obligatorio."
        "401":
          description: Credenciales no válidas
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INVALID_CREDENTIALS
                message: "Correo o contraseña incorrectos."
        "500":
          description: Error interno del servidor
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INTERNAL_ERROR
                message: "Ocurrió un error inesperado. Inténtalo más tarde."

  /accommodations:
    get:
      tags: [Accommodations]
      summary: Consultar alojamientos activos
      description: >
        Devuelve los alojamientos activos ordenados por nombre, sin paginación:
        los datos demo y los establecimientos reales cuya verificación tiene 12
        meses o menos (SPEC-EF-04 §4.1). Solo los de listing_mode
        SOLICITUD_HABILITADA admiten solicitudes; los de DIRECTORIO se gestionan
        con el propio establecimiento. Los candidatos sin verificar nunca se
        devuelven. No requiere autenticación.
      security: []
      parameters:
        - name: type
          in: query
          required: false
          description: Filtra por tipo de alojamiento
          schema:
            $ref: "#/components/schemas/AccommodationType"
        - name: locality
          in: query
          required: false
          description: Filtra por localidad (coincidencia exacta sin distinguir mayúsculas). Sin resultados → data vacía
          schema: { type: string, maxLength: 80 }
        - name: listing_mode
          in: query
          required: false
          schema:
            $ref: "#/components/schemas/ListingMode"
      responses:
        "200":
          description: Alojamientos activos (lista vacía si no hay ninguno)
          content:
            application/json:
              schema:
                type: object
                required: [data]
                properties:
                  data:
                    type: array
                    items:
                      $ref: "#/components/schemas/AccommodationSummary"
              example:
                data:
                  - id: "8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13"
                    name: "Hotel Crepúsculo Demo"
                    accommodation_type: HOTEL
                    address: "Av. de Prueba 123, Barquisimeto"
                    description: "Hotel ficticio de prueba cercano al centro."
                    listing_mode: SOLICITUD_HABILITADA
                    is_demo: true
                    locality: null
                    zone: null
                    official_url: null
                    verified_at: null
                    verification_method: null
                  - id: "4d808716-f499-4634-8fc5-9cae3356c543"
                    name: "Hotel Jirahara"
                    accommodation_type: HOTEL
                    address: null
                    description: null
                    listing_mode: DIRECTORIO
                    is_demo: false
                    locality: Barquisimeto
                    zone: Nueva Segovia
                    official_url: "https://www.jiraharahotel.com.ve/"
                    verified_at: "2026-12-18"
                    verification_method: SITIO_OFICIAL
        "400":
          description: Filtro fuera de dominio
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: VALIDATION_ERROR
                message: "Los parámetros de consulta no son válidos."
                details:
                  listing_mode: "Debe ser DIRECTORIO o SOLICITUD_HABILITADA."
        "500":
          description: Error interno del servidor
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INTERNAL_ERROR
                message: "Ocurrió un error inesperado. Inténtalo más tarde."

  /booking-requests:
    get:
      tags: [Booking Requests]
      summary: Consultar solicitudes (administración)
      description: >
        Lista las solicitudes para la bandeja administrativa con sus datos de
        contacto y observaciones (D-EF-02). Filtros opcionales combinables;
        from y to se aplican a start_date de forma inclusiva. Orden por fecha
        de creación descendente. Solo ADMIN.
      security:
        - BearerAuth: []
      parameters:
        - name: status
          in: query
          schema:
            type: string
            enum: [PENDING, CONFIRMED, REJECTED]
        - name: service_type
          in: query
          schema:
            type: string
            enum: [ACCOMMODATION, TOUR]
        - name: from
          in: query
          description: Fecha mínima de start_date (inclusiva).
          schema: { type: string, format: date }
        - name: to
          in: query
          description: Fecha máxima de start_date (inclusiva). No puede ser anterior a from.
          schema: { type: string, format: date }
        - name: page
          in: query
          schema:
            type: integer
            minimum: 1
            default: 1
        - name: limit
          in: query
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 20
      responses:
        "200":
          description: Listado paginado de solicitudes
          content:
            application/json:
              schema:
                type: object
                required: [data, pagination]
                properties:
                  data:
                    type: array
                    items:
                      $ref: "#/components/schemas/BookingRequestAdmin"
                  pagination:
                    $ref: "#/components/schemas/Pagination"
              example:
                data:
                  - id: "b49ecb72-8a34-4cb2-82a9-bd2c2a9c0f31"
                    status: PENDING
                    service:
                      type: ACCOMMODATION
                      id: "8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13"
                      name: "Hotel Crepúsculo Demo"
                    contact_name: "Visitante de ejemplo"
                    contact_email: "visitante@example.com"
                    contact_phone: null
                    start_date: "2027-01-10"
                    end_date: "2027-01-12"
                    people_count: 2
                    observations: null
                    created_at: "2026-12-14T15:00:00Z"
                pagination:
                  page: 1
                  limit: 20
                  total: 1
                  total_pages: 1
        "400":
          description: Parámetros de consulta inválidos
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: VALIDATION_ERROR
                message: "Los parámetros de consulta no son válidos."
                details:
                  to: "Debe ser igual o posterior a from."
        "401":
          description: Autenticación requerida
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: AUTHENTICATION_REQUIRED
                message: "Debes iniciar sesión para realizar esta operación."
        "403":
          description: El usuario no tiene rol ADMIN
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: FORBIDDEN
                message: "No tienes permisos para gestionar solicitudes."
        "500":
          description: Error interno del servidor
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INTERNAL_ERROR
                message: "Ocurrió un error inesperado. Inténtalo más tarde."
    post:
      tags: [Booking Requests]
      summary: Registrar solicitud de reserva
      description: >
        Permite solicitar alojamiento o tour sin registrarse.
        Valida que el servicio esté activo, los datos de contacto,
        la cantidad de personas y las fechas correspondientes.
        Crea una solicitud en estado PENDING.
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: "#/components/schemas/BookingRequestCreate"
            examples:
              alojamiento:
                value:
                  accommodation_id: "8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13"
                  contact_name: "María González"
                  contact_email: "maria@example.com"
                  start_date: "2026-12-15"
                  end_date: "2026-12-18"
                  people_count: 2
              tour:
                value:
                  tour_id: "a2b4569c-15d3-49c7-b6fa-980c35e0ab12"
                  contact_name: "Carlos Pérez"
                  contact_email: "carlos@example.com"
                  start_date: "2026-12-16"
                  people_count: 3
      responses:
        "201":
          description: Solicitud registrada correctamente
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/BookingCreated"
              example:
                id: "b49ecb72-8a34-4cb2-82a9-bd2c2a9c0f31"
                status: PENDING
                message: "Tu solicitud fue recibida correctamente."
                created_at: "2026-12-10T14:30:00Z"
        "400":
          description: Datos inválidos o fechas inconsistentes
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              examples:
                fechas_invalidas:
                  value:
                    error: VALIDATION_ERROR
                    message: "La fecha de salida debe ser posterior a la fecha de entrada."
                    details:
                      end_date: "Debe ser posterior a start_date."
                dos_servicios:
                  value:
                    error: VALIDATION_ERROR
                    message: "La solicitud debe referirse a un alojamiento o a un tour, no a ambos."
                    details:
                      accommodation_id: "Excluyente con tour_id."
                      tour_id: "Excluyente con accommodation_id."
        "404":
          description: >
            Alojamiento o tour inexistente o inactivo, alojamiento en modo
            DIRECTORIO o alojamiento real con verificación vencida (D-EF-22)
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: SERVICE_NOT_AVAILABLE
                message: "El servicio solicitado no admite solicitudes nuevas."
        "500":
          description: Error interno del servidor
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INTERNAL_ERROR
                message: "Ocurrió un error inesperado. Inténtalo más tarde."

  /booking-requests/{id}/status:
    patch:
      tags: [Booking Requests]
      summary: Confirmar o rechazar solicitud
      description: >
        Permite a un administrador cambiar una solicitud PENDING
        a CONFIRMED o REJECTED. Los estados finales son inmutables.
        La actualización debe ser atómica para evitar conflictos
        entre administradores.
      security:
        - BearerAuth: []
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
            format: uuid
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: "#/components/schemas/BookingStatusUpdate"
            example:
              status: CONFIRMED
      responses:
        "200":
          description: Estado actualizado correctamente
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/BookingStatusResponse"
              example:
                id: "b49ecb72-8a34-4cb2-82a9-bd2c2a9c0f31"
                status: CONFIRMED
                message: "La solicitud fue confirmada correctamente."
        "400":
          description: Estado solicitado inválido
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: VALIDATION_ERROR
                message: "El estado solicitado no es válido."
                details:
                  status: "Valores permitidos: CONFIRMED, REJECTED."
        "401":
          description: Autenticación requerida
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: AUTHENTICATION_REQUIRED
                message: "Debes iniciar sesión para realizar esta operación."
        "403":
          description: El usuario no tiene rol ADMIN
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: FORBIDDEN
                message: "No tienes permisos para gestionar solicitudes."
        "404":
          description: Solicitud inexistente
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: NOT_FOUND
                message: "La solicitud indicada no existe."
        "409":
          description: Solicitud ya resuelta o transición inválida
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INVALID_STATUS_TRANSITION
                message: "La solicitud ya fue resuelta."
                details:
                  current_status: CONFIRMED
                  requested_status: REJECTED
        "500":
          description: Error interno del servidor
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
              example:
                error: INTERNAL_ERROR
                message: "Ocurrió un error inesperado. Inténtalo más tarde."
```

**Decisiones pendientes antes de implementar HU-001:** semántica del parámetro `q`, representación de categoría (ID o slug), orden estable para paginación y combinación de filtros. Para HU-003 también falta definir el contrato de consulta y filtrado administrativo; en la Entrega 1 no se agregó una cuarta ruta. La única operación añadida después es `GET /api/v1/accommodations` (Entrega 2, D-E2-01).

**Autenticación:** el acceso administrativo necesita identidad y rol `ADMIN`. Desde la Entrega Final, `BearerAuth` es un JWT HS256 emitido por `POST /api/v1/auth/login` (D-EF-11).

**Estado (Entrega Final):** las **siete operaciones** del contrato están **implementadas** en `backend/`:

- `GET /accommodations`
- `GET /attractions`
- `GET /categories`
- `POST /booking-requests`
- `POST /auth/login`
- `GET /booking-requests`
- `PATCH /booking-requests/{id}/status`

Ninguna está desplegada. *Estado en la Entrega 2: solo las dos primeras.*

**Incorporación de `GET /api/v1/accommodations` (D-E2-01):** se implementó primero como propuesta separada. Tras la aprobación humana se incorporó a este contrato canónico, después de contrastarla con el handler, con la respuesta real y con el consumo de Next.js. Los demás endpoints no cambiaron. La operación expone solo los alojamientos activos y los 5 campos públicos que usa el selector. La prueba de integración `TestListAccommodations_ReturnsOnlyActive` comprueba ambas cosas.

## 5. Historias de Usuario

Se documentan **exactamente 3 historias de usuario principales** de Descubre Barquisimeto, siguiendo el formato **Como / Quiero / Para** y criterios de aceptación verificables.

> **Entrega 2:** estas 3 historias son las **imprescindibles del MVP final**: descubrir, solicitar y resolver. **HU-002 funciona para alojamientos**; HU-001 y HU-003 están pendientes. La relación con los tickets y los tickets que faltan está en [`tickets/README.md` §7](docs/delivery/tickets/README.md#7-mvp-final-historias-imprescindibles-y-estado-tras-la-entrega-2).

### HU-001 — Exploración de atractivos turísticos

**Como** visitante de Descubre Barquisimeto,  
**Quiero** explorar, buscar y filtrar los atractivos turísticos de Barquisimeto y sus alrededores,  
**Para** descubrir lugares de interés y planificar las actividades de mi visita.

**Criterios de aceptación**

- El visitante puede explorar atractivos turísticos sin registrarse.
- El sistema muestra únicamente atractivos activos.
- El visitante puede buscar atractivos por nombre.
- El visitante puede filtrar atractivos por categoría.
- Los resultados muestran nombre, descripción, ubicación y fotografías disponibles.
- El sistema permite consultar resultados paginados.
- Cuando no existen coincidencias, se muestra un mensaje informativo sin presentar un error técnico.

**Escenarios de uso**

1. **Exploración general:** el visitante accede al catálogo y visualiza los atractivos turísticos disponibles.
2. **Búsqueda por interés:** el visitante selecciona la categoría «Histórico» y obtiene los atractivos correspondientes.
3. **Búsqueda sin resultados:** el visitante introduce un término que no tiene coincidencias y recibe un mensaje claro.

**Indicadores de éxito propuestos**

- Los visitantes pueden completar una búsqueda sin autenticarse.
- Los filtros muestran resultados coherentes con la categoría seleccionada.
- Los escenarios principales cuentan con pruebas funcionales satisfactorias.

**Requisitos previos a la implementación (pendientes):** semántica exacta del parámetro `q`, identificación de categorías por `id` o `slug`, criterio de ordenación estable para la paginación y comportamiento de los filtros combinados.

### HU-002 — Solicitud de reserva de alojamiento o tour

**Como** visitante de Descubre Barquisimeto,  
**Quiero** enviar una solicitud de reserva para un alojamiento o tour,  
**Para** manifestar mi interés y permitir que la agencia gestione y confirme mi solicitud.

**Criterios de aceptación**

- El visitante puede solicitar una reserva sin registrarse ni iniciar sesión.
- El visitante puede seleccionar un alojamiento o tour activo.
- El formulario solicita nombre, correo electrónico, fecha y cantidad de personas.
- El teléfono y las observaciones son opcionales.
- Para alojamientos, se requieren fecha de entrada y salida, y la salida debe ser posterior a la entrada.
- Para tours, solamente se requiere la fecha prevista de realización.
- El sistema valida los datos obligatorios y muestra mensajes claros cuando existen errores.
- Al enviar una solicitud válida, el sistema la registra con estado `PENDING`.
- El visitante recibe un mensaje de recepción y un número de referencia.
- La recepción de la solicitud **no implica disponibilidad confirmada ni genera un pago**.

**Escenarios de uso**

1. **Solicitud de alojamiento:** el visitante selecciona una posada, indica fechas de entrada y salida, cantidad de personas y datos de contacto. Al enviar el formulario, recibe un identificador y la solicitud queda en `PENDING`.
2. **Solicitud de tour:** el visitante selecciona una experiencia, informa fecha, participantes y contacto. La agencia recibirá la solicitud para gestionarla.
3. **Validación de fechas incorrectas:** una salida anterior a la entrada genera un error comprensible y no se registra la solicitud.
4. **Servicio no disponible:** si el alojamiento o tour está desactivado, el sistema informa que no admite solicitudes nuevas.

**Indicadores de éxito propuestos**

- Las solicitudes válidas se registran en PostgreSQL con estado `PENDING`.
- Cada solicitud registrada devuelve un identificador único.
- Las validaciones impiden registrar fechas incorrectas o dos servicios en una misma solicitud.
- Los visitantes pueden completar el proceso sin autenticarse.
- Los escenarios de éxito y error cuentan con pruebas funcionales satisfactorias.

**Relación con el proyecto:** F04 — Solicitudes de reserva; `POST /api/v1/booking-requests`; entidad `booking_requests`. **Prioridad:** pendiente de definir.

**Pendientes de definición:** formato del número de referencia, comportamiento ante fechas pasadas y mecanismo de comunicación posterior con el visitante. No se asume ningún mecanismo de notificación.

### HU-003 — Gestión de solicitudes de reserva

**Como** administrador de la agencia de turismo,  
**Quiero** consultar, filtrar y gestionar las solicitudes de reserva recibidas,  
**Para** confirmar o rechazar las solicitudes de alojamientos y tours y mantener actualizado su estado.

**Criterios de aceptación**

- El administrador debe iniciar sesión para acceder al panel de gestión.
- Únicamente los usuarios con rol `ADMIN` pueden consultar y gestionar solicitudes.
- Se muestran identificador, servicio solicitado, fechas, cantidad de personas y estado.
- El administrador puede filtrar por estado, tipo de servicio y fechas.
- Puede consultar los datos de contacto y observaciones de cada solicitud.
- Las solicitudes nuevas se muestran inicialmente en `PENDING`.
- Una solicitud `PENDING` puede pasar a `CONFIRMED` o `REJECTED`.
- Las solicitudes `CONFIRMED` o `REJECTED` no admiten cambios posteriores.
- Ante cambios simultáneos de administradores, solo la primera actualización válida se aplica.
- El sistema informa los errores sin modificar indebidamente los datos registrados.

**Escenarios de uso**

1. **Consulta de pendientes:** el administrador accede al panel y filtra por `PENDING`.
2. **Confirmación:** el administrador revisa la solicitud y la confirma; el estado pasa a `CONFIRMED`.
3. **Rechazo:** el administrador rechaza una solicitud pendiente y el estado pasa a `REJECTED`.
4. **Solicitud resuelta:** si intenta modificar una solicitud finalizada, el sistema impide el cambio e informa el conflicto.
5. **Acceso no autorizado:** un usuario con rol `TOURIST` recibe una respuesta de acceso denegado al intentar operar funciones administrativas.

**Indicadores de éxito propuestos**

- Los administradores pueden consultar y filtrar solicitudes registradas.
- Las transiciones válidas se guardan correctamente en PostgreSQL.
- Se impiden las transiciones desde estados finales.
- Los usuarios sin rol `ADMIN` no pueden gestionar reservas.
- Las actualizaciones concurrentes no generan estados contradictorios.
- Los principales escenarios cuentan con pruebas funcionales y de integración.

**Relación con el proyecto:** F05 — Gestión de solicitudes por la agencia; `PATCH /api/v1/booking-requests/{id}/status`; entidad `booking_requests`. **Prioridad:** pendiente de definir.

> La historia HU-003 incluye consulta y filtrado de solicitudes. La sección 4 documenta solo tres endpoints representativos, por lo que no se incorpora aquí un contrato adicional de API.

**Validación cruzada de las historias con escenarios Given / When / Then**

```gherkin
# HU-001 — Exploración pública
Scenario: Consulta sin coincidencias
  Given que el catálogo público contiene atractivos activos
  When el visitante busca un término sin coincidencias
  Then la interfaz informa que no se encontraron resultados
  And no exige autenticación

# HU-002 — Solicitud pública
Scenario: Solicitud válida de alojamiento
  Given que el alojamiento seleccionado está activo
  When un visitante envía contacto, participantes y fechas válidas
  Then la solicitud se registra con estado PENDING
  And recibe un identificador de referencia
  And el sistema no confirma disponibilidad ni cobra dinero

Scenario: Fechas de alojamiento inválidas
  Given que el visitante solicita un alojamiento
  When la salida es anterior o igual a la entrada
  Then la solicitud es rechazada por validación
  And no se crea registro en la base de datos

# HU-003 — Administración
Scenario: Un administrador confirma una solicitud pendiente
  Given que un ADMIN autenticado consulta una solicitud PENDING
  When solicita cambiar su estado a CONFIRMED
  Then se realiza una única actualización válida
  And la solicitud queda en estado final CONFIRMED

Scenario: Intento de modificación de solicitud resuelta
  Given que una solicitud ya está REJECTED
  When un ADMIN intenta pasarla a CONFIRMED
  Then la API responde un conflicto 409
  And no modifica el estado previamente registrado
```

Los escenarios son una **traducción documental de los criterios acordados**, no archivos `.feature`. En la Entrega Final, sus criterios se verifican con las pruebas de integración y E2E listadas en [`testing-strategy.md`](docs/architecture/testing-strategy.md).

**Matriz de trazabilidad**

| Historia | Funciones relacionadas | API incluida en los 3 endpoints | Datos y verificación esperada |
|---|---|---|---|
| HU-001 | F01 | `GET /api/v1/attractions` | `attractions`, `categories`, `attraction_categories`, `attraction_images`; filtros y paginación |
| HU-002 | F04 (apoyada en F02/F03) | `POST /api/v1/booking-requests` | `booking_requests`, `accommodations`, `tours`; validaciones y `PENDING` |
| HU-003 | F05 | `PATCH /api/v1/booking-requests/{id}/status` | `booking_requests`; permisos, transición atómica y 409 |

**Brecha documentada (Entrega 1), resuelta en la Entrega Final:** la consulta y el filtrado del panel de HU-003 no tenían contrato. SPEC-EF-02 añadió `GET /api/v1/booking-requests` y `POST /api/v1/auth/login` al contrato canónico antes de implementarlos.

## 6. Tickets de Trabajo

La primera entrega documenta **tres tickets representativos** (frontend, backend y base de datos), no el backlog completo del MVP. Las prioridades, estimaciones y asignaciones de sprint permanecen pendientes.

> **Estado tras la Entrega Final:**
>
> - TICKET-001, TICKET-002, TICKET-004, TICKET-005, TICKET-006, TICKET-007 y TICKET-008 están **implementados**.
> - TICKET-003 es parcial a propósito: implementa las 8 de las 15 tablas que necesita el MVP. Además, el directorio de alojamientos (SPEC-EF-04) añade `accommodation_candidates` y nuevas columnas en `accommodations` (migraciones `000004` y `000005`).
>
> Detalle en [`tickets/README.md`](docs/delivery/tickets/README.md).

| Ticket | Tipo | Historia principal | Resultado esperado |
|---|---|---|---|
| **TICKET-001 — Catálogo turístico** | Frontend | HU-001 / F01 | Vista de atractivos activos con búsqueda, filtros, paginación y estados de carga/vacío/error. |
| **TICKET-002 — Solicitudes de reserva** | Backend | HU-002 / F04 | `POST /api/v1/booking-requests` en Go/Chi, validaciones y persistencia `PENDING`. |
| **TICKET-003 — Modelo de datos** | Base de datos | Soporte F01–F07 | Migraciones versionadas para las 15 tablas y sus relaciones/restricciones en PostgreSQL. |

### TICKET-001 — Implementación del catálogo turístico

**Alcance:** desarrollar en Next.js y TypeScript el catálogo público de atractivos mediante el consumo de `GET /api/v1/attractions`.

**Criterios principales:** solo mostrar atractivos activos, permitir búsquedas y filtros por categorías, paginar correctamente, mostrar fotografías y datos turísticos y resolver estados de carga, error y ausencia de resultados. No exige autenticación.

**Dependencias:** definición final de búsqueda/paginación, contrato de API y datos de prueba. **Pruebas previstas:** Vitest/React Testing Library para componentes y Playwright para el flujo integrado. No incluye implementar el backend. **Definición de terminado:** [TICKET-001 §10](docs/delivery/tickets/TICKET-001.md#10-definición-de-terminado).

### TICKET-002 — Implementación de solicitudes de reserva

**Alcance:** desarrollar en Go/Chi v5 las capas Controller → Service → Repository para registrar solicitudes públicas mediante `POST /api/v1/booking-requests`.

**Criterios principales:** una referencia exclusiva a alojamiento o tour activo, nombre y correo obligatorios, cantidad de personas positiva, reglas de fecha según el servicio, respuesta `201` con identificador único y estado `PENDING`. Las solicitudes inválidas no se persisten; no se cobran pagos ni se confirma disponibilidad automática.

**Dependencias:** contrato OpenAPI y tablas `booking_requests`, `accommodations` y `tours`. **Pruebas previstas:** `testing`, `httptest` e integración contra PostgreSQL aislado. No incluye el endpoint administrativo `PATCH`. **Definición de terminado:** [TICKET-002 §10](docs/delivery/tickets/TICKET-002.md#10-definición-de-terminado).

### TICKET-003 — Implementación del modelo de datos PostgreSQL

**Alcance:** crear migraciones versionadas para las 15 tablas aprobadas, con claves primarias y foráneas, índices y restricciones de integridad.

**Criterios principales:** soportar categorías y servicios N:M, reservar un único alojamiento o tour, controlar fechas y estados, evitar imágenes principales duplicadas y permitir atractivos repetidos en diferentes posiciones del recorrido. Las migraciones deberán ser reproducibles y verificadas en una base de pruebas independiente.

**Dependencias:** DER y diccionario de datos aprobados. **Pruebas previstas:** integración PostgreSQL y verificación de migraciones. No incluye APIs ni interfaces. **Definición de terminado:** [TICKET-003 §11](docs/delivery/tickets/TICKET-003.md#11-definición-de-terminado).

**Proceso de implementación previsto:** especificación aprobada → tests RED → GREEN → REFACTOR → pruebas/guardrails → revisión humana. Los criterios completos, escenarios y definiciones de terminado se encuentran en [`docs/delivery/tickets/`](docs/delivery/tickets/README.md).

**Trabajo aún no cubierto por estos tres tickets:** backend del catálogo y de cambio de estado administrativo, consulta y filtros administrativos, formularios de solicitud, autenticación, mapa, planificador, módulos restantes de alojamientos/tours e infraestructura. Se definirán nuevos tickets conforme se priorice el backlog.

## 7. Pull Requests

**Estado de la primera entrega:** documentación publicada en la rama académica [`feature/entrega1-HPPY`](https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT/tree/feature/entrega1-HPPY), que apunta al mismo commit que `main`. Ambas ramas contienen `README.md`, `prompts.md` y la carpeta `docs/`.

### PR-001 — Documentación inicial de Descubre Barquisimeto

**Estado:** **Pull Request no creado ni requerido**. PR001 es un artefacto documental académico que describe el proceso propuesto de revisión; no hay diferencias que integrar entre ambas ramas.

**Objetivo propuesto:** revisar la documentación de la primera entrega y sus enlaces, incluyendo README y la carpeta `docs/`.

**Validaciones de un eventual PR documental:** revisión de Markdown y enlaces, coherencia de las 15 entidades, tres operaciones OpenAPI, historias y tickets, sintaxis Mermaid y consistencia de estados documentados. La validación de render visual de Mermaid sigue pendiente donde no se haya ejecutado.

Los PR de desarrollo posteriores deberán incluir historia y requisitos de referencia, resumen del cambio, pruebas realmente ejecutadas, revisión de seguridad y aprobación humana antes de integrar. El flujo de CI, guardrails y revisión adversarial está **propuesto**, todavía no implementado.

**Entrega 2:** los cambios del flujo SPEC-E2-01 están en la rama `feature/entrega-2-hppy`.

**Entrega Final:** el trabajo está en la rama `final-project-hppy`, publicada en GitHub. Tiene un commit por fase (F0/F1, F3, F4, F5, F6, F7, F2, F8), seguido de la auditoría, Motion, el directorio de alojamientos y el cierre. **No se ha creado ningún Pull Request:** la entrega se hace con la URL de la rama (opción A, repositorio con acceso al código). Su descripción deberá seguir la plantilla de `pr-process.md` y citar las pruebas de §2.6.

**Documentación detallada:** [plantilla de descripción de Pull Request](docs/delivery/pull-requests/pr-process.md#1-plantilla-de-descripción-de-pull-request), proceso completo en [`docs/delivery/pull-requests/pr-process.md`](docs/delivery/pull-requests/pr-process.md) y estado de PR001 en [`docs/delivery/pull-requests/PR-001.md`](docs/delivery/pull-requests/PR-001.md).
