"use client";

import { useEffect, useRef } from "react";
import { useMotionValueEvent, useReducedMotion, useScroll } from "motion/react";

type Props = { children: React.ReactNode; className?: string; labelledBy?: string };

// Transición entre una sección clara y una oscura: la oscura entra recortada, con
// esquinas redondeadas, y se abre a todo el ancho mientras sube. Va ligada al
// scroll (sin secuestrarlo): si el usuario se detiene, la transición también.
// El HTML del servidor llega sin recortar; el recorte solo lo escribe el cliente
// al hacer scroll, y nunca con movimiento reducido.
export default function Unfold({ children, className, labelledBy }: Props) {
  const ref = useRef<HTMLElement>(null);
  const reduce = useReducedMotion();
  const { scrollYProgress } = useScroll({ target: ref, offset: ["start end", "start 0.25"] });
  const write = (p: number) => {
    const el = ref.current;
    if (!el || reduce) return;
    const side = (1 - p) * 4;
    const radius = (1 - p) * 40;
    el.style.clipPath = p >= 1 ? "" : `inset(0% ${side.toFixed(2)}% 0% ${side.toFixed(2)}% round ${radius.toFixed(1)}px)`;
  };
  useMotionValueEvent(scrollYProgress, "change", write);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => write(scrollYProgress.get()), [reduce]);
  return (
    <section ref={ref} className={className} aria-labelledby={labelledBy}>
      {children}
    </section>
  );
}
