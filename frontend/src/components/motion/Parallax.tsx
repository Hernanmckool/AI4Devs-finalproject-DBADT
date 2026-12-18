"use client";

import { useEffect, useRef } from "react";
import { useMotionValueEvent, useReducedMotion, useScroll, useTransform } from "motion/react";
import styles from "./Parallax.module.css";

type Props = {
  children: React.ReactNode;
  /** Margen extra de la imagen, en % de su marco, por arriba y por abajo. */
  amount?: number;
  /** "hero": la imagen empieza en su sitio y se queda atrás al bajar. */
  mode?: "hero" | "section";
};

// Profundidad sutil: la imagen se desplaza más despacio que la página. Motion mide
// el progreso del scroll y lo interpola; aquí solo se escribe un transform (el
// navegador lo compone sin repintar). Sin efecto con movimiento reducido.
export default function Parallax({ children, amount = 10, mode = "section" }: Props) {
  const frame = useRef<HTMLDivElement>(null);
  const layer = useRef<HTMLDivElement>(null);
  const reduce = useReducedMotion();
  const { scrollYProgress } = useScroll({
    target: frame,
    offset: mode === "hero" ? ["start start", "end start"] : ["start end", "end start"],
  });
  // La capa mide (100 + 2·amount) % del marco: el recorrido máximo sin dejar huecos
  // es amount / (100 + 2·amount) de su propia altura.
  const travel = (amount / (100 + 2 * amount)) * 100;
  const from = mode === "hero" ? 0 : -travel;
  const y = useTransform(scrollYProgress, [0, 1], [from, travel]);
  const write = (v: number) => {
    if (!reduce && layer.current) layer.current.style.transform = `translate3d(0, ${v.toFixed(2)}%, 0)`;
  };
  useMotionValueEvent(y, "change", write);
  // Posición inicial al hidratar, sin esperar al primer scroll.
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => write(y.get()), [reduce]);

  return (
    <div ref={frame} className={styles.frame}>
      <div ref={layer} className={styles.layer} style={{ top: `-${amount}%`, bottom: `-${amount}%` }}>
        {children}
      </div>
    </div>
  );
}
