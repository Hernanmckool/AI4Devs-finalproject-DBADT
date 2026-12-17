import type { Metadata } from "next";
import Link from "next/link";
import EmptyState from "@/components/ui/EmptyState";
import Notice from "@/components/ui/Notice";
import { listAccommodations } from "@/services/api";
import type { Accommodation } from "@/types/api";
import buttons from "@/components/ui/Button.module.css";
import styles from "./alojamientos.module.css";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Alojamientos · Descubre Barquisimeto",
  description: "Solicita alojamiento en Barquisimeto sin registrarte; la agencia revisa cada solicitud.",
};

const typeLabels: Record<string, string> = {
  HOTEL: "Hotel",
  POSADA: "Posada",
  APARTAMENTO: "Apartamento",
  CASA_VACACIONAL: "Casa vacacional",
  OTRO: "Otro",
};

// Listado de alojamientos (D-EF-09: se movió desde "/"). Sin fotos: el contrato
// no las incluye y no se usan imágenes ilustrativas como si fueran reales.
export default async function AccommodationsPage() {
  let accommodations: Accommodation[] | null = null;
  try {
    accommodations = await listAccommodations();
  } catch {
    accommodations = null;
  }

  return (
    <div className={styles.page}>
      <header className={styles.intro}>
        <p className={styles.eyebrow}>Dónde quedarse</p>
        <h1 className={styles.title}>Alojamientos</h1>
        <p className={styles.lead}>
          Elige un alojamiento y envíanos tu solicitud de reserva. No necesitas registrarte: la agencia revisa cada
          solicitud y te escribe para confirmarla.
        </p>
      </header>

      {accommodations === null ? (
        <Notice tone="error" title="No pudimos cargar los alojamientos en este momento.">
          Inténtalo de nuevo más tarde.
        </Notice>
      ) : accommodations.length === 0 ? (
        <EmptyState title="Por ahora no hay alojamientos disponibles para solicitar." />
      ) : (
        <ul className={styles.list} aria-label="Alojamientos disponibles">
          {accommodations.map((a, i) => (
            <li key={a.id} className={styles.row} style={{ "--order": i } as React.CSSProperties}>
              <p className={styles.index} aria-hidden="true">
                {String(i + 1).padStart(2, "0")}
              </p>
              <div className={styles.body}>
                <p className={styles.type}>{typeLabels[a.accommodation_type] ?? a.accommodation_type}</p>
                <h2 className={styles.name}>{a.name}</h2>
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

      <p className={styles.disclaimer}>
        Los alojamientos de esta lista son datos de demostración del proyecto. Enviar una solicitud no confirma
        disponibilidad ni genera pagos.
      </p>
    </div>
  );
}
