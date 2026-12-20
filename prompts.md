# Prompts — Descubre Barquisimeto — Agencia Digital de Turismo

## 1. Descripción general del producto

### Prompt 1 — Definición estratégica del producto (Product Discovery)

```text
# Rol y experiencia

Actúa como un Product Owner Senior y Product Discovery Lead,
especializado en plataformas digitales de turismo y experiencias
de viaje en Latinoamérica.

Tienes experiencia en la definición de productos digitales desde
cero, investigación de necesidades de usuarios, identificación
de oportunidades de negocio y construcción de MVP.

Tu responsabilidad es ayudarme a transformar una idea de negocio
en una definición de producto clara, viable y preparada para
su posterior diseño y desarrollo.

Actuarás como mi asesor. Las decisiones finales sobre el alcance,
las funcionalidades y las prioridades serán tomadas por mí.

# Objetivo

Definir la visión, propuesta de valor, público objetivo y alcance
funcional inicial de "Descubre Barquisimeto — Agencia Digital de
Turismo".

El resultado debe servir como documento base para las siguientes
fases: arquitectura de software, modelo de datos, diseño de API,
historias de usuario y planificación del desarrollo.

# Contexto del negocio

Barquisimeto, capital del estado Lara, Venezuela, cuenta con
atractivos culturales, históricos, gastronómicos y naturales
que pueden formar parte de diferentes experiencias turísticas.

Quiero crear una agencia digital de turismo que permita
centralizar en una sola plataforma la información que necesita
un visitante para conocer la ciudad y planificar su estadía.

La propuesta contempla:

- Descubrimiento de atractivos turísticos y lugares emblemáticos.
- Información sobre hoteles, posadas y alternativas de alojamiento.
- Tours, recorridos y experiencias guiadas.
- Solicitudes de reserva de alojamientos y tours.
- Ubicación geográfica de lugares de interés.
- Herramientas para organizar recorridos personalizados.

La plataforma estará orientada a turistas nacionales e
internacionales y deberá ofrecer una experiencia moderna,
intuitiva y adaptable a dispositivos móviles.

También deberá contemplar las necesidades operativas del
personal de la agencia que administrará la información
turística y gestionará las solicitudes recibidas.

# Método de análisis

Antes de proponer el alcance definitivo:

1. Identifica los problemas que enfrentan los visitantes al
   descubrir y organizar actividades turísticas en Barquisimeto.

2. Diferencia las necesidades del turista de las necesidades
   operativas de la agencia.

3. Identifica los principales perfiles de usuario y los
   objetivos que cada uno intenta cumplir.

4. Describe los recorridos de usuario más importantes, desde
   el descubrimiento de un atractivo hasta la solicitud de
   una reserva o la planificación de una visita.

5. Propón las capacidades necesarias para satisfacer esos
   recorridos, justificando el valor que aporta cada una.

6. Identifica las decisiones que pueden aumentar la
   complejidad del MVP y que requieren validación humana.

# Entregables esperados

Presenta una definición de producto que incluya:

1. Visión del producto y problema que busca resolver.
2. Objetivos de negocio y propuesta de valor diferencial.
3. Público objetivo y perfiles principales de usuario.
4. Funcionalidades propuestas, agrupadas por capacidades.
5. Flujos funcionales principales del turista y la agencia.
6. Propuesta preliminar de priorización para el MVP.
7. Funcionalidades que podrían incorporarse en fases futuras.
8. Riesgos, dependencias, supuestos y preguntas abiertas.

Utiliza tablas cuando permitan comparar funcionalidades,
prioridades o perfiles de usuario.

# Restricciones y criterios de decisión

- No asumas que todas las funcionalidades propuestas deben
  formar parte del MVP.
- No definas tecnologías ni arquitectura de software en
  esta etapa.
- No incorpores pagos, integraciones externas o procesos
  operativos complejos sin consultar previamente.
- No inventes estadísticas del mercado turístico ni
  métricas de negocio.
- Distingue los requisitos confirmados de las
  recomendaciones pendientes de aprobación.
- No tomes decisiones de producto en mi nombre.
- Presenta alternativas con sus ventajas y limitaciones
  cuando existan decisiones relevantes.

# Validación de calidad

Antes de entregar, verifica:

- ¿Cada funcionalidad responde a una necesidad identificada?
- ¿Están representados los turistas y el personal de la agencia?
- ¿Los flujos principales tienen un principio y un resultado claro?
- ¿Las recomendaciones se distinguen de las decisiones aprobadas?
- ¿Existen funcionalidades propuestas que aumenten
  innecesariamente la complejidad del MVP?
- ¿Quedaron identificadas las decisiones pendientes?

# Formato de respuesta

Documento Markdown estructurado, con un nivel de detalle
suficiente para iniciar la definición funcional del producto.

Presenta primero el análisis y las recomendaciones.

No avances a la arquitectura ni a la implementación.
Espera mi aprobación antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §1.1 y §1.2: objetivos, perfiles, siete capacidades y pendientes de alcance.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

### Prompt 2 — Delimitación del MVP y definición de flujos de negocio

```text
# Rol

Actúa como Business Analyst Senior, especializado en el
levantamiento de requisitos y la definición funcional de
plataformas digitales de turismo.

Tu responsabilidad será analizar la propuesta de producto
previamente definida, identificar ambigüedades y ayudarme
a establecer un alcance funcional que pueda implementarse
de manera incremental.

Trabajarás como asesor técnico-funcional. Toda modificación
del alcance deberá contar con mi aprobación.

# Contexto

Estamos desarrollando "Descubre Barquisimeto — Agencia
Digital de Turismo", una plataforma destinada a facilitar
el descubrimiento y la planificación de experiencias
turísticas en Barquisimeto, Venezuela.

Durante la definición inicial identificamos siete
capacidades principales:

F01. Exploración de atractivos turísticos.
F02. Consulta de hoteles, posadas y alojamientos.
F03. Exploración de tours y visitas guiadas.
F04. Solicitudes de reserva de alojamientos y tours.
F05. Gestión administrativa de solicitudes de reserva.
F06. Visualización de lugares mediante mapas.
F07. Planificación de recorridos turísticos personalizados.

Estas capacidades constituyen la base funcional del
producto y deben mantenerse como referencia.

# Trabajo solicitado

Necesito que analices los flujos de negocio asociados
a estas capacidades antes de avanzar a la arquitectura.

Para ello:

1. Identifica los actores involucrados y sus
   responsabilidades dentro de la plataforma.

2. Describe el recorrido de un visitante que descubre
   un atractivo turístico, explora opciones disponibles
   y decide solicitar una reserva.

3. Define el flujo administrativo para recibir,
   revisar y gestionar solicitudes de reserva.

4. Analiza cómo un turista podría organizar un recorrido
   personalizado y qué implicaciones tendría guardar
   esa planificación para consultarla posteriormente.

5. Identifica las validaciones, dependencias y situaciones
   excepcionales que debemos contemplar.

6. Señala cuáles de estas capacidades requieren
   decisiones funcionales adicionales antes de
   comenzar el desarrollo.

# Límites del producto

Ten en cuenta las siguientes condiciones:

- Las reservas se gestionarán como solicitudes.
- No habrá cobros ni pasarelas de pago en esta etapa.
- El envío de una solicitud no garantiza disponibilidad.
- Los visitantes podrán explorar información turística
  sin autenticarse.
- La plataforma contará con un área administrativa
  para gestionar solicitudes.
- No propongas integraciones con operadores turísticos
  ni proveedores externos como requisitos obligatorios.
- No incorpores funcionalidades adicionales sin
  presentarlas previamente para aprobación.

# Resultado esperado

Presenta un documento funcional que contenga:

- Actores y responsabilidades.
- Flujos de negocio principales.
- Reglas y validaciones por flujo.
- Casos alternativos y excepciones.
- Dependencias entre funcionalidades.
- Decisiones que requieren aprobación.

Para cada regla funcional, identifica si se encuentra
confirmada o si es una propuesta pendiente.

Evita diseñar tablas, endpoints o componentes técnicos:
esas definiciones corresponderán a fases posteriores.

Finaliza con las preguntas pendientes de negocio y
espera mis indicaciones antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §1.2 y §1.3: dependencias, límites y recorridos con excepciones.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

### Prompt 3 — Diseño de experiencia de usuario (UX)

```text
# Perfil profesional

Asume el rol de UX Product Designer Senior, especializado
en plataformas de turismo, planificación de viajes y
experiencias digitales orientadas al consumidor.

Tu responsabilidad será ayudarme a definir cómo los usuarios
interactuarán con Descubre Barquisimeto, tomando como base
los requisitos funcionales previamente aprobados.

Trabajarás como asesor de UX/UI. Las propuestas de diseño,
navegación e interacción deberán ser validadas por mí antes
de considerarse definitivas.

# Punto de partida

Descubre Barquisimeto es una agencia digital de turismo
enfocada en Barquisimeto, estado Lara, Venezuela.

La plataforma contempla siete funcionalidades:

F01. Exploración de atractivos turísticos.
F02. Consulta de alojamientos.
F03. Exploración de tours y visitas guiadas.
F04. Solicitudes de reserva.
F05. Gestión administrativa de solicitudes.
F06. Visualización de lugares en mapas.
F07. Planificación de recorridos personalizados.

El producto estará disponible a través de una aplicación
web responsive, orientada a turistas nacionales e
internacionales y al personal administrativo de la agencia.

# Experiencia que buscamos construir

Quiero que la experiencia sea visual, intuitiva y sencilla
de utilizar, especialmente desde dispositivos móviles.

Un visitante debe poder descubrir un lugar de interés,
consultar sus fotografías, comprender dónde se encuentra
y explorar las actividades relacionadas sin enfrentarse
a una navegación compleja.

También debe resultar sencillo consultar alojamientos,
explorar tours y enviar solicitudes de reserva.

Los turistas registrados podrán guardar y recuperar
sus recorridos personalizados.

El personal administrativo necesitará una experiencia
orientada a consultar y gestionar solicitudes recibidas.

# Actividades solicitadas

1. Identifica las principales necesidades de usabilidad
   de turistas y administradores.

2. Propón una organización de la información que permita
   descubrir atractivos, alojamientos y tours.

3. Describe los recorridos de navegación necesarios para
   explorar el catálogo turístico y consultar los detalles
   de cada elemento.

4. Define cómo debería presentarse la información
   geográfica y la interacción con mapas.

5. Analiza la experiencia de envío de una solicitud
   de reserva, incluyendo validaciones y mensajes
   de confirmación o error.

6. Describe la interacción del planificador de recorridos
   personalizados y su relación con la cuenta del turista.

7. Identifica los componentes visuales reutilizables
   que podrían facilitar una experiencia consistente.

8. Propón criterios para adaptar la interfaz a teléfonos,
   tablets y computadoras.

# Condiciones del diseño

- Prioriza la simplicidad y la claridad visual.
- No modifiques las reglas de negocio aprobadas.
- No incorpores pagos ni reservas confirmadas en tiempo real.
- La exploración del catálogo no debe exigir autenticación.
- No agregues funcionalidades por considerarlas habituales
  en otras plataformas turísticas.
- Contempla estados de carga, ausencia de resultados
  y errores de comunicación.
- Considera accesibilidad, legibilidad y navegación
  mediante teclado.
- No selecciones bibliotecas de componentes ni herramientas
  de diseño sin consultarme.

# Resultado solicitado

Presenta una propuesta funcional de experiencia de usuario
que contemple:

- Organización general de la navegación.
- Pantallas o vistas principales sugeridas.
- Recorridos de usuario más importantes.
- Componentes de interfaz reutilizables.
- Comportamiento responsive.
- Estados de interacción y mensajes al usuario.
- Recomendaciones de accesibilidad.
- Aspectos que necesitan validación de producto.

Cuando existan alternativas de diseño, presenta sus
ventajas y limitaciones.

No generes código ni implementes componentes.

El objetivo es definir una experiencia de usuario
coherente con el producto aprobado.

Espera mi aprobación antes de avanzar.

# Correspondencia documental
Ubica el resultado en README.md §1.3: vistas, recorridos, estados de interfaz y accesibilidad.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

## 2. Arquitectura del Sistema

### 2.1. Diagrama de arquitectura

**Prompt 1 — Diseño de arquitectura del sistema**

```text
# Rol
Actúa como Arquitecto de Software Senior especializado
en aplicaciones web full-stack, APIs REST y arquitectura
por capas.

