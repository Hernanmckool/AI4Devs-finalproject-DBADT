import Link from "next/link";
import SearchBar from "@/components/attractions/SearchBar";
import AttractionGrid from "@/components/attractions/AttractionGrid";
import Reveal from "@/components/motion/Reveal";
import SplitWords from "@/components/motion/SplitWords";
import Unfold from "@/components/motion/Unfold";
import ButtonLink from "@/components/ui/ButtonLink";
import Photo from "@/components/ui/Photo";
import { listAttractions, listCategories } from "@/services/api";
import type { Attraction, Category } from "@/types/api";
import styles from "./home.module.css";

export const dynamic = "force-dynamic";

// Foto del hero: la de un atractivo real del catálogo, con el crédito que guarda la
// API (D-EF-07, D-EF-12). Si la API falla, el hero queda tipográfico sobre el verde noche.
const HERO_NAME = "Catedral Metropolitana";

// Narrativa: tres atractivos reales del catálogo. El título de cada capítulo es
// editorial; el nombre, la foto, el crédito y el texto vienen de la API (fuentes
// verificadas en docs/data/attractions-sources.md), sin datos inventados.
const CHAPTERS = [
  { match: "Santa Rosa", title: "Fe", q: "Santa Rosa" },
  { match: "Obelisco", title: "Memoria", q: "Obelisco" },
  { match: "Terepaima", title: "Montaña", q: "Terepaima" },
];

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
  const chapters = CHAPTERS.flatMap((c) => {
    const a = withPhoto.find((x) => x.name.includes(c.match) && x.id !== hero?.id);
    return a ? [{ ...c, attraction: a }] : [];
  });
  const used = new Set([hero?.id, ...chapters.map((c) => c.attraction.id)]);
  const featured = withPhoto.filter((a) => !used.has(a.id)).slice(0, 4);

  return (
    <div className={styles.page}>
      <section className={styles.hero} aria-labelledby="hero-title">
        {hero && (
          <Photo
            image={hero.images[0]}
            alt={hero.name}
            sizes="100vw"
            preload
            parallax={14}
            parallaxMode="hero"
            onDark
            className={styles.heroPhoto}
          />
        )}
        <div className={styles.scrim} aria-hidden="true" />
        <div className={styles.heroInner}>
          <p className={styles.eyebrow}>Barquisimeto · Estado Lara · Venezuela</p>
          <h1 id="hero-title" className={styles.title}>
            <SplitWords text="La Ciudad de los Crepúsculos" accent={[4]} accentClassName={styles.accent} delay={120} />
          </h1>
          <div className={styles.heroBody}>
            <p className={styles.lead}>
              Templos, monumentos, museos y montaña a pocos minutos del centro. Explora los atractivos con fotografías
              auténticas y solicita tu alojamiento sin crear una cuenta.
            </p>
            <div className={styles.search}>
              <SearchBar q="" category="" limit="" />
            </div>
            <p className={styles.secondary}>
              <Link href="/alojamientos">
                Ver alojamientos disponibles <span aria-hidden="true">→</span>
              </Link>
            </p>
          </div>
          {hero && <p className={styles.heroCaption}>En la imagen: {hero.name}</p>}
        </div>
      </section>

      {data && (
        <section className={styles.figures} aria-label="El catálogo en cifras">
          <dl className={styles.figureList}>
            <Reveal className={styles.figureItem}>
              <dt>atractivos en el catálogo</dt>
              <dd>{data.attractions.length}</dd>
            </Reveal>
            <Reveal className={styles.figureItem} delay={0.07}>
              <dt>temas para explorar</dt>
              <dd>{data.categories.length}</dd>
            </Reveal>
            <Reveal className={styles.figureItem} delay={0.14}>
              <dt>fotografías auténticas, con su crédito</dt>
              <dd>{withPhoto.length}</dd>
            </Reveal>
          </dl>
        </section>
      )}

      {data && data.categories.length > 0 && (
        <section className={styles.themes} aria-labelledby="themes-title">
          <Reveal>
            <h2 id="themes-title" className={styles.sectionTitle}>
              Explora por tema
            </h2>
          </Reveal>
          <Reveal>
            <ul className={styles.themeList}>
              {data.categories.map((c) => (
                <li key={c.slug}>
                  <Link href={`/atractivos?category=${encodeURIComponent(c.slug)}`} className={styles.theme}>
                    {c.name}
                  </Link>
                </li>
              ))}
            </ul>
          </Reveal>
        </section>
      )}

      {chapters.length > 0 && (
        <Unfold className={styles.story} labelledBy="story-title">
          <div className={styles.storyInner}>
            <Reveal className={styles.storyHead}>
              <p className={styles.storyEyebrow}>Narrativa</p>
              <h2 id="story-title" className={styles.storyTitle}>
                Barquisimeto en {chapters.length === 3 ? "tres" : chapters.length} tiempos
              </h2>
            </Reveal>
            <ol className={styles.chapters}>
              {chapters.map((c, i) => (
                <li key={c.attraction.id} className={styles.chapter}>
                  <Reveal effect="photo" className={styles.chapterMedia}>
                    <Photo
                      image={c.attraction.images[0]}
                      alt={c.attraction.name}
                      ratio={i === 1 ? "4 / 5" : "3 / 2"}
                      sizes="(min-width: 960px) 55vw, 100vw"
                      parallax={8}
                      onDark
                    />
                  </Reveal>
                  <Reveal className={styles.chapterText} delay={0.1}>
                    <p className={styles.chapterNumber} aria-hidden="true">
                      {String(i + 1).padStart(2, "0")}
                    </p>
                    <p className={styles.chapterTitle}>{c.title}</p>
                    <h3 className={styles.chapterName}>{c.attraction.name}</h3>
                    <p className={styles.chapterBody}>{c.attraction.description}</p>
                    <Link href={`/atractivos?q=${encodeURIComponent(c.q)}`} className={styles.chapterLink}>
                      Ver en el catálogo<span className="sr-only">: {c.attraction.name}</span>{" "}
                      <span aria-hidden="true">→</span>
                    </Link>
                  </Reveal>
                </li>
              ))}
            </ol>
          </div>
        </Unfold>
      )}

      {featured.length > 0 ? (
        <section className={styles.featured} aria-labelledby="featured-title">
          <Reveal className={styles.sectionHead}>
            <h2 id="featured-title" className={styles.sectionTitle}>
              Para empezar
            </h2>
            <Link href="/atractivos" className={styles.more}>
              Ver los {data?.attractions.length ?? ""} atractivos <span aria-hidden="true">→</span>
            </Link>
          </Reveal>
          <AttractionGrid attractions={featured} firstNumber={1} withoutLead label="Atractivos destacados" />
        </section>
      ) : (
        !data && (
          <div className={styles.featured}>
            <p className={styles.unavailable} role="status">
              Ahora no podemos mostrar los atractivos destacados. <Link href="/atractivos">Ir al catálogo</Link>
            </p>
          </div>
        )
      )}

      <section className={styles.band} aria-labelledby="band-title">
        <Reveal className={styles.bandInner}>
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
          <ButtonLink href="/alojamientos" variant="light" arrow>
            Ver alojamientos
          </ButtonLink>
        </Reveal>
      </section>
    </div>
  );
}
