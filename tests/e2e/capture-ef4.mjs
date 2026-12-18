// Capturas de evidencia de SPEC-EF-04 (no es una prueba). Uso:
//   WEB_URL=http://localhost:3005 node capture-ef4.mjs ../../docs/delivery/evidence/ef4
import { chromium } from "@playwright/test";

const base = process.env.WEB_URL ?? `http://localhost:${process.env.WEB_PORT}`;
const out = process.argv[2];
const browser = await chromium.launch();
const shots = [
  { name: "alojamientos-escritorio.png", path: "/alojamientos", viewport: { width: 1280, height: 900 } },
  { name: "alojamientos-movil.png", path: "/alojamientos", viewport: { width: 390, height: 844 } },
  { name: "alojamientos-filtro-posada.png", path: "/alojamientos?type=POSADA&locality=Barquisimeto", viewport: { width: 1280, height: 900 } },
];
for (const s of shots) {
  const page = await browser.newPage({ viewport: s.viewport, reducedMotion: "reduce" });
  await page.goto(base + s.path, { waitUntil: "networkidle" });
  await page.screenshot({ path: `${out}/${s.name}`, fullPage: true });
  await page.close();
}
await browser.close();
console.log("capturas en", out);