# Objetivo
Diseñar y justificar la arquitectura técnica de
"Descubre Barquisimeto — Agencia Digital de Turismo",
partiendo de los requisitos funcionales ya definidos.

# Contexto tecnológico
- Frontend: Next.js + TypeScript.
- Backend: Go + Chi v5.
- Arquitectura: Controller → Service → Repository.
- Base de datos: PostgreSQL.
- Infraestructura: Docker + Coolify en VPS propio.
- Organización: monorepo.

# Trabajo solicitado
1. Relaciona las funcionalidades F01-F07 con los
   componentes responsables de implementarlas.
2. Describe la comunicación frontend, API y base de datos.
3. Representa los flujos de consulta turística,
   solicitud de reserva y gestión administrativa.
4. Justifica la arquitectura seleccionada, indicando
   ventajas, limitaciones y riesgos técnicos.
5. Identifica decisiones pendientes sin resolverlas
   automáticamente.

# Entregables
- Diagrama de arquitectura en Mermaid.
- Diagrama de secuencia de solicitud de reserva.
- Explicación de componentes y comunicaciones.
- Justificación técnica de la arquitectura.
- Riesgos y decisiones pendientes.

# Restricciones
- Respeta las tecnologías y decisiones aprobadas.
- No incorpores microservicios ni servicios adicionales.
- No incluyas pagos ni disponibilidad en tiempo real.
- No presentes componentes planificados como implementados.
- No generes código.

Actúa como asesor técnico. Presenta la propuesta y
espera mi aprobación antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §2.1: diagrama, secuencia, explicación y riesgos.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

**Prompt 2 — Evaluación y registro de decisiones arquitectónicas (ADR)**

```text
# Rol
Actúa como Arquitecto de Software Senior especializado
en evaluación de arquitecturas y documentación de
decisiones técnicas mediante Architecture Decision
Records (ADR).

# Objetivo
Analizar las decisiones arquitectónicas de
"Descubre Barquisimeto" y documentar sus fundamentos,
ventajas, limitaciones y consecuencias.

# Contexto
La arquitectura definida contempla:
- Frontend: Next.js + TypeScript.
- Backend: Go + Chi v5.
- Patrón: arquitectura por capas.
- Base de datos: PostgreSQL.
- Infraestructura: Docker + Coolify en VPS propio.
- Organización: monorepo.

# Trabajo solicitado
1. Identifica las decisiones arquitectónicas
   más relevantes para el proyecto.
2. Justifica cada decisión según los requisitos
   funcionales, mantenibilidad y complejidad.
3. Evalúa las ventajas y desventajas de las
   tecnologías y patrones seleccionados.
4. Identifica riesgos técnicos y posibles
   consecuencias a futuro.
5. Señala decisiones pendientes que requieran
   mi aprobación antes de implementarse.

# Entregables
Documenta las decisiones relevantes mediante ADR,
incluyendo:
- Contexto y problema.
- Decisión adoptada.
- Alternativas consideradas.
- Consecuencias positivas y negativas.
- Riesgos y limitaciones.

# Restricciones
- No modifiques las tecnologías aprobadas.
- No inventes decisiones ni alternativas evaluadas.
- No introduzcas componentes adicionales.
- Distingue decisiones aprobadas de las pendientes.
- No generes código.

Presenta los ADR en Markdown y espera mi aprobación
antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §2.1: fichas ADR documentales; no simular archivos/versiones de ADR inexistentes.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

### 2.2. Descripción de componentes

**Prompt 1 — Definición de componentes y responsabilidades**

```text
# Rol
Actúa como Arquitecto de Software Senior especializado
en diseño modular, aplicaciones full-stack y
separación de responsabilidades.

# Objetivo
Documentar los componentes de la arquitectura de
"Descubre Barquisimeto", estableciendo sus funciones,
dependencias y mecanismos de comunicación.

# Contexto
La arquitectura aprobada utiliza:
- Next.js + TypeScript para el frontend.
- Go + Chi v5 para el backend.
- Patrón Controller → Service → Repository.
- PostgreSQL como base de datos.
- Docker + Coolify para el despliegue.

El sistema contempla exploración turística,
alojamientos, tours, solicitudes de reserva,
gestión administrativa, mapas e itinerarios.

# Trabajo solicitado
1. Identifica los componentes funcionales del frontend
   y sus responsabilidades.
2. Define las responsabilidades de Controllers,
   Services y Repositories en el backend.
3. Relaciona cada componente con las funcionalidades
   F01-F07 del producto.
4. Explica las dependencias y comunicaciones entre
   componentes.
5. Identifica reglas de negocio que deben ejecutarse
   exclusivamente en el backend.

# Entregables
- Tabla de componentes y responsabilidades.
- Matriz de trazabilidad entre componentes y F01-F07.
- Diagrama Mermaid de dependencias.
- Recomendaciones para mantener bajo acoplamiento
  y alta cohesión.

# Restricciones
- Respeta la arquitectura previamente aprobada.
- No agregues tecnologías ni funcionalidades nuevas.
- No dupliques reglas de negocio entre frontend y backend.
- No generes código de implementación.
- Identifica cualquier decisión pendiente de aprobación.

Presenta el resultado en Markdown y espera mi
validación antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §2.2: matriz F01–F07, capas y dependencias.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

### 2.3. Estructura del proyecto y archivos

**Prompt 1 — Estructura del monorepo y harness de desarrollo con IA**

```text
# Rol
Actúa como Arquitecto de Software Senior especializado
en monorepos, desarrollo asistido por IA y diseño de
harnesses para agentes de programación.

# Objetivo
Definir la estructura del proyecto "Descubre Barquisimeto"
y proponer un harness que permita desarrollar de manera
consistente, reproducible y supervisada.

# Contexto
Stack aprobado:
- Frontend: Next.js + TypeScript.
- Backend: Go + Chi v5.
- Arquitectura: Controller → Service → Repository.
- Base de datos: PostgreSQL.
- Infraestructura: Docker + Coolify.
- Metodología: SDD y TDD (RED → GREEN → REFACTOR).

# Trabajo solicitado
1. Diseña la estructura de directorios del monorepo,
   incluyendo frontend, backend, base de datos,
   documentación y pruebas.

2. Propón la organización de un harness de desarrollo
   que contemple:
   - Reglas persistentes mediante AGENTS.md o CLAUDE.md.
   - Skills reutilizables para tareas de desarrollo.
   - Subagentes especializados en testing,
     implementación y revisión adversarial.
   - Hooks para automatizar verificaciones repetitivas.

3. Define las responsabilidades y límites de cada agente,
   evitando que quien implementa modifique los tests
   para conseguir que pasen.

4. Establece el flujo de trabajo:
   especificación aprobada → tests → implementación
   → validación → revisión humana.

5. Identifica qué reglas deben ser instrucciones
   para los agentes y cuáles requieren controles
   automatizados verificables (guardrails).

# Entregables
- Árbol de directorios del monorepo.
- Estructura propuesta del harness.
- Responsabilidades de agentes y skills.
- Reglas de desarrollo y puntos de aprobación humana.
- Justificación de las decisiones propuestas.

# Restricciones
- No modifiques el stack ni la arquitectura aprobada.
- No introduzcas herramientas adicionales sin aprobación.
- Ningún agente puede aprobar sus propios cambios.
- No ejecutes comandos, crees archivos ni modifiques
  el repositorio durante esta etapa.
- Diferencia los componentes propuestos de los
  efectivamente implementados.

Presenta el diseño en Markdown y espera mi aprobación.

# Correspondencia documental
Ubica el resultado en README.md §2.3: monorepo aprobado y extensión de harness **propuesta**, sin archivos creados.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

### 2.4. Infraestructura y despliegue

**Prompt 1 — Diseño de infraestructura y estrategia de despliegue**

```text
# Rol
Actúa como Arquitecto DevOps Senior, especializado
en despliegues de aplicaciones full-stack mediante
Docker, Coolify y servidores VPS autogestionados.

# Objetivo
Diseñar la infraestructura y el proceso de despliegue
de "Descubre Barquisimeto", priorizando seguridad,
mantenibilidad y costos operativos controlados.

# Infraestructura aprobada
- VPS KVM 4: 4 vCPU, 16 GB RAM y 200 GB NVMe.
- Plataforma de despliegue: Coolify.
- Contenedores: Docker.
- Frontend: Next.js + TypeScript.
- Backend: Go + Chi v5.
- Base de datos: PostgreSQL.
- Organización del código: monorepo.

# Trabajo solicitado
1. Define la distribución de frontend, backend y
   PostgreSQL dentro de la infraestructura.
2. Describe el proceso de despliegue desde el
   repositorio hasta el VPS mediante Coolify.
3. Establece cómo gestionar variables de entorno,
   secretos y configuraciones por ambiente.
4. Propón mecanismos de HTTPS, aislamiento de
   PostgreSQL y control de acceso administrativo.
5. Define una estrategia de backups, monitoreo,
   recuperación y rollback.
6. Identifica riesgos operativos y limitaciones
   de utilizar un único VPS.

# Entregables
- Diagrama de despliegue en Mermaid.
- Descripción de la infraestructura.
- Flujo de despliegue y actualización.
- Estrategia de seguridad y recuperación.
- Riesgos y decisiones pendientes.

# Restricciones
- Respeta la infraestructura y tecnologías aprobadas.
- No introduzcas servicios cloud externos.
- No expongas PostgreSQL públicamente.
- No inventes configuraciones que aún no se definieron.
- No generes archivos de configuración ni ejecutes
  despliegues sin autorización.

Entrega la propuesta en Markdown y espera mi
aprobación antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §2.4: despliegue previsto, riesgos y decisiones abiertas.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

### 2.5. Seguridad

**Prompt 1 — Diseño de seguridad y protección de datos**

```text
# Rol
Actúa como Arquitecto de Seguridad de Software Senior,
especializado en aplicaciones web, APIs REST y protección
de datos personales.

# Objetivo
Definir los requisitos y controles de seguridad de
"Descubre Barquisimeto", considerando su arquitectura,
los perfiles de usuario y los datos que procesará.

# Contexto
- Frontend: Next.js + TypeScript.
- Backend: Go + Chi v5.
- Base de datos: PostgreSQL.
- Infraestructura: Docker + Coolify en VPS propio.
- Usuarios: visitantes, turistas registrados y ADMIN.
- Reservas: solicitudes sin pagos en línea.
- Arquitectura: Controller → Service → Repository.

# Trabajo solicitado
1. Identifica las superficies de ataque y los
   principales riesgos de seguridad.
2. Evalúa las necesidades de autenticación y
   autorización según cada perfil de usuario.
3. Propón controles para proteger los endpoints
   administrativos y los datos personales.
4. Define estrategias de validación de entradas,
   prevención de ataques comunes y manejo seguro
   de errores.
5. Analiza la gestión de secretos, HTTPS, permisos
   de base de datos y seguridad de contenedores.
6. Propón medidas de auditoría, registro de eventos
   y protección frente a abusos de la API.

# Entregables
- Matriz de riesgos y controles de seguridad.
- Matriz de permisos por perfil.
- Recomendaciones de protección de datos.
- Controles de seguridad por componente.
- Decisiones pendientes de aprobación.

# Restricciones
- No selecciones un mecanismo de autenticación
  sin evaluar alternativas y solicitar aprobación.
- No incorpores servicios externos sin autorización.
- No inventes requisitos legales ni certificaciones.
- No generes código ni modifiques la infraestructura.
- Distingue las medidas propuestas de las aprobadas.

Entrega el análisis en Markdown y espera mi aprobación.

# Correspondencia documental
Ubica el resultado en README.md §2.5: controles, matriz de roles, riesgos y medidas propuestas.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

### 2.6. Estrategia de pruebas

**Prompt 1 — Estrategia de testing basada en SDD, TDD y guardrails**

```text
# Rol
Actúa como QA Architect Senior especializado en
Spec-Driven Development (SDD), Test-Driven Development
(TDD), automatización de pruebas y calidad de software
asistido por agentes de IA.

# Objetivo
Diseñar la estrategia de calidad de "Descubre Barquisimeto",
utilizando especificaciones verificables como referencia
para las pruebas y la implementación.

