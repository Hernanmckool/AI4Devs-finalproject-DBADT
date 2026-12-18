"use client";

import { useState } from "react";
import { usePathname } from "next/navigation";
import { useMotionValueEvent, useScroll } from "motion/react";
import styles from "./SiteHeader.module.css";

// En el home la cabecera flota transparente sobre el hero y se vuelve sólida al
// empezar a bajar. En el resto de páginas es sólida y fija arriba. Solo cambia un
// atributo cuando se cruza el umbral: no hay renders por cada píxel de scroll.
const THRESHOLD = 32;

export default function HeaderFrame({ children }: { children: React.ReactNode }) {
  const overlay = usePathname() === "/";
  const { scrollY } = useScroll();
  const [scrolled, setScrolled] = useState(false);
  useMotionValueEvent(scrollY, "change", (y) => {
    const next = y > THRESHOLD;
    if (next !== scrolled) setScrolled(next);
  });
  return (
    <header
      className={styles.header}
      data-overlay={overlay && !scrolled ? "true" : undefined}
      data-home={overlay ? "true" : undefined}
    >
      {children}
    </header>
  );
}
