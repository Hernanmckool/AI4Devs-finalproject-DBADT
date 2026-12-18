import type { Attraction } from "@/types/api";
import Photo from "@/components/ui/Photo";
import PhotoPlaceholder from "@/components/ui/PhotoPlaceholder";
import Reveal from "@/components/motion/Reveal";
import styles from "./AttractionGrid.module.css";

export type TileVariant = "lead" | "wide" | "narrow";

// Proporción y tamaños de imagen de cada variante de la rejilla editorial.
const layout: Record<TileVariant, { ratio: string; sizes: string }> = {
  lead: { ratio: "3 / 2", sizes: "(min-width: 960px) 66vw, 100vw" },
  wide: { ratio: "3 / 2", sizes: "(min-width: 960px) 58vw, (min-width: 640px) 50vw, 100vw" },
  narrow: { ratio: "4 / 5", sizes: "(min-width: 960px) 34vw, (min-width: 640px) 50vw, 100vw" },
};

type Props = {
  attraction: Attraction;
  number: number;
  variant: TileVariant;
  order: number;
};

export default function AttractionTile({ attraction: a, number, variant, order }: Props) {
  const photo = a.images[0];
  const { ratio, sizes } = layout[variant];
  return (
    <li className={`${styles.tile} ${styles[variant]}`} style={{ "--order": order } as React.CSSProperties}>
      <div className={styles.media}>
        <Reveal effect="photo">
          {photo ? (
            <Photo image={photo} alt={a.name} sizes={sizes} ratio={ratio} preload={variant === "lead"} />
          ) : (
            <PhotoPlaceholder name={a.name} ratio={ratio} />
          )}
        </Reveal>
      </div>
      <Reveal className={styles.text} delay={0.12}>
        <p className={styles.meta}>
          <span className={styles.number} aria-hidden="true">
            {String(number).padStart(2, "0")}
          </span>
          {a.categories.length > 0 && (
            <span className={styles.categories}>
              <span className="sr-only">Categorías: </span>
              {a.categories.map((c) => c.name).join(" · ")}
            </span>
          )}
        </p>
        <h2 className={styles.name}>{a.name}</h2>
        <p className={styles.location}>{a.location}</p>
        <p className={styles.description}>{a.description}</p>
      </Reveal>
    </li>
  );
}