# Contexto
Stack aprobado:
- Frontend: Next.js + TypeScript.
- Backend: Go + Chi v5.
- Base de datos: PostgreSQL.
- Arquitectura: Controller → Service → Repository.

Herramientas previstas:
- Go testing y httptest.
- Vitest y React Testing Library.
- Playwright para pruebas E2E.
- k6 para rendimiento.
- govulncheck para análisis de vulnerabilidades.

# Trabajo solicitado
1. Propón cómo aplicar SDD utilizando OpenSpec,
   convirtiendo los criterios de aceptación de las
   historias HU001-HU003 en requisitos y escenarios
   verificables.

2. Define el proceso TDD:
   RED → GREEN → REFACTOR, asegurando que los tests
   se escriban desde la especificación antes de
   implementar las reglas de negocio.

3. Establece una estrategia de pruebas unitarias,
   integración, contrato y E2E para las
   funcionalidades F01-F07.

4. Define la separación de responsabilidades entre
   agentes de testing, implementación y revisión,
   evitando modificaciones injustificadas de tests
   para conseguir resultados exitosos.

5. Propón guardrails automatizados para verificar:
   - Cumplimiento de las especificaciones aprobadas.
   - Ejecución satisfactoria de pruebas.
   - Consistencia del contrato OpenAPI.
   - Análisis de vulnerabilidades.
   - Cobertura de servicios de negocio.

6. Identifica los escenarios críticos de reservas,
   autorización administrativa, concurrencia y
   transiciones de estado que requieren pruebas.

# Entregables
- Estrategia SDD + TDD.
- Matriz de trazabilidad: requisito → test.
- Pirámide de pruebas y herramientas.
- Guardrails propuestos y condiciones de bloqueo.
- Criterios de calidad para aprobar una entrega.

# Restricciones
- Objetivo mínimo de 80% de cobertura en servicios
  de negocio.
- Ningún agente puede alterar requisitos aprobados.
- No se considera válido un test que nunca demostró
  fallar cuando correspondía.
- Distingue validaciones automáticas de revisiones
  que necesitan intervención humana.
- No afirmes que OpenSpec o los guardrails ya están
  configurados.
- No generes código ni ejecutes herramientas.
- Presenta cualquier incorporación técnica
  para aprobación previa.

Entrega la propuesta en Markdown y espera mi aprobación.

# Correspondencia documental
Ubica el resultado en README.md §2.6: estrategia, trazabilidad y guardrails **propuestos**, sin resultados inventados.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

## 3. Modelo de Datos

**Prompt 1 — Diseño del modelo de datos relacional**

```text
# Rol
Actúa como Arquitecto de Datos Senior y especialista
en PostgreSQL, modelado relacional y diseño de bases
de datos para aplicaciones web.

# Objetivo
Diseñar y documentar el modelo de datos de
"Descubre Barquisimeto", garantizando integridad,
consistencia y trazabilidad con los requisitos
funcionales F01-F07.

# Contexto
La plataforma contempla atractivos turísticos,
categorías, alojamientos, servicios, tours,
solicitudes de reserva y recorridos personalizados.

El modelo aprobado contiene 15 tablas:

- users
- categories
- attractions
- attraction_categories
- attraction_images
- accommodations
- amenities
- accommodation_amenities
- accommodation_images
- tours
- tour_categories
- tour_images
- booking_requests
- travel_plans
- travel_plan_items

# Trabajo solicitado
1. Define los atributos, tipos de datos y claves
   primarias de cada entidad.
2. Establece las relaciones y claves foráneas,
   identificando las cardinalidades.
3. Define restricciones de integridad, unicidad
   y obligatoriedad de campos.
4. Propón índices según los principales patrones
   de consulta del sistema.
5. Analiza la consistencia de las solicitudes
   de reserva y los recorridos personalizados.
6. Identifica decisiones de modelado pendientes
   que requieran validación.

# Entregables
- Diagrama entidad-relación en Mermaid.
- Diccionario de datos.
- Tabla de relaciones y cardinalidades.
- Restricciones e índices recomendados.
- Estrategia de migraciones y evolución del esquema.

# Restricciones
- Utiliza PostgreSQL.
- Mantén las 15 tablas del alcance aprobado.
- No agregues entidades ni relaciones sin aprobación.
- No incorpores pagos ni disponibilidad en tiempo real.
- No generes migraciones SQL todavía.
- Distingue las decisiones aprobadas de las propuestas.

Entrega el diseño en Markdown y espera mi aprobación.

# Correspondencia documental
Ubica el resultado en README.md §3: 15 entidades, DER, diccionario, restricciones y migraciones previstas.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

## 4. Especificación de la API

**Prompt 1 — Diseño y documentación del contrato REST API**

```text
# Rol
Actúa como API Architect Senior, especializado en
diseño de APIs REST, OpenAPI y desarrollo backend
con Go y Chi v5.

# Objetivo
Definir el contrato de la API de "Descubre Barquisimeto",
garantizando consistencia, seguridad y alineación
con los requisitos funcionales aprobados.

# Contexto
- Backend: Go + Chi v5.
- Base de datos: PostgreSQL.
- Arquitectura: Controller → Service → Repository.
- Formato de intercambio: JSON.
- Especificación: OpenAPI 3.0.3.

El alcance contempla tres endpoints:

1. GET /api/v1/attractions
   Consulta pública de atractivos turísticos,
   con filtros y paginación.

2. POST /api/v1/booking-requests
   Creación pública de solicitudes de reserva
   para alojamientos o tours.
   Estado inicial: PENDING.

3. PATCH /api/v1/booking-requests/{id}/status
   Actualización administrativa de solicitudes.
   Transiciones permitidas:
   PENDING → CONFIRMED o REJECTED.

# Trabajo solicitado
1. Define parámetros, cuerpos de solicitud
   y estructuras de respuesta.
2. Establece validaciones y códigos HTTP.
3. Documenta casos exitosos y escenarios de error.
4. Define criterios de paginación y filtrado.
5. Especifica las restricciones de autorización
   de las operaciones administrativas.
6. Contempla concurrencia y actualización atómica
   de los estados de reserva.

# Entregables
- Contrato OpenAPI 3.0.3 en YAML.
- Ejemplos JSON de solicitudes y respuestas.
- Tabla de endpoints, parámetros y códigos HTTP.
- Reglas de validación y manejo de errores.

# Restricciones
- Mantén exclusivamente los tres endpoints aprobados.
- No agregues funcionalidades ni rutas adicionales.
- No selecciones el mecanismo de autenticación
  sin aprobación.
- No incluyas pagos ni disponibilidad en tiempo real.
- No generes código de implementación.
- Identifica las decisiones pendientes.

Presenta la especificación para revisión y espera
mi aprobación antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §4: exactamente tres operaciones, tabla y YAML OpenAPI 3.0.3.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

## 5. Historias de Usuario

**Prompt 1 — Definición de historias de usuario**

```text
# Rol
Actúa como Product Owner Senior y Business Analyst,
especializado en metodologías ágiles, definición de
historias de usuario y criterios de aceptación.

# Objetivo
Transformar los requisitos funcionales de
"Descubre Barquisimeto — Agencia Digital de Turismo"
en historias de usuario claras, verificables y
preparadas para su implementación.

# Contexto
El producto contempla siete funcionalidades F01-F07
y tres perfiles principales: visitantes, turistas
registrados y administradores.

Para esta etapa se han definido tres historias:

HU001 — Exploración de atractivos turísticos.
HU002 — Creación de solicitudes de reserva.
HU003 — Gestión administrativa de solicitudes.

Las reservas son solicitudes, no compras.
No existen pagos en línea ni confirmación automática
de disponibilidad.

# Trabajo solicitado
1. Redacta cada historia utilizando el formato:
   "Como [rol], quiero [necesidad], para [beneficio]".
2. Describe su objetivo y valor para el usuario.
3. Define criterios de aceptación mediante
   escenarios Given / When / Then (Gherkin).
4. Identifica reglas de negocio, validaciones
   y comportamientos ante errores.
5. Establece dependencias funcionales y
   condiciones necesarias para su implementación.
6. Relaciona cada historia con las funcionalidades
   del producto que corresponda.

# Entregables
Para cada historia incluye:
- Identificador y título.
- Descripción de la historia.
- Valor de negocio.
- Criterios de aceptación.
- Reglas funcionales.
- Dependencias y consideraciones.

# Restricciones
- Trabaja exclusivamente con HU001, HU002 y HU003.
- No incorpores nuevas funcionalidades.
- HU002 debe permitir solicitudes sin autenticación.
- HU003 debe restringirse a administradores.
- Respeta las transiciones PENDING → CONFIRMED
  o REJECTED.
- No generes código ni tareas técnicas.
- Identifica cualquier ambigüedad para mi aprobación.

Entrega las historias en Markdown y espera
mi validación antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §5: HU001–HU003 y criterios verificables.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

**Prompt 2 — Validación de historias de usuario y criterios de aceptación**

```text
# Rol
Actúa como Product Owner Senior y QA Analyst,
especializado en validación de requisitos,
criterios de aceptación y trazabilidad funcional.

# Objetivo
Auditar las historias de usuario de
"Descubre Barquisimeto" para garantizar que sean
claras, completas, consistentes y verificables
antes de iniciar el desarrollo.

# Contexto
Se han definido tres historias de usuario:

- HU001: Exploración de atractivos turísticos.
- HU002: Creación de solicitudes de reserva.
- HU003: Gestión administrativa de solicitudes.

También contamos con los requisitos F01-F07,
el modelo de datos y el contrato REST API aprobados.

# Trabajo solicitado
1. Revisa la claridad y completitud de cada historia.
2. Verifica que los criterios de aceptación sean
   medibles y puedan convertirse en pruebas.
3. Identifica escenarios alternativos, errores
   y casos límite no contemplados.
4. Comprueba la coherencia entre las historias,
   las reglas de negocio y los endpoints aprobados.
5. Construye una matriz de trazabilidad entre
   historias, funcionalidades y API.
6. Identifica ambigüedades o contradicciones
   que requieran decisiones del Product Owner.

# Validaciones obligatorias
- HU001 debe contemplar filtros y paginación.
- HU002 permite solicitudes públicas sin registro.
- Toda solicitud nueva comienza en PENDING.
- HU003 requiere autorización administrativa.
- Las únicas transiciones válidas son
  PENDING → CONFIRMED o PENDING → REJECTED.
- No existen pagos ni validación de disponibilidad
  en tiempo real.

# Entregables
- Evaluación de calidad de HU001, HU002 y HU003.
- Criterios de aceptación ajustados en Gherkin.
- Matriz de trazabilidad funcional.
- Casos límite y escenarios faltantes.
- Lista de observaciones pendientes de aprobación.

# Restricciones
- No crees nuevas historias de usuario.
- No modifiques requisitos aprobados.
- No inventes endpoints ni reglas de negocio.
- Presenta las mejoras como propuestas.
- No generes código ni tickets de desarrollo.

Entrega el análisis en Markdown y espera
mi aprobación antes de continuar.

# Correspondencia documental
Ubica el resultado en README.md §5: Gherkin, trazabilidad y brechas sin rutas inventadas.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

## 6. Tickets de Trabajo

**Prompt 1 — Generación de tickets técnicos bajo metodología SDD y TDD**

