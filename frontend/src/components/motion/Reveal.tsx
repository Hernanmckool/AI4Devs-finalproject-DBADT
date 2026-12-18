"use client";

import { useEffect, useRef } from "react";
import { useReducedMotion } from "motion/react";
// animate mínimo de Motion: solo Web Animations API (opacidad, transform, clip-path).
import { animate } from "motion/mini";
import { DURATION, EASE_IN_OUT, EASE_OUT, REVEAL_DISTANCE } from "@/lib/motion";

type Props = {
  children: React.ReactNode;
  className?: string;
  /** "rise": sube y aparece. "photo": telón de abajo arriba con zoom de la imagen. */
  effect?: "rise" | "photo";
  delay?: number;
};

const HIDDEN_CLIP = "inset(100% 0% 0% 0%)";
const SHOWN_CLIP = "inset(0% 0% 0% 0%)";

// Revelado al entrar en pantalla, sin ocultar nunca contenido que ya se ve:
// - El HTML del servidor llega visible: sin JavaScript no se oculta nada.
// - Al hidratar, solo se oculta lo que está por DEBAJO de la pantalla. Lo visible o
//   lo que ya quedó arriba (scroll rápido antes de hidratar) no se toca.
// - Se revela cuando asoma un 10 % de la pantalla; si se salta (scroll muy rápido o
//   un ancla), se revela igualmente en cuanto queda por encima.
// - Al terminar se borran los estilos en línea: el CSS (p. ej. el zoom de hover) manda.
// - Con prefers-reduced-motion no hace nada.
export default function Reveal({ children, className, effect = "rise", delay = 0 }: Props) {
  const ref = useRef<HTMLDivElement>(null);
  const reduce = useReducedMotion();

  useEffect(() => {
    const el = ref.current;
    if (reduce || !el || typeof IntersectionObserver === "undefined") return;
    if (el.getBoundingClientRect().top < window.innerHeight) return;

    const img = effect === "photo" ? el.querySelector("img") : null;
    if (effect === "photo") {
      el.style.clipPath = HIDDEN_CLIP;
      if (img) img.style.transform = "scale(1.18)";
    } else {
      el.style.opacity = "0";
      el.style.transform = `translateY(${REVEAL_DISTANCE}px)`;
    }

    const clear = () => {
      el.style.removeProperty("clip-path");
      el.style.removeProperty("opacity");
      el.style.removeProperty("transform");
      img?.style.removeProperty("transform");
    };

    let played = false;
    const play = () => {
      if (played) return;
      played = true;
      io.disconnect();
      window.removeEventListener("scroll", onScroll);
      if (effect === "photo") {
        const curtain = animate(el, { clipPath: [HIDDEN_CLIP, SHOWN_CLIP] }, { duration: DURATION.photo, ease: EASE_IN_OUT, delay });
        const zoom = img
          ? animate(img, { transform: ["scale(1.18)", "scale(1)"] }, { duration: DURATION.photo * 1.3, ease: EASE_OUT, delay })
          : null;
        Promise.all([curtain.finished, zoom?.finished]).then(clear, clear);
      } else {
        animate(
          el,
          { opacity: [0, 1], transform: [`translateY(${REVEAL_DISTANCE}px)`, "translateY(0px)"] },
          { duration: DURATION.reveal, ease: EASE_OUT, delay },
        ).finished.then(clear, clear);
      }
    };

    const io = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting || entry.boundingClientRect.top < 0) play();
      },
      { rootMargin: "0px 0px -10% 0px" },
    );
    io.observe(el);
    // Un salto de abajo a arriba sin pasar por la pantalla no dispara el observador.
    const onScroll = () => {
      if (el.getBoundingClientRect().bottom < 0) play();
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => {
      io.disconnect();
      window.removeEventListener("scroll", onScroll);
      clear();
    };
  }, [reduce, effect, delay]);

  return (
    <div ref={ref} className={className}>
      {children}
    </div>
  );
}
