import Link from "next/link";
import SearchBar from "@/components/attractions/SearchBar";
import AttractionGrid from "@/components/attractions/AttractionGrid";
import ButtonLink from "@/components/ui/ButtonLink";
import Photo from "@/components/ui/Photo";
import { listAttractions, listCategories } from "@/services/api";
import type { Attraction, Category } from "@/types/api";
import styles from "./home.module.css";

export const dynamic = "force-dynamic";

// Foto del hero: la de un atractivo real del catálogo, con el crédito que guarda la
// API (D-EF-07, D-EF-12). Si la API falla, el hero queda tipográfico.
const HERO_NAME = "Catedral Metropolitana";

async function loadHome(): Promise<{ attractions: Attraction[]; categories: Category[] } | null> {
  try {
    const [list, categories] = await Promise.all([listAttractions({ limit: "100" }), listCategories()]);
    return list.ok ? { attractions: list.data.data, categories } : null;
  } catch {
    return null;
  }
}

export default async function HomePage() {
  const data = await loadHome();
  const withPhoto = data?.attractions.filter((a) => a.images.length > 0) ?? [];
  const hero = withPhoto.find((a) => a.name.includes(HERO_NAME)) ?? withPhoto[0];
  const featured = withPhoto.filter((a) => a.id !== hero?.id).slice(0, 4);

  return (
    <div className={styles.page}>
      <section className={styles.hero} aria-labelledby="hero-title">
        <div className={styles.heroText}>
          <p className={styles.eyebrow}>Barquisimeto · Estado Lara · Venezuela</p>
          <h1 id="hero-title" className={styles.title}>
            La Ciudad de los <span>Crepúsculos</span>
          </h1>
          <p className={styles.lead}>
            Templos, monumentos, museos y montaña a pocos minutos del centro. Explora los atractivos con fotografías
            auténticas y solicita tu alojamiento sin crear una cuenta.
          </p>
          <div className={styles.search}>
            <SearchBar q="" category="" limit="" />
          </div>
          <p className={styles.secondary}>
            <Link href="/alojamientos">Ver alojamientos disponibles →</Link>
          </p>
        </div>
        {hero && (
          <div className={styles.heroMedia}>
            <Photo image={hero.images[0]} alt={hero.name} ratio="4 / 3" sizes="(min-width: 960px) 55vw, 100vw" preload />
            <p className={styles.heroCaption}>{hero.name}</p>
          </div>
        )}
      </section>

      {data && data.categories.length > 0 && (
        <section className={styles.themes} aria-labelledby="themes-title">
          <h2 id="themes-title" className={styles.sectionTitle}>
            Explora por tema
          </h2>
          <ul className={styles.themeList}>
            {data.categories.map((c) => (
              <li key={c.slug}>
                <Link href={`/atractivos?category=${encodeURIComponent(c.slug)}`} className={styles.theme}>
                  {c.name}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      {featured.length > 0 ? (
        <section className={styles.featured} aria-labelledby="featured-title">
          <div className={styles.sectionHead}>
            <h2 id="featured-title" className={styles.sectionTitle}>
              Para empezar
            </h2>
            <Link href="/atractivos" className={styles.more}>
              Ver los {data?.attractions.length ?? ""} atractivos →
            </Link>
          </div>
          <AttractionGrid attractions={featured} firstNumber={1} withoutLead label="Atractivos destacados" />
        </section>
      ) : (
        !data && (
          <p className={styles.unavailable} role="status">
            Ahora no podemos mostrar los atractivos destacados. <Link href="/atractivos">Ir al catálogo</Link>
          </p>
        )
      )}

      <section className={styles.band} aria-labelledby="band-title">
        <div className={styles.bandInner}>
          <div>
            <p className={styles.bandEyebrow}>Alojamiento</p>
            <h2 id="band-title" className={styles.bandTitle}>
              ¿Vienes a quedarte unos días?
            </h2>
            <p className={styles.bandText}>
              Elige un alojamiento y envía tu solicitud con tus fechas. Sin registro: la agencia la revisa y te escribe
              para confirmarla.
            </p>
          </div>
          <ButtonLink href="/alojamientos">Ver alojamientos</ButtonLink>
        </div>
      </section>
    </div>
  );
}