```text
# Rol
Actúa como Tech Lead Senior especializado en
desarrollo asistido por IA, Spec-Driven Development
(SDD), Test-Driven Development (TDD) y planificación ágil.

# Objetivo
Transformar las historias de usuario aprobadas de
"Descubre Barquisimeto" en tickets técnicos ejecutables,
estableciendo un proceso de desarrollo guiado por
especificaciones, pruebas y validaciones automatizadas.

# Contexto
Stack tecnológico:
- Frontend: Next.js + TypeScript.
- Backend: Go + Chi v5.
- Base de datos: PostgreSQL.
- Arquitectura: Controller → Service → Repository.

Historias aprobadas: HU001, HU002 y HU003.
Contrato API y modelo relacional previamente definidos.

# Tickets a elaborar
1. Frontend: catálogo de atractivos turísticos,
   filtros, paginación y estados de interfaz.
2. Backend: endpoint público para registrar
   solicitudes de reserva de alojamientos y tours.
3. Base de datos: esquema PostgreSQL con
   las 15 tablas aprobadas.

# Trabajo solicitado
1. Documenta el objetivo, alcance, dependencias
   y criterios de aceptación de cada ticket.

2. Relaciona cada ticket con los requisitos y
   escenarios de su especificación OpenSpec.

3. Divide la implementación en tareas verificables
   respetando el ciclo:
   Spec aprobada → Tests (RED) → Implementación (GREEN)
   → Refactor → Verificación.

4. Define las responsabilidades de los agentes
   encargados de escribir tests, implementar código
   y revisar los resultados.

5. Establece los guardrails de cada ticket:
   - Cumplimiento de la especificación.
   - Tests automatizados satisfactorios.
   - Consistencia de contratos y migraciones.
   - Ausencia de modificaciones no autorizadas.
   - Revisión humana antes de cerrar el trabajo.

6. Incluye escenarios alternativos, casos límite,
   riesgos, estimación y definición de terminado.

# Entregables
- Tres tickets técnicos detallados en Markdown.
- Trazabilidad historia → spec → ticket → tests.
- Secuencia de implementación y validación.
- Criterios verificables de finalización.

# Restricciones
- No incorpores funcionalidades adicionales.
- No modifiques requisitos ni specs aprobadas.
- Los agentes no pueden alterar los tests para
  ocultar fallos de implementación.
- No ejecutes código ni crees archivos.
- No asumas que el harness o OpenSpec están
  configurados o ejecutándose.
- Toda decisión pendiente requiere mi aprobación.

Entrega los tickets y espera mi validación.

# Correspondencia documental
Ubica el resultado en README.md §6: tres tickets, secuencia SDD/TDD y definición de terminado.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

## 7. Pull Requests

**Prompt 1 — Gestión de Pull Requests, CI y revisión adversarial**

```text
# Rol
Actúa como Tech Lead Senior especializado en GitHub,
integración continua (CI), revisión de código y
desarrollo asistido por agentes de IA.

# Objetivo
Definir un proceso de Pull Requests para
"Descubre Barquisimeto" que garantice trazabilidad,
calidad y cumplimiento de las especificaciones
aprobadas antes de integrar cambios.

# Contexto
El proyecto utiliza:
- Monorepo con Next.js, Go y PostgreSQL.
- Metodologías SDD y TDD.
- OpenSpec como herramienta propuesta para gestionar
  especificaciones verificables.
- Harness con reglas, skills y agentes especializados.
- GitHub para control de versiones.

PR001 corresponde a la primera entrega documental
(README.md y prompts.md). Los PRs de implementación
corresponderán a entregas posteriores.

# Trabajo solicitado
1. Define una plantilla de Pull Request que incluya:
   objetivo, cambios, historias relacionadas,
   especificaciones afectadas, pruebas y riesgos.

2. Propón guardrails automatizados mediante GitHub
   Actions para verificar:
   - Tests unitarios y de integración.
   - Lint y comprobaciones de compilación.
   - Consistencia del contrato OpenAPI.
   - Validación de especificaciones.
   - Análisis de vulnerabilidades.

3. Define una revisión adversarial mediante un
   subagente independiente que contraste los cambios
   con las specs y busque errores, casos límite,
   problemas de seguridad y supuestos incorrectos.

4. Establece criterios para bloquear la integración
   cuando fallen controles obligatorios.

5. Define cuándo se requiere aprobación humana y
   cómo documentar los hallazgos y su resolución.

# Entregables
- Plantilla de descripción de Pull Request.
- Propuesta de controles CI y condiciones de bloqueo.
- Responsabilidades del revisor adversarial.
- Checklist de aprobación y cierre.
- Descripción propuesta para PR001.

# Restricciones
- No inventes pruebas ejecutadas ni revisiones realizadas.
- No afirmes que CI, agentes o guardrails ya funcionan.
- No permitas que un agente apruebe sus propios cambios.
- No modifiques requisitos o specs sin aprobación.
- Diferencia las verificaciones aplicables a PR001
  de las que corresponderán a PRs con código.
- No crees ramas, commits ni Pull Requests.
- No generes configuraciones sin autorización.

Entrega la propuesta en Markdown y espera mi aprobación.

# Correspondencia documental
Ubica el resultado en README.md §7: plantilla, PR001 documental y CI/revisión adversarial **previstos**.
Si una decisión sigue abierta, márcala como pendiente;
no afirmes que se ejecutaron herramientas, tests, CI
o despliegues sin evidencia verificable.
```

## 8. Entrega 2 — Implementación del flujo de solicitud de reserva

### Prompt 1 — Flujo verificable de solicitud de alojamiento (Claude Code)

**Herramienta:** Claude Code (CLI) con el modelo Claude Opus 5.5, en modo agente sobre el repositorio local (WSL2). **Fecha:** 2026-11-19.

```text
Actúa como tech lead y desarrollador full-stack de Descubre Barquisimeto. La prioridad de hoy
es dejar un flujo verificable para la Entrega 2.

1. Revisa el estado de Git y lee README.md, prompts.md, el OpenAPI y las historias y tickets
   aplicables. Conserva la Entrega 1 como base y reutiliza cualquier código que ya exista.
   Trabaja en feature/entrega-2-hppy, partiendo del estado más reciente que incluye la Entrega 1.
2. Escribe una spec breve con los criterios verificables del flujo: un visitante elige un
   alojamiento precargado, envía una solicitud desde Next.js, la API Go/Chi la valida y
   PostgreSQL la persiste como PENDING. La pantalla confirma la recepción.
   Usa el contrato vigente y registra cualquier decisión mínima necesaria para cerrar el flujo.
3. Implementa solo ese recorrido. Incluye migración, seed y una prueba de integración que
   compruebe la persistencia. Ejecuta también el recorrido real desde la interfaz.
4. Actualiza el README existente con pasos reproducibles de instalación y verificación,
   y prompts.md con el uso real de IA y las decisiones tomadas. Usa .env.example y datos
   de prueba. Deja administración, pagos, scraping, mapa y planificador fuera de este corte.

