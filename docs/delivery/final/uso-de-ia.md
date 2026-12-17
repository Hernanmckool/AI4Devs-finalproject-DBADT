# Resumen del uso de IA

El registro completo de prompts está en [`prompts.md`](../../../prompts.md) (§1–§9 para las Entregas 1 y 2 y §10 para la Entrega Final). La trazabilidad documental está en [`docs/ai/traceability.md`](../../ai/traceability.md).

## Herramienta y modo de trabajo

- **Herramienta:** Claude Code (CLI), modelo Claude Opus 5.5, en modo agente sobre el repositorio local (macOS 15).
- **Método:** desarrollo guiado por especificaciones (SDD).
  1. Se escribió una spec por fase (SPEC-EF-00 a SPEC-EF-03), con decisiones D-EF-01 a D-EF-16 aprobadas por el responsable.
  2. Implementación por capas: migración → modelo → repositorio → servicio → controlador → frontend.
  3. Pruebas de cada criterio de aceptación.
  4. Evidencias.
  5. Commit local por fase.
- **Autonomía:** el responsable aprobó F0–F3 por fases. Después autorizó por escrito completar F4 → F5 → F6 → F7 → F2 → F8 sin aprobaciones intermedias, con restricciones explícitas:
  - sin `push` ni Pull Request;
  - sin tocar `main`, `feature/entrega-2-hppy` ni otros proyectos de la máquina;
  - sin secretos en Git;
  - sin inventar resultados;
  - sin ampliar el alcance.

## Qué hizo la IA

- Redactó specs, tickets y la documentación de cada fase.
- Escribió el código de backend, frontend, migraciones, seeds y pruebas.
- Investigó y documentó las fotografías auténticas de los atractivos con su licencia y autoría ([`attractions-sources.md`](../../data/attractions-sources.md)).
- Ejecutó las pruebas y guardó sus salidas reales en [`resultados/`](resultados/).

## Qué decidió o verificó una persona

- **Alcance y prioridades.** El orden de fases y el corte del MVP: sin mapa, pagos, cuentas de turista ni 3D.
- **Autenticación.** Las decisiones de seguridad: JWT en cookie `HttpOnly`, comprobación del rol en base de datos y cuenta creada por comando.
- **Diseño.** La dirección visual.
- **Revisión de cada fase.** F3 y F4 se revisaron antes de su commit. Las fases autónomas quedan pendientes de su revisión antes de publicar.

## Errores de la IA detectados por las propias verificaciones

Las pruebas y las capturas encontraron fallos que se corrigieron en el código, sin cambiar las aserciones:

- La banda decorativa del hero provocaba scroll horizontal en móvil.
- La rejilla de destacados se descuadraba sin la pieza principal.
- Unas capturas mostraban el esqueleto de carga en lugar del contenido.
- La toolchain local de Go tenía 16 vulnerabilidades conocidas de la biblioteca estándar.

Una prueba de mutación confirmó que las pruebas de concurrencia detectan la condición de carrera si se elimina la cláusula `status = 'PENDING'`.

## Límites de este registro

- Los prompts de la Entrega Final se reproducen resumidos.
- No hubo un ciclo RED → GREEN estricto prueba a prueba: código y pruebas se escribieron juntos y luego se verificaron.
- No hay vídeo grabado.
