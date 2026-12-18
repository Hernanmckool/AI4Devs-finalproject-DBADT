# Fuentes del directorio de alojamientos reales (SPEC-EF-04)

> **Verificación:** 2026-12-18, con **revisión de calidad** el mismo día (D-EF-25).
> **Registro versionado:** [`database/data/accommodation-verification.csv`](../../database/data/accommodation-verification.csv).
> **Criterios:** [SPEC-EF-04 §6](../specs/final-04-alojamientos-reales.md#6-criterios-de-verificación-y-publicación-d-ef-20).
> **Vigencia:** cada ficha caduca a los 12 meses (2027-12-18). Después deja de mostrarse hasta que se vuelva a verificar.

## 1. Método

- **Origen de los candidatos:**
  - el CSV de investigación (58 filas);
  - tres candidatos nuevos aparecidos en la búsqueda.
- **Exclusiones:** las 11 filas de Airbnb se excluyeron antes de importar (D-EF-19). Ni sus títulos ni sus URL están en el repositorio.
- **Búsqueda:** se usó un buscador web. Las plataformas de reservas y reseñas y los directorios solo sirvieron como pista, nunca como fuente.
- **Consulta de cada página:** una petición por página, a mano y tras comprobar su `robots.txt`. No hubo rastreo masivo.
- **Criterios para publicar** (SPEC-EF-04 §6). Se exigen los cinco:
  1. **Fuente oficial:** sitio publicado por el propio establecimiento o su cadena.
  2. **Identidad:** nombre y localidad.
  3. **Canal propio:** de reservas o contacto.
  4. **Vigencia del sitio:** de 12 meses o menos.
  5. **Operación (D-EF-25):** una publicación independiente, fechada dentro de los 12 meses y leída de primera mano, que muestre el establecimiento operando.
- **Señales que no cuentan:**
  - el año del pie de página;
  - una fecha de modificación del sitio, por sí sola;
  - las redes sociales del propio establecimiento;
  - las reseñas de plataformas;
  - una nota que solo aparece en un buscador y cuyo sitio rechaza la consulta.
- **Qué no se copió:** ni textos, ni fotos, ni reseñas, ni precios, ni servicios. Solo se publican el nombre, el tipo, la localidad, la zona que indica el propio sitio, el enlace oficial y la fecha y el método de verificación.
- **Limitación:** prueba que el establecimiento existe, opera y tiene un canal oficial. **No** prueba su disponibilidad ni su calidad.

## 2. Resumen

| Concepto | Cantidad |
|---|---|
| Filas del CSV de investigación | 58 |
| Excluidas antes de importar (Airbnb) | 11 |
| Candidatos nuevos encontrados en la búsqueda | 3 |
| **Candidatos evaluados** | **50** |
| Verificados con los cinco criterios | 3 |
| **Publicables y publicados en el directorio** | **3** |
| Pendientes | 44 (4 de ellos retirados en la revisión de calidad) |
| Descartados | 3 |
| Posibles duplicados detectados (revisión humana) | 6 candidatos en 3 grupos, además del homónimo demo |

## 3. Publicados (modo `DIRECTORIO`)

Ninguno admite solicitudes a través de Descubre Barquisimeto. Hace falta una autorización escrita del establecimiento (D-EF-22).

| Establecimiento | Sitio oficial (titularidad) | Vigencia del sitio | Evidencia independiente de operación |
|---|---|---|---|
| **Lidotel Barquisimeto** · Hotel · Barquisimeto · C.C. Sambil | <https://lidotel.com/lidotel-barquisimeto/> (Cadena Lidotel; correo de reservas en `lidotel.com`) | dateModified 2026-08-07 en los datos estructurados de la página | [El Informante, 2026-12-02: piso deluxe y restauración del mural del hotel (también 2026-11-11: XVII aniversario)](https://www.elinformanteve.com/2026/12/lidotel-barquisimeto-celebro-la-llegada.html) |
| **Hotel Trinitarias Suites** · Hotel · Barquisimeto | <https://www.hoteltrinitarias.com/> (Propio; desarrollado por una agencia web) | la API pública de WordPress declara /contactanos/ modificada el 2026-10-07 y la portada el 2026-03-31 (el pie de página dice © 2022, texto estático no actualizado) | [Reporte Confidencial, 2026-12-17: concierto el 2026-12-18 en los espacios del hotel](https://reporteconfidencial.info/2026/12/17/porfi/) |
| **Biotel Suites** · Hotel · Barquisimeto | <https://biotelvzla.com/> (Propio; desarrollado por una agencia web) | la API pública de WordPress del sitio declara la portada modificada el 2026-06-18 | [Aguacate TV, 2026-10-29: Congreso Pineda 2026, del 2 al 6 de noviembre en el hotel (también 2026-09-26: Gala del Turismo de la Gobernación de Lara en su terraza)](https://aguacatetv.com/hospital-central-universitario-dr-antonio-maria-pineda-consolida-su-liderazgo-cientifico-en-el-decimo-cuarto-congreso-pineda-2026/) |

## 4. Revisión de calidad (2026-12-18)

Se revisaron los siete publicados iniciales con dos preguntas:

- ¿Es el sitio realmente oficial?
- ¿Hay evidencia de que el establecimiento funciona, más allá de la fecha de modificación de su sitio?

| Establecimiento | ¿Sitio oficial? | ¿Evidencia independiente de operación? | Resultado |
|---|---|---|---|
| Lidotel Barquisimeto | Sí: la página de la sede en el sitio de la cadena | Sí: dos notas de El Informante (noviembre y diciembre de 2026) | **Se mantiene** |
| Hotel Trinitarias Suites | Sí: propio. La agencia figura como desarrolladora; el «© 2022» es texto estático | Sí: Reporte Confidencial, 2026-12-17 | **Se mantiene** |
| Biotel Suites | Sí: propio, con su desarrollador acreditado | Sí: dos notas de Aguacate TV (septiembre y octubre de 2026) | **Se mantiene** |
| Hotel Jirahara | Sí: «© 2026 Hotel Jirahara C.A.», con correo de reservas en su dominio | No comprobable. La única nota reciente, de El Impulso (2026-10-04), rechaza la consulta (HTTP 403). Las reseñas fechadas solo están en plataformas | **Retirado → pendiente** |
| Hotel Crepúsculo | Sí: propio | No. Solo hay directorios sin fecha y plataformas de reseñas | **Retirado → pendiente** |
| Posada Aeropuerto del Este | Sí: el sitio del operador «Hoteles Aeropuerto», no un portal de terceros. Derechos a su nombre; lo desarrolló una agencia web | No. Solo hay directorios sin fecha | **Retirado → pendiente** |
| Hotel Aeropuerto (Oeste) | Ídem | No. Solo hay directorios sin fecha | **Retirado → pendiente** |

**Sobre `hotelesaeropuerto.com`:**

- Es el sitio de un operador con dos sedes:
  - la Este, en Calle 3 entre Carreras 1 y 2, Nueva Segovia;
  - la Oeste, en la Av. Los Horcones, entre la Av. Rotaria y la Av. La Salle.
- Cada sede tiene su propia página, dirección y RIF, y los RIF son distintos. Esto confirma que son dos establecimientos y no un duplicado. Se mantiene la resolución de la colisión.
- Lo que falta es una prueba independiente de que operan hoy. Por eso quedan pendientes, no descartados.

**Cómo se retiraron:** con `accommodations-directory review -apply`, que:

- borró las 4 fichas de directorio en una transacción;
- dejó sus candidatos en `PENDIENTE`, con el motivo.

No se tocó ninguna solicitud: había 51 antes y 51 después.

## 5. Posibles duplicados y su resolución

El importador marca estas coincidencias y nunca fusiona registros (D-EF-23).

| Grupo | Resolución |
|---|---|
| Hotel Aeropuerto y Posada Aeropuerto del Este | **Son dos establecimientos distintos:** las sedes Oeste y Este del mismo operador, con dirección y RIF propios. Ambos están pendientes por falta de evidencia de operación |
| Hotel Crepúsculo (real) y Hotel Crepúsculo Demo | **Son registros distintos.** El demo es ficticio (D-EF-21) y lleva la etiqueta «Demostración». El real está pendiente, así que hoy solo se muestra el demo, etiquetado |
| Posada La Rotaria, Aparta Hotel Rotaria y Hotel Rotaria Suites | **Sin resolver.** Ninguno tiene fuente. Siguen pendientes hasta que una persona confirme si son uno, dos o tres establecimientos |

## 6. Pendientes (no publicados)

| Candidato | Tipo | Localidad | Motivo |
|---|---|---|---|
| Hotel Aeropuerto | Hotel | Barquisimeto | Revisión 2026-12-18: página de la sede Oeste en el sitio del operador «Hoteles Aeropuerto» (derechos a su nombre, desarrollo web de Vitrina Digital), con dirección y RIF propios, distintos de los de la sede Este. No se encontró ninguna publicación independiente de los últimos 12 meses que muestre que opera; solo directorios sin fecha. La fecha de modificación del sitio no basta (§6, criterio 5). |
| Hotel Crepúsculo | Hotel | Barquisimeto | Revisión 2026-12-18: el sitio es propio, pero no se encontró ninguna publicación independiente de los últimos 12 meses que muestre que opera; solo directorios sin fecha y plataformas de reseñas. La fecha de modificación del sitio no basta (§6, criterio 5). |
| Hotel Jirahara | Hotel | Barquisimeto | Revisión 2026-12-18: el sitio es propio («© 2026 Hotel Jirahara C.A.», correo de reservas en su dominio), pero no hay evidencia independiente de operación que se pueda comprobar de primera mano. La única nota de prensa reciente encontrada (El Impulso, 2026-10-04) rechaza el acceso automatizado (HTTP 403) y no se lee por otras vías; las reseñas fechadas solo están en plataformas de reseñas, que no cuentan (§6). La fecha de modificación o el formulario del sitio no bastan. |
| Posada Aeropuerto del Este | Posada | Barquisimeto | Revisión 2026-12-18: página de la sede Este en el sitio del operador «Hoteles Aeropuerto» (derechos a su nombre, desarrollo web de Vitrina Digital), con dirección y RIF propios, distintos de los de la sede Oeste. No se encontró ninguna publicación independiente de los últimos 12 meses que muestre que opera; solo directorios sin fecha. La fecha de modificación del sitio no basta (§6, criterio 5). |
| Aparta Hotel Rotaria | Apartahotel | Barquisimeto | Sin fuente en el CSV y sin sitio oficial. Posible coincidencia con Posada La Rotaria y Hotel Rotaria Suites: revisión humana pendiente. |
| DECOTEL | Hotel | Barquisimeto | Solo aparece en agregadores (TripAdvisor, minube). El dominio decotel.com es un proveedor hotelero homónimo del Reino Unido. |
| Eco Boutique Plaza Hotel | Hotel | Barquisimeto | Única fuente: un artículo de prensa de 2016 (elimpulso.com); sin sitio oficial. |
| Hacienda Las Mercedes / Hotel Boutique | Hotel | Cabudare | Solo aparece en el directorio laraturismo.com; la búsqueda solo encontró anuncios de Airbnb (plataforma excluida). |
| Hotel Blue Loft | Hotel | Barquisimeto | El sitio oficial hotelblueloft.com responde con un error del servidor ("Requirements Not Met") el 2026-12-18. |
| Hotel El Portón | Hotel | Cabudare | Solo tiene perfil de Instagram (@hotel_elporton), que no se puede consultar sin iniciar sesión. |
| Hotel Hogar Canario Larense | Hotel | Barquisimeto | Solo aparece en TripAdvisor (agregador); sin sitio oficial. |
| Hotel La Estancia | Hotel | Cabudare | Sitio oficial hotellaestancia.com activo con motor de reservas, pero su última modificación declarada es del 2020-02-07 y el pie dice © 2019: sin señal de vigencia. Confirmar por contacto directo. |
| Hotel Los Leones | Hotel | Barquisimeto | Sitio oficial hotellosleones.com activo con página de reservaciones, pero su última modificación declarada es del 2024-03-17 (API de WordPress y sitemap): sin señal de vigencia en los últimos 12 meses. Confirmar por contacto directo. |
| Hotel Miami | Hotel | Barquisimeto | Solo aparece en el directorio laraturismo.com; sin sitio oficial. |
| Hotel Rotaria Suites | Hotel | Barquisimeto | Sin fuente en el CSV y sin sitio oficial. Posible coincidencia con Posada La Rotaria y Aparta Hotel Rotaria: revisión humana pendiente. |
| Hotel Solaire | Hotel | Barquisimeto | Sin sitio oficial; hotelsolaire.com es un hostal homónimo de Cáceres (España). |
| Hotel Tiffany | Hotel | Barquisimeto | Sitio oficial tiffanyhotel.com.ve con contenido de 2016 (desactualizado). El perfil de Instagram que enlaza no se puede consultar sin iniciar sesión. |
| Posada Colonial | Posada | Cabudare | Solo tiene una ficha en venaventours.com (operador turístico, no fuente oficial); sin sitio propio. |
| Posada Guaremal | Posada | Barquisimeto | Sitio oficial posadaguaremal.com con WhatsApp de reservas, pero la última modificación declarada es del 2024-06-11: sin señal de vigencia en los últimos 12 meses. |
| Posada La Rotaria | Posada | Barquisimeto | Sin fuente en el CSV y sin sitio oficial. Posible coincidencia con Hotel Rotaria Suites y Aparta Hotel Rotaria: revisión humana pendiente. |
| Posada Luna Azul | Posada | Cabudare | Solo aparece en el directorio laraturismo.com y en una página de Facebook; sin sitio oficial consultable. |
| Posada Vista al Valle | Posada | Cabudare | Solo tiene perfil de Instagram (@vistaalvalle), que no se puede consultar sin iniciar sesión. |
| West Plaza Hotel Suites | Hotel | Barquisimeto | Solo tiene perfil de Instagram (@westplazahotel), que no se puede consultar sin iniciar sesión. El dominio westplazahotel.com es de otra organización (homónimo). |
| Hotel Aranval | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Bonifran | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Cardenal | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Ibiza | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Jolly | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel La Colina | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel La Solana | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Las Cabañas | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Madeira Internacional | Hotel | Barquisimeto | Sin URL de fuente en el CSV; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Milenium | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Príncipe | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Regina | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Villa Blanca | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Hotel Yacambú | Hotel | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| La Cabaña Vzla | Posada | Barquisimeto | Sin URL de fuente en el CSV; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Posada Acapulco | Posada | Barquisimeto | Sin URL de fuente en el CSV; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Posada La Cumbre Encantada | Posada | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Posada La Segoviana | Posada | Barquisimeto | Solo figura en el directorio histórico barquisimeto.com; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Posada La Strada 54 | Posada | Barquisimeto | Sin URL de fuente en el CSV; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Posada Paraíso de Lara | Posada | Barquisimeto | Sin URL de fuente en el CSV; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |
| Posada Turística La Sagrada Familia | Posada | Barquisimeto | Sin URL de fuente en el CSV; la búsqueda del 2026-12-18 no encontró sitio oficial ni canal propio. |

## 7. Descartados

| Candidato | Motivo |
|---|---|
| Posada Villa Varan | Fuera del ámbito geográfico del directorio (Barquisimeto y Cabudare): Duaca. |
| Posada Alto Viento | Fuera del ámbito geográfico del directorio (Barquisimeto y Cabudare): Cubiro. |
| Encuentro Posada Spa | Fuera del ámbito geográfico del directorio (Barquisimeto y Cabudare): Duaca. |
| 11 anuncios de Airbnb | Excluidos por D-EF-19: plataforma de particulares, con nombres de anfitriones en algunos títulos. No se importan |

## 8. Homónimos detectados en la búsqueda (falsos positivos)

Estos dominios **no** pertenecen a los candidatos y no se usaron:

- `westplazahotel.com`: otra organización.
- `decotel.com`: proveedor hotelero del Reino Unido.
- `hotelsolaire.com`: hostal de Cáceres (España).

## 9. Cómo pasar un pendiente a publicado

1. Conseguir las fuentes que exige SPEC-EF-04 §6. Para Jirahara, Crepúsculo y las dos sedes Aeropuerto basta con la evidencia independiente de operación (criterio 5). Vale, por ejemplo, una nota de prensa reciente que se pueda leer, o el contacto directo con el establecimiento, registrado con su fecha como `CONTACTO_DIRECTO`.
2. Cambiar su fila en `accommodation-verification.csv` a `VERIFICADO`, con `url_operacion` y `fecha_operacion`.
3. Ejecutar `make directory-review APPLY=1` y después `make directory-promote APPLY=1`.