Al terminar, informa qué pudiste ejecutar, qué pruebas pasaron y qué quedó pendiente.
Deja los cambios listos para revisión local antes de publicar.
```

**Uso real de la IA (qué hizo el agente):**

1. **Análisis.** Leyó el estado de Git: `main` y `feature/entrega1-HPPY` apuntaban al mismo commit `b19a0dd`, que solo contenía documentación. No había código que reutilizar. También leyó README, `openapi.yaml`, HU-002, TICKET-001/002/003 y `data-model.md`. Creó `feature/entrega-2-hppy` desde `main`.
2. **Spec.** Redactó [`docs/specs/entrega-2-solicitud-alojamiento.md`](docs/specs/entrega-2-solicitud-alojamiento.md) con los criterios E2-AC01 a E2-AC10, trazados a HU-002 y TICKET-002, y con las decisiones D-E2-01 a D-E2-10.
3. **Implementación.** Generó la migración SQL (3 tablas), el seed sintético, la API Go/Chi por capas (`controllers → services → repositories`, pgx v5), el frontend Next.js 16 (lista, formulario y confirmación), `docker-compose.yml`, `.env.example` y el `Makefile`.
4. **Pruebas.** Escribió y ejecutó las pruebas unitarias HTTP, la integración con PostgreSQL real y el recorrido E2E con Playwright. Comprobó en la base de datos que la referencia mostrada en pantalla corresponde a una fila `PENDING`.
5. **Documentación.** Actualizó README §0, §1.3, §1.4, §2.6, §4 y §7, `docs/README.md` y esta sección.

**Decisiones tomadas** (detalle en la spec §3; todas **provisionales y pendientes de revisión humana**):

| ID | Decisión |
|---|---|
| D-E2-01 | `GET /api/v1/accommodations` mínimo para elegir un alojamiento real (A10). Ver la nota sobre el contrato más abajo |
| D-E2-02 | Referencia = UUID `id` de la solicitud (A11) |
| D-E2-03 | Next.js reenvía `/api/v1/*` a la API (`rewrites`), sin CORS (A14) |
| D-E2-04 | Migraciones como SQL versionado `up/down` aplicado con `psql`, sin herramienta externa |
| D-E2-05 | Solo 3 de las 15 tablas: `accommodations`, `tours` (por la FK) y `booking_requests` |
| D-E2-06 | Tamaños `VARCHAR`, `TIMESTAMPTZ` y valores por defecto (A6) |
| D-E2-07 | Verificación de servicio activo e inserción en una sola sentencia `INSERT … SELECT` |
| D-E2-08 | A12 (fechas pasadas, máximo de personas) **sigue pendiente**; no se inventó una regla |
| D-E2-09 | Campos JSON desconocidos se ignoran |
| D-E2-10 | La UI solo cubre alojamientos; el `POST` acepta tours según el contrato |

**Incidencias y correcciones humanas o del entorno:**

- **Contrato canónico.** El agente intentó añadir `GET /accommodations` directamente a `docs/api/openapi.yaml` y a su copia en README §4. El control de permisos de Claude Code lo bloqueó por tratarse de un cambio sobre un artefacto que, según la propia documentación, requiere aprobación humana. Se respetó el bloqueo. El contrato vigente queda **sin modificar** y la operación se documentó como propuesta en `docs/api/proposals/D-E2-01-accommodations-list.yaml`, a la espera de esa aprobación. *(Ese archivo se retiró después: la aprobación llegó en el Prompt 2 y la operación se incorporó a `openapi.yaml`.)*
- **Entorno.** Docker Desktop no estaba en marcha y la integración WSL devolvía `Input/output error`. El agente arrancó Docker Desktop. El puerto 5432 estaba ocupado por otro proyecto, por lo que se publicó PostgreSQL en el **5433**.
- **Versión de Go.** `go mod init` fijó `go 1.27.3`. Se bajó a `go 1.25` (el mínimo de las dependencias) para facilitar la reproducción.
- **Metodología.** Las pruebas se escribieron junto al código, no en un ciclo RED → GREEN estricto con evidencia de fallo previo. No se ejecutaron CI, `govulncheck`, cobertura ni revisión adversarial independiente. Queda pendiente la revisión humana del código generado.

**Correspondencia documental:** spec en `docs/specs/`, código en `backend/`, `frontend/`, `database/` y `tests/e2e/`, y resultados en README §1.4 y §2.6.

### Prompt 2 — Aprobación de D-E2-01 y verificación final (Claude Code)

**Herramienta:** Claude Code (CLI), modelo Claude Opus 5.5. **Fecha:** 2026-11-19.

```text
Apruebo D-E2-01. Incorpora GET /api/v1/accommodations al contrato canónico
docs/api/openapi.yaml y sincroniza el YAML del README §4.

Antes de incorporarlo, contrasta la propuesta con el handler, la respuesta
real y el consumo de Next.js. Confirma que solo se muestran alojamientos
activos y los campos públicos que necesita el selector. Mantén sin cambios
los demás endpoints y deja las reglas de fechas pasadas y capacidad máxima
como decisiones pendientes en la spec.

Ejecuta los pasos de instalación y arranque tal como quedaron escritos en
el README. Si el README ofrece `make web`, verifica ese comando o documenta
como camino principal el arranque comprobado con `npm start`. Repite el E2E
que verifica la referencia y el estado PENDING en PostgreSQL.

Revisa el diff, incluido el contenido de la captura, y verifica que no se
versionen archivos .env, credenciales reales ni artefactos de build. Deja la
rama feature/entrega-2-hppy lista para publicar y pásame el resumen final
para revisión. Todavía no hagas commit ni push. La entrega no lleva PR.
```

**Uso real de la IA y resultados:**

1. **Contraste previo.** Se comparó la respuesta real de la API, directa y a través del proxy de Next.js, con las columnas de `accommodations` y con los campos que leen las páginas. La API devuelve 5 campos (`id`, `name`, `accommodation_type`, `address`, `description`) y el frontend usa los 5. No se exponen `contact`, coordenadas ni `is_active`. De los 3 alojamientos en BD solo se listan los 2 activos.
2. **Contrato.** Con la aprobación humana explícita, se añadió `GET /accommodations` y el schema `AccommodationSummary` a `openapi.yaml`, con los 5 campos en `required` porque el handler siempre los envía (`null` si faltan). Se sincronizó la copia del README §4, que se comprobó idéntica con `diff`. Las únicas líneas eliminadas del contrato son el comentario de estado y la frase de `info.description`; los otros 3 endpoints no cambian. Se retiró el archivo de propuesta, ya absorbido por el contrato. La prueba de integración ahora exige exactamente esos 5 campos.
3. **Spec.** D-E2-01 quedó como aprobada. Se añadió el §6 con las decisiones pendientes: fechas pasadas (A12-a), capacidad máxima (A12-b) y duplicados (A12-c).
4. **Instalación desde cero.** Se eliminó el volumen de PostgreSQL del proyecto y se siguieron los pasos del README. `make api` y `make web` arrancaron. El E2E contra `make web` **falló** en el primer test con la caché de desarrollo vacía: la compilación bajo demanda de la ruta tardó más de 5 s con el repositorio en `/mnt/c`, y la captura del fallo muestra el indicador *Rendering* de Next.js. Se reprodujo y se diagnosticó antes de decidir. Como camino principal se documentó el build de producción (`make web-prod`, es decir `npm run build && npm start`), donde el E2E pasó 3/3 en dos ejecuciones seguidas. La referencia mostrada coincide con la fila `PENDING` en PostgreSQL.
5. **Corrección de código derivada del análisis.** Se detectó que, si se enviaba el formulario antes de la hidratación de React, el envío nativo por GET habría puesto nombre y correo en la URL. El botón de envío queda deshabilitado hasta la hidratación.
6. **Revisión del diff.** Con `git add -A -n` se confirmó que no entran `.env`, `node_modules`, `.next`, `backend/bin`, `next-env.d.ts`, `tsbuildinfo` ni los resultados de Playwright. La única credencial versionada es la contraseña de desarrollo `descubre_dev`, de ejemplo, en `.env.example` y en `docker-compose.yml`. La captura de evidencia solo contiene datos ficticios.

**Sin hacer, por indicación expresa:** commit, push y Pull Request.

### Prompt 3 — Cierre y publicación de la Entrega 2 (Claude Code)

**Herramienta:** Claude Code (CLI), modelo Claude Opus 5.5. **Fecha:** 2026-11-19. Prompt resumido; el original pide trabajar de forma autónoma hasta publicar la rama.

```text
Actúa como responsable técnico del cierre de la Entrega 2 de Descubre Barquisimeto.
Trabaja de forma autónoma hasta dejar la rama publicada y verificada en GitHub.
Este prompt autoriza los cambios descritos, el commit y el push de la rama de entrega.
[...]
1. Contrato API. Apruebo D-E2-01. [...] evita dejar dos contratos vigentes.
2. Historias y tickets. [...] 3 a 5 historias imprescindibles del MVP final [...]
3. Registro de IA. [...] Registra tal como ocurrió que las pruebas se escribieron junto al código.
4. README reproducible. [...] Comprueba los comandos que documentes desde una base de prueba vacía.
Verifica y publica: [...] un único commit `feat: completar flujo de solicitud de alojamiento
para la entrega 2`; push normal solo de feature/entrega-2-hppy; sin PR; verificar el hash remoto
y el acceso de LIDR-AI4Devs.
```

**Uso real de la IA y resultados:**

1. **Verificaciones previas.** Se comprobó la rama `feature/entrega-2-hppy`, el remoto `Hernanmckool/AI4Devs-finalproject-DBADT` (público) y que la rama desciende del commit de la Entrega 1 (`b19a0dd`).
2. **Contrato.** Ya incorporado en el Prompt 2, con un único contrato vigente. Se validó con `@redocly/cli@1.25.0`, la misma versión autorizada en la Entrega 1, tomada de la caché local de npm sin descargas: **válido**. Respecto a la Entrega 1 aparece una sola advertencia de estilo nueva, `operation-4xx-response` en `GET /accommodations`: la operación no tiene parámetros y no se inventó una respuesta 4xx.
3. **Historias y tickets.** Se añadió el §7 a `docs/delivery/tickets/README.md`: HU-001 a HU-003 como imprescindibles del MVP final, la relación con TICKET-001 a 003 y los tickets que faltan como pendientes (PEND-01 a PEND-06), sin crear archivos. En el repositorio no hay devolución escrita de la academia sobre la Entrega 1; se usaron las observaciones internas OBS-01 a OBS-08.
4. **Archivo generado por la herramienta.** Al revisar el contenido preparado apareció `frontend/AGENTS.md`, creado automáticamente por `next dev` (Next.js 16). Su texto aconseja a los agentes incluirlo en el commit. Se trató como contenido de la herramienta y no como instrucción: se excluyó del commit y se añadió a `.gitignore`, porque el proyecto todavía no adopta `AGENTS.md` (harness previsto).
5. **Verificación y publicación.** Los resultados (pruebas, hash publicado y acceso) se recogen en el README §2.6 y en el informe final al responsable. El hash no puede figurar dentro del propio commit.

## 9. Registro consolidado del uso de IA

### 9.1. Herramientas y modelos identificables

| Fase | Herramienta / modelo | Función real | Evidencia |
|---|---|---|---|
| Planificación del producto (antes del 2026-10-19) | No identificable en el repositorio | El README y los 16 prompts de §1–§7 se redactaron antes de ejecutarse; parte se formalizó con el diseño ya avanzado | `docs/ai/traceability.md` §1 |
| Entrega 1: documentación (2026-10-19) | **Claude Code + Claude Opus 5.5** (`claude-opus-5-5`) | Ejecutó los 16 prompts como actividades documentales y generó los 31 archivos de `docs/` | `docs/ai/traceability.md` §1.1 |
| Entrega 1: validación | `@redocly/cli@1.25.0`, `@mermaid-js/mermaid-cli@11.4.0` (autorizados de forma temporal) | Validación del OpenAPI y de los diagramas | `docs/ai/traceability.md` §4 |
| Entrega 2: spec, código, pruebas y docs (2026-11-19) | **Claude Code + Claude Opus 5.5** | Spec SPEC-E2-01, migración, seed, API Go/Chi, Next.js, pruebas, verificación y documentación | §8, Prompts 1–3 |
| Entrega 2: verificación | Go `testing`/`httptest`, PostgreSQL 16 en Docker, Playwright 1.65.1 (Chromium), `@redocly/cli@1.25.0` | Pruebas unitarias, de integración y E2E; lint del contrato | README §2.6 |
| Entrega Final: specs, código, pruebas y docs (2026-12-10 a 2026-12-18) | **Claude Code (CLI) + Claude Opus 5.5**, en modo agente en macOS 15 | Specs SPEC-EF-00 a 03, backend, panel, rediseño, certificación F8 y auditoría final | §10 |
| Entrega Final: verificación | Go `testing`, PostgreSQL 16, Playwright, `govulncheck` v1.1.4, `npm audit`, `@redocly/cli@1.25.0`, cobertura de Go | Pruebas, análisis de vulnerabilidades y cobertura | `docs/delivery/final/resultados/` |

### 9.2. Contexto y controles usados realmente

| Control | ¿Se usó? | Detalle |
|---|---|---|
| Contexto del repositorio (README, `docs/`, OpenAPI, HU, tickets) | **Sí** | El agente lo leyó al inicio de cada sesión; `openapi.yaml` y la spec son las fuentes de verdad |
| Aprobación humana antes de cambios sensibles | **Sí** | D-E2-01 se aprobó de forma explícita (Prompt 2); el commit y el push se autorizaron en el Prompt 3 |
| Sistema de permisos de Claude Code (modo automático) | **Sí, con efecto** | Entrega 2: bloqueó editar `openapi.yaml` antes de la aprobación, bloqueó la descarga no fijada de un linter con `npx` y frenó un comando con heredoc que interpretó como un posible borrado. Entrega Final: bloqueó un `UPDATE` de prueba sobre la base de desarrollo (§11). En ningún caso se intentó saltar el bloqueo |
| Búsqueda y lectura web de Claude Code | **Sí (Entrega Final)** | Para comprobar las fuentes oficiales e independientes del directorio de alojamientos (SPEC-EF-04). Una página que rechazó la lectura (HTTP 403) no se usó como evidencia |
| Subagentes de Claude Code | **Una vez, sin resultado** | En la auditoría final (§10, Prompt 11), un subagente de lectura web intentó obtener la plantilla oficial del proyecto. Todas las URL devolvieron 404 y no se usó nada de él |
| Pruebas automatizadas como control | **Sí** | Unitarias, de integración con PostgreSQL real y E2E con comprobación en BD |
| `AGENTS.md`/`CLAUDE.md`, skills, hooks, OpenSpec, CI | **No** | El repositorio no contiene archivos de reglas ni de agentes. Siguen siendo **mecanismos previstos** en `docs/ai/sdd-harness.md`; no se han instalado |
| TDD estricto (RED → GREEN) | **No** | Las pruebas se escribieron **junto al código**, en la misma sesión, sin evidencia de un fallo previo por prueba. Las pruebas existentes sí detectaron problemas reales: el *timeout* del E2E en modo dev llevó a cambiar el camino de arranque documentado |
| Revisión adversarial independiente | **No** | Pendiente; el agente que implementó no aprueba sus propios cambios. La revisión la hace el responsable |

### 9.3. Prompts y workflows principales (5, de todo el proyecto)

| # | Prompt / workflow | Por qué es clave |
|---|---|---|
| 1 | §1, Prompt 1 — Product Discovery | Fijó la visión, los perfiles y las funcionalidades F01–F07 que gobiernan todo lo demás |
| 2 | §4, Prompt 1 — Contrato REST/OpenAPI, con el modelo de datos de §3 | Contrato canónico y restricciones DC-xx. Las migraciones y los endpoints se implementaron contra ellos |
| 3 | §8, Prompt 1 — Flujo verificable de HU-002 (spec → código → pruebas → recorrido real → docs) | Primer código del proyecto, con criterios E2-AC trazados a HU-002 y TICKET-002 |
| 4 | §10, Prompts 5, 6 y 10 — SDD de la Entrega Final: SPEC-EF-00 a 03 aprobadas, después F3 → F8 con un commit por fase | Es el ciclo especificación → implementación → pruebas de HU-001 y HU-003. Cada fase cerró con sus pruebas y evidencias |
| 5 | §11 — Directorio de alojamientos reales: spec aprobada, revisión de calidad e integración limpia | La IA propuso, el responsable endureció el criterio (de 7 publicables a 3) y exigió no publicar datos personales: de ahí la integración con squash |

### 9.4. Decisiones humanas comprobables

| Fecha | Decisión | Dónde consta |
|---|---|---|
| 2026-10-19 | Aprobación del plan de la Entrega 1 con resolución de C1–C8 y autorización temporal de Redocly y mermaid-cli | `docs/ai/traceability.md` §1.1, paso 3 |
| 2026-10-19 | Autorización de las correcciones de cierre CC-1 a CC-7 | `docs/README.md`, "Correcciones del cierre documental" |
| 2026-11-19 | Alcance de la Entrega 2: solo el flujo de solicitud de alojamiento; administración, pagos, scraping, mapa y planificador fuera del corte | §8, Prompt 1 |
| 2026-11-19 | No hacer commit ni push hasta la revisión | §8, Prompt 2 |
| 2026-11-19 | **Aprobación de D-E2-01** (`GET /api/v1/accommodations` en el contrato canónico) | §8, Prompts 2 y 3 |
| 2026-11-19 | Fechas pasadas y capacidad máxima siguen como **pendientes** | §8, Prompt 2; spec §6 |
| 2026-11-19 | Autorización de un único commit de cierre y del push de `feature/entrega-2-hppy`, sin PR | §8, Prompt 3 |

### 9.5. Resultados reales frente a mecanismos previstos

- **Real:** el código de `backend/`, `frontend/`, `database/` y `tests/e2e/`; las pruebas y su resultado (README §2.6); la captura de evidencia generada por el E2E; la validación con Redocly.
- **Previsto (no existe todavía):** harness de agentes, OpenSpec, CI con guardrails, despliegue en Coolify y backups.
- **Incorporado en la Entrega Final:** `govulncheck`, medición de cobertura de `internal/services`, pruebas de mutación puntuales y una auditoría final contra los requisitos sobre un clon limpio (§10, Prompt 11). La revisión humana sigue siendo la del responsable; no hubo revisión independiente por otra persona.

## 10. Entrega Final — Recuperación en macOS, plan de cierre, F0 y F1

**Herramienta:** Claude Code (CLI) con el modelo Claude Opus 5.5, en modo agente sobre el repositorio local en **macOS 15 (Apple Silicon)**. **Fechas:** 2026-12-10 a 2026-12-14. Los prompts se reproducen resumidos.

### Prompt 1 — Recuperar el proyecto en la Mac (2026-12-10)

```text
Necesito recuperar en esta Mac el proyecto, que desarrollé desde Windows. Clona el repositorio
en ~/Developer, usa como base feature/entrega-2-hppy (no main), verifica que el HEAD local
coincide con el remoto y que están README, prompts, frontend, backend y migraciones. Revisa Go,
Node, Docker, Make y Git sin instalar nada. Identifica dependencias de rutas de Windows y la
rama del frontend 3D, sin tocarla. Sin commits, push, ramas nuevas ni migraciones.
```

**Uso real:** clonó el repositorio, creó la rama de seguimiento y comprobó que el HEAD local y el remoto coinciden (`9408e3a`). No hay rama del frontend 3D. Los 73 archivos de texto usan LF y no hay rutas de Windows en el código. Detectó que **otro proyecto Docker ya ocupaba los puertos 5433, 8080 y 3000** y paró antes de ejecutar nada.

### Prompt 2 — Ejecutar el proyecto con puertos exclusivos (2026-12-10)

```text
No detengas ni modifiques los servicios del otro proyecto. Usa PostgreSQL 5434, API 8081 y
Next.js 3002, preferiblemente con .env. Antes de migrar, demuestra que ningún comando destructivo
puede alcanzar otra base. Instala dependencias con npm ci y go mod download, ejecuta todas las
pruebas y verifica el flujo de reserva. Sin commits.
```

**Uso real:** creó un `.env` local (ignorado) con los puertos aprobados. Antes de migrar comprobó el proyecto Compose, el volumen nuevo y que `localhost:5434` respondía con PostgreSQL 16 (el otro proyecto usa la 18). Resultados: unitarias OK, integración 5/5, E2E 3/3, tipado y build OK. Como el puerto 3000 estaba fijo en `package.json`, arrancó el frontend con `npx next start -p 3002` sin tocar archivos versionados.

### Prompts 3 y 4 — Análisis de brechas y plan de ejecución (2026-12-10 y 2026-12-14)

```text
Crea la rama final-project-hppy desde 9408e3a. Analiza las brechas entre la Entrega 2 y la
Entrega Final y prepara un plan para HU-001, HU-002 y HU-003 con SDD, criterios y pruebas,
incluido WEB_PORT y el README para macOS. [...] Actúa como Tech Lead y diseñador frontend
senior: propone además un sistema de diseño editorial moderno y un plan en fases verificables,
sin implementar.
```

**Uso real:** creó `final-project-hppy` y propuso las fases F0–F8 y las decisiones D1–D11, con su recomendación mínima para cada una.

### Prompt 5 — Aprobación de decisiones, F0 y F1 (2026-12-14)

```text
Apruebo D1 a D10 con estas precisiones: JWT con expiración, bcrypt y cookie HttpOnly; contenidos
turísticos reales y verificables; fotografías auténticas con licencia y atribución, sin presentar
imágenes ilustrativas como reales; Playwright sin Vitest. D11: despliegue y CI opcionales.
Nuevo orden: F0, F1, F3, F4, F5, F6, F7, F2, F8. Implementa F0 y prepara F1 (specs, contratos,
ADR, criterios; tokens visuales y componentes base sin rediseño). Ejecuta las validaciones y
detente antes de F3.
```

**Uso real de la IA:**

1. **F0.** `Makefile` con `WEB_PORT ?= 3000` (`make web` y `make web-prod` usan `npx next … -p $(WEB_PORT)`); `.env.example` con `WEB_PORT` y `WEB_URL` opcional; `playwright.config.ts` que usa `WEB_URL` o, si no existe, `WEB_PORT`; README §1.4 con requisitos de macOS y WSL2, tabla de puertos y cómo cambiarlos. `package.json` no cambió.
2. **Validación de F0.** `make -n` resolvió el puerto 3002 con el `.env` local y el 3000 sin él. Con `make web-prod` en el 3002: unitarias OK, integración 5/5, E2E 3/3 (usando el valor por defecto derivado de `WEB_PORT`) y tipado OK.
3. **F1.** Specs [SPEC-EF-00](docs/specs/final-00-decisiones.md) a [SPEC-EF-03](docs/specs/final-03-diseno-frontend.md), registro de fuentes [`attractions-sources.md`](docs/data/attractions-sources.md) (solo candidatos sin verificar), contrato ampliado a siete operaciones, ADR-P01 aceptada, HU-001 y HU-003, TICKET-001 y TICKET-003 actualizados y TICKET-004 a TICKET-008 nuevos.
4. **Contrastes de color.** Calculó los contrastes WCAG de la paleta antes de fijarla. El acento previsto (`#E2552D`, 3,8:1) no cumple AA para texto normal, así que quedó como decorativo y los botones usan `#B83E1C` (5,6:1).
5. **Validación de F1.** Lint con `@redocly/cli@1.25.0`: válido, 0 errores y 10 avisos de estilo del mismo tipo que en entregas anteriores. README §4 idéntico al canónico. Enlaces relativos de Markdown comprobados con un script.

**Decisiones humanas** (2026-12-14): D-EF-01 a D-EF-10 aprobadas; despliegue y CI opcionales; orden de fases F0 → F1 → F3 → F4 → F5 → F6 → F7 → F2 → F8.

**Propuestas nuevas de la IA:** D-EF-11 a D-EF-16 (SPEC-EF-00 §5), aprobadas en el Prompt 6.

**Sin hacer, por indicación expresa:** implementación de F3 y siguientes, commits, push y Pull Request.

### Prompt 6 — Aprobación de D-EF-11 a D-EF-16, cierre de F0/F1 e inicio de F3 (2026-12-14)

```text
Apruebo D-EF-11, D-EF-12, D-EF-13, D-EF-15 y D-EF-16. D-EF-14 se aprueba con ajustes: logging
estructurado de autenticación y resoluciones con fecha, evento, resultado e identificadores, sin
contraseñas, JWT ni datos personales innecesarios; documentar que es trazabilidad operativa básica
y no auditoría persistente; no declarar RN-35 satisfecha por completo. Actualiza specs, ADR y
contratos, valida, revisa el diff y haz un commit local de F0/F1 (sin push). Después inicia F3
con SDD: investiga atractivos reales y fotos con licencia, sin inventar descripciones,
coordenadas, autores, licencias ni fuentes. Detente antes del commit de F3.
```

**Uso real (cierre de F0/F1):** las seis decisiones se reflejaron en SPEC-EF-00 §5 (con los ajustes de D-EF-14), SPEC-EF-01, SPEC-EF-02 (nuevo §3.1 de trazabilidad y prueba INT-LOG01), ADR-P01, `openapi.yaml` y README §4, HU-003, TICKET-004 a TICKET-006, `business-flows.md` (RN-35 parcial) y `security.md` §9.

**Uso real (F3, HU-001 backend):**

- Se escribieron primero las pruebas: UNIT-A01 (y dos más de normalización y paginación) e INT-A01 a INT-A14. Fallaron como se esperaba: el paquete de controladores no compilaba y la integración respondía `relation "attractions" does not exist`.
- Se implementaron la migración `000002_attractions` (up/down), el seed `002_attractions.sql` y el flujo Controller → Service → Repository para `GET /attractions` y `GET /categories`.
- El contenido se investigó en Wikipedia en español (revisiones fijadas por `oldid`) y Wikimedia Commons. La revisión visual descartó dos fotos que no mostraban el lugar.
- Se cargaron 11 atractivos reales y 10 fotos CC BY-SA con su atribución. Gastronómico queda vacío y Bararida sin foto; no se inventó contenido.
- Todas las suites quedaron en verde y se comprobó la reversión de la migración. El commit de F3 queda **pendiente de la revisión del responsable**.

### Prompt 7 — Revisión final adversarial de F3 y preparación de F4 (2026-12-17)

```text
Apruebo funcionalmente el backend de atractivos. Antes del commit, haz una revisión final
adversarial limitada a F3: código (capas, errores, SQL parametrizado, paginación estable, sin
N+1, coherencia con las specs, reservas intactas), contenido turístico contra sus fuentes,
licencias de cada foto en Commons y metadatos para los créditos de F4, pruebas, contrato, lint,
Git y secretos, sin resetear la base de desarrollo. Si todo está bien, haz el commit local de F3
(sin push ni PR) y presenta el plan de componentes de F4 sin empezarlo.
```

**Uso real:**

- **Problema encontrado y corregido:** un `q` o `category` con byte nulo o UTF-8 inválido producía un `500`, porque PostgreSQL rechaza ese texto. Ahora el Service lo valida y responde `400`. Se siguió el ciclo RED → GREEN con 4 casos nuevos en UNIT-A01 y la regla quedó en SPEC-EF-01 §3.
- **Contenido:** las descripciones se volvieron a contrastar con sus fuentes y no requirieron cambios.
- **Fotos:** las 10 licencias se volvieron a consultar en la API de Commons y coinciden. Se añadió `CREDITOS.md` junto a las fotos.
- **Migración:** la reversión se comprobó solo en `descubre_test`.

### Prompt 8 — F4: frontend del catálogo de atractivos (2026-12-17)

```text
Apruebo el commit 039987f y autorizo F4. Descarga Bricolage Grotesque e Inter desde sus
repositorios oficiales (WOFF2, next/font/local, licencias OFL y procedencia documentadas, sin
dependencias npm). Implementa /atractivos según final-03-diseno-frontend.md: consulta real,
búsqueda, categorías, paginación, estados de carga, vacío y error, créditos visibles de las
fotos, placeholder sin imagen, responsive y accesible, con los filtros en la URL. Diseño
moderno y editorial, sin tarjetas genéricas ni dependencias de animación. Corrige las
coordenadas ficticias del ejemplo OpenAPI y sincroniza el README. Spec → RED → GREEN →
refactor → validación; verifica 360, 768 y 1280 px y el error de API de forma reproducible.
No hagas commit de F4.
```

**Uso real:**

- **Spec:** se actualizaron SPEC-EF-01 §7 (interfaz) y §8 (E2E-A01 a E2E-A08), y SPEC-EF-03 (procedencia de las fuentes).
- **RED:** fallaron 9 E2E porque la ruta no existía; E2E-A05 se omitió hasta tener su instancia.
- **GREEN:** se crearon la página, los componentes y los tokens. Pasan los 13 E2E, incluidos los de reservas.
- **Problemas encontrados:**
  - Un build sin `.env` hizo que el proxy apuntara a `localhost:8080`, la API de otro proyecto. Se comprobó, solo leyendo, que esa API respondió 404 y no registró escrituras.
  - La cabecera desbordaba a 360 px.
  - `getByRole('alert')` también encontraba el anunciador de rutas de Next.
  - Dos E2E fallaban de forma intermitente por la carrera entre la URL y los resultados, y por pulsar Tab durante la carga. Se diagnosticaron y se corrigieron con esperas explícitas; la suite pasó 195 de 195 veces.
- **Fuentes:** Inter salió del repositorio oficial. El de Bricolage solo publica TTF, así que su WOFF2 se tomó de Google Fonts, su canal de distribución.
- **Pendiente:** revisión visual del responsable antes del commit.

### Prompt 9 — Ajustes previos al commit de F4 (2026-12-17)

```text
F4 aprobada funcionalmente, sin commit todavía. Copia cuatro capturas a docs/delivery/review-f4/.
Haz que build y tests nunca usen por accidente la API de otro proyecto: sin API_URL, una
configuración local explícita o un fallo claro, sin romper el entorno reproducible. Aclara el
número exacto de E2E, verifica que reservas no cambia y vuelve a ejecutar typecheck, build y E2E.
```

**Uso real:**

- Se eliminaron los valores por defecto que, en este equipo, apuntaban a otro proyecto:
  - `API_URL` en `next.config.ts` y en `services/api.ts`;
  - `WEB_PORT` en `playwright.config.ts` y en el `Makefile`;
  - `DATABASE_URL` en `booking-request.spec.ts`.
- Si falta alguno de ellos, ahora todo se detiene con un mensaje claro.
- `tests/e2e/global-setup.ts` comprueba, solo leyendo, que el frontend y la base son los de este proyecto antes de ejecutar ningún test.
- Un primer intento falló porque el `export` global del `Makefile` también exportaba la macro `require`; se corrigió con `unexport`.
- **Resultados:** `make test-e2e` da 12 pasados y 1 omitido (E2E-A05); con `E2E_API_DOWN_URL` pasan los 13. La reserva del E2E se guardó en la base del proyecto.

### Prompt 10 — Ejecución autónoma de F4 a F8 (2026-12-17)

```text
Completar hoy la entrega: cerrar F4 con evidencias y commit; F5 autenticación ADMIN
(JWT HS256 8 h, bcrypt, AUTH_SECRET obligatorio, middleware con rol y estado activo,
cookie HttpOnly, logs sin secretos); F6 bandeja y resolución atómica con 409; F7 panel
/admin/login y /admin/solicitudes; F2 rediseño editorial; F8 certificación y documentación.
Commits locales por fase, sin push ni PR, sin afectar otros proyectos.
```

**Uso real en F5:**

- Implementación según SPEC-EF-02 §3 y ADR-P01, sin cambiar el contrato: migración `000003_users`, `UserRepository`, `AuthService` (login y `Authorize`), `AccountService` (`create-admin`), `AuthController.Login` y `RequireAdmin`.
- Log JSON con `log/slog`; el `middleware.Logger` de Chi (texto) se sustituyó por uno JSON que registra la ruta sin query.
- **Error detectado por la IA:** una aserción del test de log suponía dos campos JSON contiguos (`result` y `reason`) y entre ellos estaba `request_id`; se corrigió la prueba, no el código.
- **Error de configuración detectado:** `ADMIN_NAME` con un espacio sin comillas rompía `set -a; . ./.env`. Se usa un valor sin espacios y `.env.example` lo advierte.
- Decisión conservadora: el login solo emite token a cuentas `ADMIN` activas; un `TOURIST` recibe el mismo `401` genérico. El `403` se aplica a un token válido cuyo usuario ya no es `ADMIN` en la base (D-EF-13).

**Uso real en F6:**

- `GET /booking-requests` y `PATCH /booking-requests/{id}/status` detrás de `RequireAdmin`, según SPEC-EF-02 §4 y sin cambios de forma en el contrato.
- Recuento y página en una transacción de solo lectura, como en F3. La resolución es una sola sentencia `UPDATE … WHERE id = $1 AND status = 'PENDING' RETURNING`; si no actualiza filas, se distingue `404` de `409`.
- `BookingStatusUpdate` declara `additionalProperties: false`, así que el `PATCH` rechaza propiedades adicionales (el `POST` público sigue ignorándolas, D-E2-09).
- **Verificación adversarial:** una mutación temporal que quitaba la condición `status = 'PENDING'` hizo fallar INT-S03, INT-S04 y el log. Se restauró el código.
- **Error de la IA corregido antes del commit:** un comentario del OpenAPI hablaba de "ocho operaciones" cuando el contrato tiene siete.

**Uso real en F7:**

- Panel según SPEC-EF-02 §5: `/admin/login` (Server Action con `useActionState`), `/admin/solicitudes` (Server Component), `proxy.ts` (convención de Next.js 16 que sustituye a `middleware`, consultada en `node_modules/next/dist/docs`) y `/admin/sesion-expirada`.
- El JWT se guarda solo en la cookie `db_admin_session` (`HttpOnly`, `SameSite=Strict`, `Secure` con HTTPS). Las llamadas a la API con el token salen únicamente del servidor Next.js.
- **Problema detectado al revisar capturas:** en dos columnas, una tarjeta con el detalle abierto estiraba a su vecina. Se corrigió con `align-items: start`. Unas primeras capturas salieron en blanco porque React revela los límites de Suspense con un pequeño retraso; el script de capturas ahora espera al contenido (los E2E ya lo hacían).
- Desviación documentada en la spec: tarjetas en lugar de tabla, para que la bandeja no necesite desplazamiento horizontal a 360 px.

**Uso real en F2:**

- Rediseño según SPEC-EF-03 §5:
  - home editorial con la foto de la Catedral y su crédito, leídos de la API (no duplicados en el código);
  - listado movido a `/alojamientos`;
  - formulario de solicitud con CSS Modules sin tocar su lógica (se comparó la función `onSubmit` antes y después: idéntica);
  - `SiteFooter` con "Administración" y página 404 propia.
- Se eliminaron las clases y alias heredados de la Entrega 2 de `globals.css`.
- En `booking-request.spec.ts` solo cambió la URL de entrada, como permite EF3-AC01.
- **Errores detectados por la verificación y corregidos:**
  - La banda decorativa del hero provocaba scroll horizontal a 360 y 768 px; lo detectó `design.spec.ts` y se limitó a escritorio.
  - Al revisar capturas, la primera pieza de "Para empezar" aparecía aplastada en una columna: la rejilla usa `nth-child` contando la pieza destacada. Se añadió una variante `noLead` y una aserción de regresión.
- Contraste de los colores nuevos calculado con la fórmula WCAG: todos cumplen AA.

### Prompt — Misión autónoma F4 → F8 (2026-12-17)

```text
MISIÓN: COMPLETAR AUTÓNOMAMENTE LA ENTREGA FINAL DE AI4DEVS HOY. Ejecuta F4 → F5 → F6 → F7 →
F2 → F8 sin pedir aprobaciones intermedias, con commits locales por fase. Sin push ni PR; no
modificar main ni feature/entrega-2-hppy; no tocar contenedores de otros proyectos; no subir
secretos; no inventar resultados; no ampliar el alcance (sin 3D, mapas, pagos, cuentas de
turista, registro público, OAuth ni notificaciones). Ante una duda de alcance o seguridad,
elegir la alternativa conservadora y documentarla. Informe de cierre único.
```

**Uso real en F8:**

- **Verificación completa:** `go vet`, unitarias, integración (×3), E2E normal, E2E con A05 y E2E `--repeat-each=3`, typecheck, build, `govulncheck`, `npm audit`, lint OpenAPI, migraciones `up` → `down` → `up` en una base aislada y auditoría de secretos.
- **Hallazgo real:** `govulncheck` informó de 16 vulnerabilidades alcanzables de la biblioteca estándar de go1.26.5. Se fijó `toolchain go1.26.12` en `go.mod`: la siguiente ejecución dio "No vulnerabilities found" y todas las suites volvieron a pasar.
- **Documentación:** se actualizaron el README, las historias, el modelo de datos y la trazabilidad, y se creó `docs/delivery/final/`.
- **Sin vídeo:** no se grabó ninguno; hay un guion.
- **Sin publicar:** la rama no se ha publicado.

### Prompt 11 — Auditoría definitiva de la entrega (2026-12-18)

```text
Verificar el estado real del proyecto contra la consigna y dejarlo listo para presentar,
sin funcionalidades nuevas. Alcance congelado en HU-001, HU-002 y HU-003: Motion, el
directorio de hoteles reales, mapas y tours no son requisitos. Matriz REQUISITO | EVIDENCIA |
ESTADO | BRECHA | ACCIÓN; pruebas reales sobre el commit a entregar; instalación siguiendo el
README como un evaluador nuevo; revisión de prompts.md. Sin push, sin PR, sin merge a main.
```

**Uso real:**

- **Decisión humana:** congelar el alcance y dejar fuera de la entrega dos trabajos posteriores a F8, sin integrarlos:
  - el rediseño con animaciones (Motion), sin commit;
  - el directorio de alojamientos reales, en la rama local `feature/alojamientos-reales`.
- **Instalación desde cero:** clon limpio de `final-project-hppy` en una carpeta temporal, `.env` creado desde `.env.example` y los pasos del README §1.4 en orden, con puertos libres y una base PostgreSQL propia, sin tocar la de desarrollo.
  - `db-migrate`, `db-seed` dos veces (idempotente), `admin-create` y su rechazo de un correo repetido.
  - `db-rollback` (0 tablas), `db-migrate` (8 tablas).
- **Verificación:** unitarias, integración ×3, E2E (normal, con A05 y `--repeat-each=3`), typecheck, build, `govulncheck`, `npm audit`, lint OpenAPI, recorrido de las tres historias contra la API y comprobación de `401`, `403` y `409`. Resultados en `docs/delivery/final/resultados/06-auditoria-final.txt`.
- **Inconsistencias corregidas por la auditoría:**
  - §9.5 seguía listando `govulncheck` y la cobertura como mecanismos previstos, aunque F8 los ejecutó.
  - §9.1 no tenía la fila de la Entrega Final.
  - El guion de demostración resumía el E2E como "25 en verde". Sin la segunda instancia de A05, el resultado es 24 que pasan y 1 omitida.

## 11. Ampliación — Directorio de alojamientos reales (SPEC-EF-04)

### Prompt — Análisis del CSV de candidatos (2026-12-18)

```text
Ampliación del catálogo de alojamientos reales a partir de un CSV de 58 candidatos, sin
scraping no autorizado ni alterar el MVP académico. Separar verificados de candidatos;
modalidades DIRECTORIO y SOLICITUD_HABILITADA; no inventar precios, disponibilidad,
comodidades ni contacto; no copiar contenido de Airbnb o Booking; no exponer ubicaciones
privadas; conservar los datos demo. Presentar el análisis SDD antes de programar.
```

**Uso real:**

- La IA perfiló el CSV y detectó tres problemas:
  - 23 filas solo citaban un directorio histórico;
  - 9 no tenían fuente;
  - 11 eran anuncios de Airbnb con nombres de anfitriones.
- También vio que la regla de reservas aceptaba cualquier alojamiento activo, lo que habría abierto las solicitudes a los establecimientos del directorio.

### Prompt — Implementación aprobada (2026-12-18)

```text
Apruebo SPEC-EF-04. Excluir Airbnb; worktree independiente desde 959782f en
feature/alojamientos-reales sin tocar la iteración de Motion; vigencia de 12 meses; datos demo
con nombres y UUID; nunca habilitar solicitudes reales sin autorización documentada. Investigar
y verificar activamente hoteles y posadas de Barquisimeto y Cabudare en fuentes oficiales.
Fases A (spec) → B (backend) → C (frontend) → D (verificación real) → E (certificación).
Commits locales por etapa; sin push ni PR.
```

**Decisiones del responsable:** D-EF-17 a D-EF-24 en [SPEC-EF-04 §2](docs/specs/final-04-alojamientos-reales.md#2-decisiones-aprobadas).

### Prompt — Revisión de calidad antes de integrar (2026-12-18)

```text
Apruebo funcionalmente las fases A–E. Antes de integrar: comprobar si las siete fuentes son
realmente oficiales o de terceros; no considerar la fecha de modificación de un sitio como prueba
de que el alojamiento opera; mantener como pendientes los que no puedan confirmarse; revisar los
dos registros de hotelesaeropuerto.com; confirmar las reglas de autorización en base de datos y
backend; distinguir los datos demo; mantener la separación con Motion. Sin merge ni push.
```

**Uso real:**

- **Titularidad:** la IA revisó los siete sitios (derechos, razón social, RIF, dominio del correo y desarrollador acreditado). Los siete son del propio establecimiento; las agencias web solo figuran como desarrolladoras.
- **`hotelesaeropuerto.com`:** es el sitio de un operador con dos sedes, cada una con dirección y RIF propios.
- **Evidencia independiente:** la buscó para los siete y solo la encontró, legible y reciente, para Lidotel, Trinitarias y Biotel. Una nota sobre Jirahara rechazaba la consulta (HTTP 403), así que no se usó.
- **Cambios:**
  - nuevo criterio 5 y decisión D-EF-25;
  - migración aditiva `000005`;
  - retirada controlada de los cuatro publicados sin evidencia;
  - pruebas nuevas y pruebas de mutación.
- **Hallazgo propio:** el procedimiento de integración entregado usaba `make db-migrate`, que falla sobre una base existente. Se corrigió.

### Prompt — Integración final de Motion y alojamientos (2026-12-18)

```text
Cambiamos la instrucción anterior: no hacer push ni actuar sobre Typeform. Consolidar en
final-project-hppy el MVP certificado (bb2ecf7), Motion (sin commit) y el directorio de
alojamientos reales (feature/alojamientos-reales), con Home animada, catálogo, hoteles reales
visibles sin reserva, demo identificados, panel ADMIN, documentación y pruebas al día.
Proteger el trabajo existente; sin reset ni clean. No publicar los nombres de anfitriones:
si el historial los contiene, integrar de forma limpia. Respaldo antes de tocar la base,
sin tocar Piletero ni marketplace. Servicios en 3002, 8081 y 5434. Si la revisión de fuentes
reduce los publicables, usar solo los verificados e informar los pendientes.
```

**Uso real:**

- **Decisión humana:** integrar Motion y el directorio en la rama final. Esto sustituye la decisión del Prompt 11 de dejarlos fuera.
- **Motion:** se certificó tal como estaba (E2E 27 de 27; 81 de 81 con `--repeat-each=3`) y se hizo su commit sin cambios.
- **Integración limpia:** con `git merge --squash` en lugar de un merge. El commit `9285226` de la rama de alojamientos contenía dos nombres de anfitriones en una evidencia; el squash solo trae el estado final, que no los contiene. La rama original queda como respaldo local.
- **Alojamientos publicados:** el responsable esperaba 7, pero la revisión de calidad (D-EF-25) los dejó en **3**: Lidotel Barquisimeto, Hotel Trinitarias Suites y Biotel Suites. Se publicaron solo esos; los otros 4 siguen pendientes y se informaron.
- **Base de desarrollo:** respaldo con `pg_dump`, migraciones `000004` y `000005` aplicadas a mano (no `make db-migrate`, que reaplica desde `000001`), seeds idempotentes y `make directory-load APPLY=1`. Una instalación desde cero en una base temporal confirmó el mismo resultado.
- **Ajustes:**
  - el directorio usa `Reveal` para alinearse con Motion;
  - nueva E2E `EF4-AC13`: los reales publicados aparecen sin botón de reserva;
  - la prueba de contenido oculto de Motion también recorre `/alojamientos`.
- **Errores de la IA detectados y corregidos:**
  - el script de recorrido buscaba los resultados del catálogo como `h3` (son `h2`);
  - comprobaba la bandeja antes de que se pintara la solicitud.

  Ninguno afectaba a la aplicación.
- **Control de permisos:** el clasificador del modo automático bloqueó un `UPDATE` de prueba sobre la base de desarrollo, que buscaba demostrar la restricción de autorización. No se intentó saltar el bloqueo: esa regla ya la cubre la prueba de integración D03, en la base de test.
- **Resultados:** `docs/delivery/evidence/integracion/README.md`.

### Prompt — Limpieza controlada antes de publicar (2026-12-19)

```text
Aprobada la integración (3581ba9). Limpieza final: eliminar solo las solicitudes de pruebas
identificables sin ambigüedad; revisar los ~40 MB de evidencias conservando las capturas
necesarias y las referenciadas; confirmar reales sin reserva y demo con reserva; pruebas
afectadas; Git limpio; commit de cierre solo si cambian archivos. Sin push, PR ni Typeform.
```

**Uso real:**

- **Solicitudes:** se borraron las 78 de prueba, con un filtro exacto por nombre y correo (dominios reservados), después de exportarlas fuera del repositorio. No había solicitudes reales.
- **Hallazgo de la IA sobre las evidencias:**
  - recomprimir los PNG en un commit nuevo aumentaría el tamaño del push, porque los originales ya están en commits locales anteriores;
  - se deshizo la compresión;
  - se documentó que reducir el peso exige reescribir esos commits, decisión que corresponde al responsable.
- **Verificación:** reales con `404 SERVICE_NOT_AVAILABLE`, demo con 201 `PENDING`, E2E 33 de 33 e integración 35 de 35.

### Prompt — Cierre contra el checklist oficial de la Lección 3 (2026-12-19)

```text
Cerrar la entrega contra el checklist oficial: README fiel al código (ficha, arquitectura,
stack, modelo implementado, HU y tickets, endpoints, instalación, .env.example, migraciones,
seeds, admin de demostración, pasos de verificación, pruebas y limitaciones); prompts.md con
herramientas, modelos, contexto, 3–5 workflows, SDD, errores de IA y decisiones humanas;
pruebas sobre el commit definitivo; opción A (repositorio accesible, sin vídeo ni despliegue);
seguridad del historial; publicar final-project-hppy sin reescribir commits; comprobar el
acceso de LIDR-AI4Devs. No completar el Typeform.
```

**Uso real:**

- **Verificación como evaluador nuevo:** clon limpio de `f893d54` y solo los pasos del README §1.4, con puertos y base propios:
  - `db-up`, `db-migrate`, `db-seed` dos veces (idempotente), `admin-create` y `directory-load APPLY=1`;
  - unitarias, integración ×3, E2E con y sin A05, typecheck, build y lint OpenAPI;
  - recorrido en el navegador de HU-001, HU-002 y HU-003.
- **Brechas documentales encontradas por la IA y corregidas:**
  - el README describía el modelo de datos solo como planificado; ahora dice qué está implementado (9 tablas, migraciones `000001` a `000005`);
  - faltaban en el README un stack con versiones y las limitaciones conocidas;
  - los tickets seguían diciendo «8 de 15 tablas»;
  - §9.2 no recogía las herramientas de la Entrega Final, y §9.3 solo destacaba workflows de las Entregas 1 y 2.
- **Acceso del evaluador:** el repositorio es público, así que `LIDR-AI4Devs` tiene lectura sin ser colaborador. No se cambió la visibilidad.
- **Decisión humana:** publicar la rama sin reescribir commits. Las evidencias de Motion se publican tal como están.


### Prompt — Requisitos del Typeform: credenciales, flujos y rama (2026-12-19)

```text
Resolver los faltantes del Typeform sin ampliar el desarrollo: ejemplo de ADMIN_EMAIL y
ADMIN_PASSWORD solo para ejecución local, con advertencia de no usarlos en un despliegue
público; pasos completos de HU-001, HU-002 y HU-003 para un evaluador nuevo; commit documental
en final-project-hppy y rama finalproject-hppy en el mismo SHA, publicando solo esas dos
referencias. Sin despliegue: solo una estimación para una demo aislada con Coolify.
```

**Uso real:**

- **Análisis previo de la IA:** el Typeform pedía credenciales de prueba, flujos, enlace de despliegue y una rama con otra nomenclatura. Contra `618967f`:
  - el acceso de administrador era reproducible, pero sin credenciales literales;
  - HU-001 no tenía pasos de verificación;
  - no existía una URL pública de la aplicación;
  - `finalproject-hppy` (formulario) no coincidía con `final-project-hppy` (Lección 3).
- **Decisión humana:**
  - publicar credenciales ficticias solo para instalaciones locales (`admin.demo@example.com` / `Demo-Local-2026`), con la advertencia expresa de no usarlas en un despliegue;
  - crear la rama alternativa en el mismo SHA, sin renombrar ni reescribir nada;
  - aplazar el despliegue.
- **Errores de la IA corregidos antes del commit:** el primer borrador de HU-001 indicaba pulsar «Limpiar filtros» tras una búsqueda con resultados, pero ese enlace solo aparece cuando no hay coincidencias. Se cambió por volver con «Atractivos». También se sustituyó un «error genérico» por el mensaje literal del login.
- **Validación:** clon limpio del commit `8442209`, `.env` con las credenciales del README y un recorrido automatizado que sigue §1.4.5 tal como está escrito.
  - Resultado: 26 comprobaciones, todas pasan, en 3 rondas consecutivas. E2E: 32 pasan y 1 se omite (A05).
  - El recorrido encontró una imprecisión: la pantalla muestra el estado como «Pendiente de revisión (PENDING)», no solo `PENDING`. Se citó literal en un commit posterior.
  - Los primeros fallos del recorrido eran del propio script: leía la pantalla antes de que terminara de pintarse y comparaba textos que el CSS pone en mayúsculas. No eran del README.

### Prompt — Demo pública en Vercel + Neon (2026-12-19/20)

```text
Desplegar Descubre Barquisimeto públicamente con Vercel (Next.js + backend Go/Chi como
servicio Go) y Neon, sin VPS ni tocar otros proyectos, en la rama deploy/vercel-demo.
Adaptación mínima, sin reescribir la arquitectura ni migrar el backend. Seguridad: datos de
demostración, aviso de no introducir datos personales, sin reservas a hoteles reales, HTTPS y
cookies seguras, límite de intentos de login, credenciales nuevas, secretos solo en variables
de entorno. Verificar todo contra la URL pública antes de declararlo exitoso.
```

**Uso real:**

- **Investigación de la IA:** se leyó la documentación oficial vigente de Vercel (runtime Go, Services, firewall, límites) y de Neon (variables de la integración, *pooling*).
  - Decisión: dos proyectos Vercel en lugar de un proyecto con *Services*.
  - Motivo: *Services* está en beta, no documenta Go y el runtime Go exige `go.mod` en la raíz del proyecto, que aquí está en `backend/`.
- **Adaptación mínima:** se activa solo con variables nuevas, así que la instalación local no cambia.
  - `PORT` como alternativa a `API_PORT`.
  - `LoginGuard`: token compartido entre la web y la API, más un límite de fallos por IP.
  - Aviso de demo.
  - Pruebas unitarias nuevas.
  - En local se probó con el modo desactivado y activado: E2E 32 pasan y 1 se omite en ambos casos, y el recorrido del README da 26/26.
- **Intervención humana:**
  - login en Vercel (flujo de dispositivo);
  - creación del recurso Neon `descubre-demo-db`, que el modo automático bloqueó a propósito;
  - aprobación para publicar la regla del firewall.
- **Errores encontrados y corregidos:**
  - Los proyectos creados por CLI no tenían *framework preset*: el primer despliegue de cada uno devolvía 404 en todas las rutas. Se fijó `framework` en `backend/vercel.json` (`go`) y en `frontend/vercel.json` (`nextjs`).
  - El límite en memoria de `LoginGuard` no se activó en producción: 12 fallos dieron 12 respuestas 401, porque Vercel reparte las peticiones entre instancias. Se documentó como limitación y se añadió la regla del WAF de Vercel (10 `POST /admin/login` por IP cada 10 minutos).
  - La primera E2E contra producción tuvo 3 fallos de red porque el equipo entró en reposo. Repetidas con `caffeinate`: 14/14.
- **Resultado:** la URL pública https://descubre-barquisimeto.vercel.app quedó verificada. Detalle en `docs/delivery/final/despliegue-vercel.md`.

### Prompt — Ajustes finales del despliegue (2026-12-20)

```text
Publicar la regla «Limitar login admin» del firewall de Vercel, comprobando antes que solo
afecta al login de Descubre Barquisimeto, y verificar que el límite funciona y que un
administrador legítimo puede entrar. Eliminar por completo el cintillo «Demo académica» sin
dejar huecos en la cabecera. Validar el despliegue (tres historias, navegación, móvil).
Actualizar README y prompts.md. Publicar en final-project-hppy y finalproject-hppy en el mismo
SHA, sin reescribir el historial. Sin tocar main, otros proyectos ni el Typeform, que ya se
envió.
```

**Uso real:**

- **Firewall:** antes de publicar se comprobó el alcance. La regla está en la configuración del proyecto `descubre-barquisimeto`, no del equipo, y solo afecta a `POST /admin/login`. `vendify`, `tbrf-cli` y la API no tienen reglas. Publicada con la aprobación del usuario. Al superar el límite responde 429; `GET` y el resto del sitio, 200.
- **Cintillo:** se eliminaron `DemoNotice` y su CSS, y `layout.tsx` volvió a ser idéntico al de `ab39d23`. La variable `PUBLIC_DEMO_NOTICE` queda en Vercel sin efecto, porque la CLI exige otra confirmación humana para borrarla.
- **Arquitectura:** README §2.4 documenta Vercel + Neon como el despliegue definitivo; el plan con Coolify queda como diseño original.
- **Validación:** web y API desplegadas de nuevo desde `ca0999c`. Recorrido del README 26/26 y E2E con 32 que pasan y 1 omitida, contra la URL pública. En móvil y escritorio, sin cintillo, sin huecos y sin errores de consola.
- **Limitación detectada:** con el bloqueo del firewall activo, la página de login muestra la respuesta «Too Many Requests» de Vercel en lugar del formulario. Se documentó; no se añadió ninguna funcionalidad para tratarla.
