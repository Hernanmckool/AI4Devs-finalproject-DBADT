# Fuentes del contenido de atractivos

> **Propósito:** cumplir D-EF-06 y D-EF-07 ([SPEC-EF-00](../specs/final-00-decisiones.md)). Todo atractivo del seed `database/seeds/002_attractions.sql` y toda fotografía de `frontend/public/images/attractions/` deben tener aquí su fuente. Ningún contenido se publica en el seed sin una fila **verificada**.
> **Estado (F1):** lista de **candidatos sin verificar**. La verificación, la redacción de las descripciones y la selección de fotos se hacen en F3, y el responsable las aprueba antes del commit.

## 1. Reglas

1. Solo lugares reales de Barquisimeto y sus alrededores (estado Lara).
2. Las descripciones son del proyecto (1–3 frases), factuales y contrastadas con al menos una fuente pública identificable (institución, enciclopedia o medio). No se copian textos.
3. No se publican coordenadas (`NULL`) mientras el mapa esté fuera del alcance.
4. Fotos: auténticas del lugar, con licencia CC0, CC BY o CC BY-SA (o propias del autor del proyecto). Se registran el autor, la licencia, la URL de origen y los cambios aplicados (recorte y redimensionado). Si no hay foto válida, el atractivo va sin foto.
5. Si un dato no puede verificarse, se elimina de la descripción. Si el lugar no puede verificarse, se retira del seed.

## 2. Candidatos (pendientes de verificación en F3)

| Candidato | Categorías propuestas | Descripción: fuente | Foto: archivo · autor · licencia · origen | Estado |
|---|---|---|---|---|
| Obelisco de Barquisimeto | Histórico, Cultural | Pendiente | Pendiente | Sin verificar |
| Catedral Metropolitana de Barquisimeto | Religioso, Cultural | Pendiente | Pendiente | Sin verificar |
| Basílica Santuario de Santa Rosa (Divina Pastora) | Religioso, Histórico | Pendiente | Pendiente | Sin verificar |
| Plaza Bolívar de Barquisimeto | Histórico | Pendiente | Pendiente | Sin verificar |
| Iglesia de la Inmaculada Concepción | Religioso, Histórico | Pendiente | Pendiente | Sin verificar |
| Museo de Barquisimeto | Cultural, Histórico | Pendiente | Pendiente | Sin verificar |
| Teatro Juares | Cultural, Entretenimiento | Pendiente | Pendiente | Sin verificar |
| Parque Zoológico y Botánico Bararida | Naturaleza, Entretenimiento | Pendiente | Pendiente | Sin verificar |
| Parque del Este de Barquisimeto | Naturaleza, Entretenimiento | Pendiente | Pendiente | Sin verificar |
| Monumento al Sol Naciente | Cultural | Pendiente | Pendiente | Sin verificar |
| Estadio Antonio Herrera Gutiérrez | Deportivo | Pendiente | Pendiente | Sin verificar |
| Parque Nacional Terepaima | Naturaleza | Pendiente | Pendiente | Sin verificar |

La categoría Gastronómico no tiene todavía un candidato verificable. Si no se encuentra uno en F3, la categoría existirá sin atractivos y el filtro mostrará el estado vacío (EF1-AC08), sin inventar contenido.

## 3. Registro de verificación

Se completará en F3: fecha, fuentes consultadas y aprobación del responsable.
