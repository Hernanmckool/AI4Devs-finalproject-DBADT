# Fuentes del contenido de atractivos

> **Propósito:** cumplir D-EF-06, D-EF-07 y D-EF-12 ([SPEC-EF-00](../specs/final-00-decisiones.md)). Todo atractivo del seed [`database/seeds/002_attractions.sql`](../../database/seeds/002_attractions.sql) y toda fotografía de `frontend/public/images/attractions/` tienen aquí su fuente.
> **Estado (F3):** 11 atractivos verificados contra las fuentes citadas (2026-12-14), revisados de nuevo en la revisión final (2026-12-17) y **aprobados por el responsable** para el commit de F3.

## 1. Reglas aplicadas

1. Solo lugares reales de Barquisimeto y sus alrededores (estado Lara).
2. Las descripciones son del proyecto (1–3 frases), factuales y contrastadas con la fuente citada. No se copian textos ni se añaden valoraciones que la fuente no respalde.
3. No se publican coordenadas (`NULL`) mientras el mapa esté fuera del alcance.
4. Fotos auténticas del lugar con licencia CC BY o CC BY-SA, comprobadas visualmente. Se registran el autor, la licencia, la página de origen y los cambios aplicados.
5. Si un dato no pudo verificarse, se eliminó. Si un lugar no tiene foto válida, se registra sin imagen.

## 2. Atractivos y fuentes de las descripciones

Fuente consultada el 2026-12-14. El enlace apunta a la revisión exacta del artículo que se usó, para que la verificación sea reproducible aunque el artículo cambie.

