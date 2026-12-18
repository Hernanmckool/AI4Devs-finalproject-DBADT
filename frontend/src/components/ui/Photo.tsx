import Image from "next/image";
import type { AttractionImage } from "@/types/api";
import { licenseUrl } from "@/lib/licenses";
import Parallax from "@/components/motion/Parallax";
import styles from "./Photo.module.css";

type Props = {
  image: AttractionImage;
  alt: string;
  sizes: string;
  /** Proporción del marco. Sin ella, la foto llena su contenedor (hero). */
  ratio?: string;
  preload?: boolean;
  /** Profundidad al hacer scroll (Parallax), en % de margen de la imagen. */
  parallax?: number;
  parallaxMode?: "hero" | "section";
  /** Crédito claro, para fondos oscuros. */
  onDark?: boolean;
  className?: string;
};

// Foto auténtica con crédito visible (D-EF-07, D-EF-12, EF1-AC12). Las rutas locales
// son copias adaptadas por el proyecto (docs/data/attractions-sources.md §3).
export default function Photo({ image, alt, sizes, ratio, preload = false, parallax, parallaxMode, onDark, className }: Props) {
  const local = image.image_url.startsWith("/");
  const img = (
    <Image
      src={image.image_url}
      alt={alt}
      fill
      sizes={sizes}
      preload={preload}
      unoptimized={!local}
      className={styles.image}
    />
  );
  const classes = [styles.figure, ratio ? "" : styles.cover, onDark ? styles.onDark : "", className ?? ""]
    .filter(Boolean)
    .join(" ");
  return (
    <figure className={classes}>
      <div className={styles.frame} style={ratio ? { aspectRatio: ratio } : undefined}>
        {parallax ? (
          <Parallax amount={parallax} mode={parallaxMode}>
            {img}
          </Parallax>
        ) : (
          img
        )}
      </div>
      <PhotoCredit image={image} subject={alt} adapted={local} />
    </figure>
  );
}

function PhotoCredit({ image, subject, adapted }: { image: AttractionImage; subject: string; adapted: boolean }) {
  const href = licenseUrl(image.license);
  const parts: React.ReactNode[] = [];
  parts.push(
    <span key="author">
      Foto: {image.author ?? "autor no indicado"}
    </span>,
  );
  if (image.license) {
    parts.push(
      href ? (
        <a key="license" href={href} rel="license">
          {image.license}
        </a>
      ) : (
        <span key="license">{image.license}</span>
      ),
    );
  }
  if (image.source_url) {
    parts.push(
      <a key="source" href={image.source_url}>
        Ver original<span className="sr-only"> de la fotografía de {subject}</span>
      </a>,
    );
  }
  if (adapted) {
    parts.push(
      <span key="adapted">
        Adaptada<span className="sr-only">: redimensionada y convertida a WebP</span>
      </span>,
    );
  }
  return (
    <figcaption className={styles.credit}>
      {parts.map((p, i) => (
        <span key={i} className={styles.part}>
          {p}
        </span>
      ))}
    </figcaption>
  );
}
