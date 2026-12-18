// Guía de movimiento (docs/design/motion.md). Los mismos valores existen como
// variables CSS en globals.css para las animaciones que no necesitan JavaScript.

/** Salida rápida y aterrizaje suave: revelados y entradas. */
export const EASE_OUT: [number, number, number, number] = [0.16, 1, 0.3, 1];
/** Simétrica: telones de fotografía y recortes. */
export const EASE_IN_OUT: [number, number, number, number] = [0.65, 0, 0.35, 1];

export const DURATION = {
  /** Hover, foco, cambios de color. */
  micro: 0.15,
  /** Controles y estados de interfaz. */
  ui: 0.25,
  /** Texto y bloques que entran al hacer scroll. */
  reveal: 0.7,
  /** Telón y zoom de fotografías. */
  photo: 1.1,
} as const;

/** Desplazamiento vertical de entrada (px). */
export const REVEAL_DISTANCE = 24;
/** Retraso entre elementos hermanos, con un máximo de 6 escalones. */
export const STAGGER = 0.07;
export const MAX_STAGGER_STEPS = 6;

export const staggerDelay = (index: number) => Math.min(index, MAX_STAGGER_STEPS) * STAGGER;