| Atractivo (seed) | Categorías | Fuente de la descripción |
|---|---|---|
| Obelisco de Barquisimeto | Histórico, Cultural | Wikipedia en español, «Obelisco de Barquisimeto», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=160011302) |
| Catedral Metropolitana de Barquisimeto | Religioso, Cultural | Wikipedia en español, «Catedral de Nuestra Señora del Carmen (Barquisimeto)», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=176619517) |
| Flor de Venezuela | Cultural | Wikipedia en español, «Flor de Venezuela», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=176391227) |
| Monumento al Sol Naciente | Cultural | Wikipedia en español, «Monumento al Sol Naciente», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=174029599) |
| Iglesia de Santa Rosa, santuario de la Divina Pastora | Religioso, Histórico | Wikipedia en español, «Basílica de Santa Rosa (Barquisimeto)», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=166938523) |
| Museo de Barquisimeto | Cultural, Histórico | Wikipedia en español, «Museo de Barquisimeto», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=157487815) |
| Teatro Juares | Cultural, Entretenimiento | Wikipedia en español, «Teatro Juares», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=173704477) |
| Parque Zoológico y Botánico Bararida | Naturaleza, Entretenimiento | Wikipedia en español, «Parque Zoológico y Botánico Bararida», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=174532472) |
| Estadio Antonio Herrera Gutiérrez | Deportivo | Wikipedia en español, «Estadio Antonio Herrera Gutiérrez», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=172424807) |
| Parque Nacional Terepaima | Naturaleza | Wikipedia en español, «Parque nacional Terepaima», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=176464365) |
| Plaza Bolívar de Barquisimeto | Histórico | Wikipedia en español, «Plaza Bolívar de Barquisimeto», [revisión consultada](https://es.wikipedia.org/w/index.php?oldid=157655236) |

## 3. Fotografías y condiciones de uso

Todas proceden de Wikimedia Commons. Autor, licencia y página de origen se tomaron de los metadatos de cada archivo (API de Commons) y se exponen en la API en `author`, `license` y `source_url` (D-EF-12).

| Archivo | Atractivo | Obra original en Commons | Autor | Licencia | Cambios aplicados |
|---|---|---|---|---|---|
| `obelisco-de-barquisimeto.webp` | Obelisco de Barquisimeto | [Obelisco de barquisimeto vista frontal.jpg](https://commons.wikimedia.org/wiki/File:Obelisco_de_barquisimeto_vista_frontal.jpg) (4608x3072 px) | Miguel Ahiezer Salcedo | [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `catedral-de-barquisimeto.webp` | Catedral Metropolitana de Barquisimeto | [Santa Iglesia Catedral Metropolitana, Catedral de Barquisimeto.jpg](https://commons.wikimedia.org/wiki/File:Santa_Iglesia_Catedral_Metropolitana,_Catedral_de_Barquisimeto.jpg) (2515x1690 px) | Rube96pinto | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `flor-de-venezuela.webp` | Flor de Venezuela | [Flor de Venezuela (Barquisimeto).jpg](https://commons.wikimedia.org/wiki/File:Flor_de_Venezuela_(Barquisimeto).jpg) (4608x3072 px) | Miguel Ahiezer Salcedo | [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `monumento-al-sol-naciente.webp` | Monumento al Sol Naciente | [Redoma del Sol.jpg](https://commons.wikimedia.org/wiki/File:Redoma_del_Sol.jpg) (3056x1531 px) | Jesús David Ríos | [CC BY-SA 2.0](https://creativecommons.org/licenses/by-sa/2.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `iglesia-de-santa-rosa.webp` | Iglesia de Santa Rosa, santuario de la Divina Pastora | [Iglesia del pueblo de Santa Rosa 1.jpg](https://commons.wikimedia.org/wiki/File:Iglesia_del_pueblo_de_Santa_Rosa_1.jpg) (4608x3072 px) | José Ocanto | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `museo-de-barquisimeto.webp` | Museo de Barquisimeto | [Museo de Barquisimeto fachada.jpg](https://commons.wikimedia.org/wiki/File:Museo_de_Barquisimeto_fachada.jpg) (2400x1600 px) | Rodolfo pimentel | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `teatro-juares.webp` | Teatro Juares | [Teatro Juares.jpg](https://commons.wikimedia.org/wiki/File:Teatro_Juares.jpg) (3827x2499 px) | Wilfredo Rodríguez (Wilfredor) | [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| — | Parque Zoológico y Botánico Bararida | Sin fotografía con licencia adecuada en Wikimedia Commons (búsqueda del 2026-12-14) | — | — | Se registra sin imagen (EF1-AC06) |
| `estadio-antonio-herrera-gutierrez.webp` | Estadio Antonio Herrera Gutiérrez | [Estadio Don Antonio Herrera Gutiérrez1.jpg](https://commons.wikimedia.org/wiki/File:Estadio_Don_Antonio_Herrera_Guti%C3%A9rrez1.jpg) (5314x1499 px) | Rodolfo pimentel | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `parque-nacional-terepaima.webp` | Parque Nacional Terepaima | [Parque Nacional Terepaima.jpg](https://commons.wikimedia.org/wiki/File:Parque_Nacional_Terepaima.jpg) (3264x2448 px) | Johnny Marchan A. | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |
| `plaza-bolivar-de-barquisimeto.webp` | Plaza Bolívar de Barquisimeto | [Plaza Bolívar de Barquisimeto.jpg](https://commons.wikimedia.org/wiki/File:Plaza_Bol%C3%ADvar_de_Barquisimeto.jpg) (3000x2000 px) | Gamaliel Cuicas | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0) | Redimensionada a 1600 px de ancho, convertida a WebP (calidad 72) y sin metadatos EXIF |

**Condiciones de uso:**

- **CC BY-SA 2.0, 3.0 y 4.0** exigen atribuir al autor, enlazar la licencia, indicar si hubo cambios y distribuir las obras derivadas con la **misma licencia**. Las versiones redimensionadas de `frontend/public/images/attractions/` se distribuyen bajo la licencia de su original.
- La API expone `author`, `license` y `source_url` (D-EF-12). No expone el enlace a la licencia: la interfaz (F4) lo obtiene a partir del nombre de la licencia con una tabla fija (`CC BY-SA 2.0/3.0/4.0` → `https://creativecommons.org/licenses/by-sa/X.0`).
- La interfaz muestra junto a cada foto el autor, la licencia enlazada, el enlace «Ver original» y la indicación «Adaptada» (EF1-AC12; componente `frontend/src/components/ui/Photo.tsx`, verificado por E2E-A01 y E2E-A07 en F4).
- [`frontend/public/images/attractions/CREDITOS.md`](../../frontend/public/images/attractions/CREDITOS.md) acompaña a los archivos con la licencia de cada copia modificada.
- Las fotos son **auténticas del lugar** y no se usan como ilustración de otros lugares.

## 4. Candidatos descartados y huecos

| Candidato | Motivo |
|---|---|
| Iglesia de la Inmaculada Concepción | Sin artículo propio verificable; solo se menciona como referencia de ubicación de la Plaza Bolívar |
| Parque del Este de Barquisimeto | No se pudo consultar su fuente en esta sesión (límite de peticiones de Wikipedia); queda para una revisión posterior |
| Categoría Gastronómico | No se encontró un lugar verificable. La categoría existe sin atractivos y el filtro muestra el estado vacío (EF1-AC08); no se inventó contenido |
| Foto `Sol naciente.JPG` (Commons) | Descartada en la revisión visual: muestra un árbol a contraluz, no el monumento |
| Fotos encontradas con "Terepaima" que eran de un jardín de Madrid | Descartadas: no corresponden al lugar |
| Foto `Vista de la Catedral de Barquisimeto y su campanario.jpg` | Sustituida por una vista diurna de la fachada con mejor calidad |

## 5. Registro de verificación

| Fecha | Acción | Responsable |
|---|---|---|
| 2026-12-14 | Búsqueda en Wikipedia y Wikimedia Commons, revisión visual de las fotos, redacción de descripciones y registro de licencias | Agente (Claude Code) |
| 2026-12-17 | Revisión final adversarial. Las 11 descripciones se contrastaron frase a frase con las revisiones citadas: sin correcciones necesarias. Para la Flor de Venezuela se leyó el artículo completo: lo de 2013 fue un cambio de gestión y una restauración, no afecta a lo publicado. Licencia, enlace de licencia y autor de las 10 fotos se volvieron a consultar en la API de Commons y coinciden. La foto de Flickr (Sol Naciente) tiene la licencia revisada por usuarios de confianza | Agente (Claude Code) |
| 2026-12-17 | Aprobación funcional del contenido y autorización del commit de F3 | Responsable del proyecto |

**Limitaciones:** todas las descripciones se apoyan en una sola fuente (Wikipedia en español). Para el Monumento al Sol Naciente, la foto muestra la estructura de forma parcial y en su contexto urbano; Commons la describe como "Redoma del Sol Naciente al inicio de la Avenida Libertador".
