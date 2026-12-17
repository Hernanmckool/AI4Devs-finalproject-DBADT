import type { Attraction } from "@/types/api";
import AttractionTile, { type TileVariant } from "./AttractionTile";
import styles from "./AttractionGrid.module.css";

// Ritmo de la rejilla: el primero de la página destaca y el resto alterna
// ancho/estrecho en un ciclo de cuatro (SPEC-EF-01 §7).
function variantFor(index: number): TileVariant {
  if (index === 0) return "lead";
  return [0, 3].includes((index - 1) % 4) ? "wide" : "narrow";
}

type Props = { attractions: Attraction[]; firstNumber: number };

export default function AttractionGrid({ attractions, firstNumber }: Props) {
  return (
    <ul aria-label="Atractivos" className={styles.grid}>
      {attractions.map((a, i) => (
        <AttractionTile key={a.id} attraction={a} number={firstNumber + i} variant={variantFor(i)} order={i} />
      ))}
    </ul>
  );
}
