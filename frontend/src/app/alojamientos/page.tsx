import type { Metadata } from "next";
import Link from "next/link";
import Reveal from "@/components/motion/Reveal";
import EmptyState from "@/components/ui/EmptyState";
import Notice from "@/components/ui/Notice";
import { filterOptions, formatVerifiedDate, readFilters, typeLabel } from "@/lib/accommodations";
import { staggerDelay } from "@/lib/motion";
import { listAccommodations } from "@/services/api";
import type { Accommodation } from "@/types/api";
import buttons from "@/components/ui/Button.module.css";
import styles from "./alojamientos.module.css";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Alojamientos · Descubre Barquisimeto",
  description:
    "Solicita alojamiento sin registrarte o consulta el directorio de alojamientos reales de Barquisimeto y Cabudare, verificados en su sitio oficial y en fuentes independientes.",
};

type PageProps = { searchParams: Promise<Record<string, string | string[] | undefined>> };

// SPEC-EF-04 §4.3: dos secciones (solicitud habilitada y directorio verificado) y
// filtros GET que funcionan sin JavaScript. Sin fotos, precios ni disponibilidad:
// el contrato no los incluye (D-EF-24).
export default async function AccommodationsPage({ searchParams }: PageProps) {
  const params = await searchParams;
  let all: Accommodation[] | null = null;
  let shown: Accommodation[] = [];
  let filters = { type: "", locality: "" };
  try {
    all = await listAccommodations();
    filters = readFilters(params, all);
    const active = filters.type || filters.locality;
    shown = active ? await listAccommodations({ type: filters.type, locality: filters.locality }) : all;
  } catch {
    all = null;
  }

  const bookable = shown.filter((a) => a.listing_mode === "SOLICITUD_HABILITADA");
  const directory = shown.filter((a) => a.listing_mode === "DIRECTORIO");
  const filtered = Boolean(filters.type || filters.locality);

  return (
    <div className={styles.page}>
      <header className={styles.intro}>
        <p className={styles.eyebrow}>Dónde quedarse</p>
        <h1 className={styles.title}>Alojamientos</h1>
        <p className={styles.lead}>
          Envía una solicitud de reserva a los alojamientos habilitados o consulta el directorio de alojamientos reales
          de Barquisimeto y Cabudare, verificados en su sitio oficial y en fuentes independientes.
        </p>
      </header>

      {all === null ? (
        <Notice tone="error" title="No pudimos cargar los alojamientos en este momento.">
          Inténtalo de nuevo más tarde.
        </Notice>
      ) : all.length === 0 ? (
        <EmptyState title="Por ahora no hay alojamientos disponibles para solicitar." />
      ) : (
        <>
          <Filters all={all} type={filters.type} locality={filters.locality} />
          <p className={styles.resultCount} role="status">
            {filtered
              ? `${shown.length} ${shown.length === 1 ? "alojamiento coincide" : "alojamientos coinciden"} con los filtros.`
              : `${all.length} alojamientos: ${bookable.length} con solicitud habilitada y ${directory.length} en el directorio.`}
          </p>

          <section className={styles.section} aria-labelledby="solicita">
            <div className={styles.sectionHead}>
              <h2 id="solicita" className={styles.sectionTitle}>
                Solicita tu reserva
              </h2>
              <p className={styles.sectionLead}>
                Envíanos tu solicitud sin registrarte: la agencia revisa cada una y te escribe para confirmarla.
              </p>
            </div>
            {bookable.length === 0 ? (
              <p className={styles.none}>Ningún alojamiento con solicitud habilitada coincide con los filtros.</p>
            ) : (
              <ul className={styles.list} aria-label="Alojamientos disponibles">
                {bookable.map((a, i) => (
                  <li key={a.id} className={styles.row} style={{ "--order": i } as React.CSSProperties}>
                    <p className={styles.index} aria-hidden="true">
                      {String(i + 1).padStart(2, "0")}
                    </p>
                    <div className={styles.body}>
                      <p className={styles.type}>
                        {typeLabel(a.accommodation_type)}
                        {a.is_demo && <span className={styles.demoBadge}>Demostración</span>}
                      </p>
                      <h3 className={styles.name}>{a.name}</h3>
                      {a.address && <p className={styles.address}>{a.address}</p>}
                      {a.description && <p className={styles.description}>{a.description}</p>}
                    </div>
                    <div className={styles.cta}>
                      <Link className={`${buttons.button} ${buttons.primary}`} href={`/alojamientos/${a.id}/solicitar`}>
                        Solicitar reserva <span className="sr-only">en {a.name}</span>
                      </Link>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className={styles.section} aria-labelledby="directorio">
            <Reveal className={styles.sectionHead}>
              <h2 id="directorio" className={styles.sectionTitle}>
                Directorio verificado
              </h2>
              <p className={styles.sectionLead}>
                Establecimientos reales con un canal oficial vigente, comprobado en su propio sitio web y en una
                publicación independiente reciente. La reserva se gestiona directamente con cada establecimiento: aquí no
                publicamos precios ni disponibilidad.
              </p>
            </Reveal>
            {directory.length === 0 ? (
              <p className={styles.none}>
                {filtered
                  ? "Ningún establecimiento del directorio coincide con los filtros."
                  : "Todavía no hay establecimientos verificados en el directorio."}
              </p>
            ) : (
              <ul className={styles.directory} aria-label="Directorio de alojamientos verificados">
                {directory.map((a, i) => (
                  <li key={a.id} className={styles.entry}>
                    {/* Revelado al hacer scroll, como en Atractivos (docs/design/motion.md). */}
                    <Reveal className={styles.entryBody} delay={staggerDelay(i)}>
                      <p className={styles.type}>
                        {typeLabel(a.accommodation_type)}
                        {a.locality && <span className={styles.meta}> · {a.locality}</span>}
                      </p>
                      <h3 className={styles.entryName}>{a.name}</h3>
                      {a.zone && <p className={styles.zone}>{a.zone}</p>}
                      {a.verified_at && (
                        <p className={styles.verified}>
                          <span className={styles.verifiedMark} aria-hidden="true" />
                          Verificado el {formatVerifiedDate(a.verified_at)}{" "}
                          {a.verification_method === "CONTACTO_DIRECTO" ? "con el establecimiento" : "en su sitio oficial"}
                        </p>
                      )}
                      {a.official_url && (
                        <a
                          className={styles.official}
                          href={a.official_url}
                          target="_blank"
                          rel="noopener noreferrer nofollow"
                        >
                          Sitio oficial
                          <span className="sr-only"> de {a.name} (se abre en una pestaña nueva)</span>
                          <span aria-hidden="true"> ↗</span>
                        </a>
                      )}
                    </Reveal>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}

      <p className={styles.disclaimer}>
        Los alojamientos con la etiqueta «Demostración» son datos ficticios del proyecto: enviar una solicitud no
        confirma disponibilidad ni genera pagos. Las fichas del directorio solo indican el canal oficial de cada
        establecimiento; la verificación es documental y no garantiza disponibilidad.
      </p>
    </div>
  );
}

function Filters({ all, type, locality }: { all: Accommodation[]; type: string; locality: string }) {
  const { types, localities } = filterOptions(all);
  return (
    <form className={styles.filters} method="get" action="/alojamientos" aria-label="Filtrar alojamientos">
      <div className={styles.field}>
        <label htmlFor="f-type">Tipo</label>
        <select id="f-type" name="type" defaultValue={type}>
          <option value="">Todos los tipos</option>
          {types.map((t) => (
            <option key={t} value={t}>
              {typeLabel(t)}
            </option>
          ))}
        </select>
      </div>
      <div className={styles.field}>
        <label htmlFor="f-locality">Localidad</label>
        <select id="f-locality" name="locality" defaultValue={locality}>
          <option value="">Todas las localidades</option>
          {localities.map((l) => (
            <option key={l} value={l}>
              {l}
            </option>
          ))}
        </select>
      </div>
      <div className={styles.filterActions}>
        <button type="submit" className={`${buttons.button} ${buttons.secondary}`}>
          Filtrar
        </button>
        {(type || locality) && (
          <Link href="/alojamientos" className={styles.clear}>
            Quitar filtros
          </Link>
        )}
      </div>
    </form>
  );
}
