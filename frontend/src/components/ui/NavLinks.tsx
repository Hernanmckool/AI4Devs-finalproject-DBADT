"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import styles from "./SiteHeader.module.css";

// Navegación mínima (SPEC-EF-03 §3). Hasta F2 los alojamientos viven en "/".
const links = [
  { href: "/atractivos", label: "Atractivos", active: (p: string) => p.startsWith("/atractivos") },
  { href: "/", label: "Alojamientos", active: (p: string) => p === "/" || p.startsWith("/alojamientos") },
];

export default function NavLinks() {
  const pathname = usePathname() ?? "";
  return (
    <nav aria-label="Principal">
      <ul className={styles.nav}>
        {links.map((l) => (
          <li key={l.href}>
            <Link href={l.href} className={styles.link} aria-current={l.active(pathname) ? "page" : undefined}>
              {l.label}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
