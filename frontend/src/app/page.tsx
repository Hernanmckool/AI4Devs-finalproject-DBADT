import Link from "next/link";
import { listAccommodations } from "@/services/api";
import type { Accommodation } from "@/types/api";

export const dynamic = "force-dynamic";

const typeLabels: Record<string, string> = {
  HOTEL: "Hotel",
  POSADA: "Posada",
  APARTAMENTO: "Apartamento",
  CASA_VACACIONAL: "Casa vacacional",
  OTRO: "Otro",
};

export default async function HomePage() {
  let accommodations: Accommodation[];
  try {
    accommodations = await listAccommodations();
  } catch {
    return (
      <div className="container">
        <div role="alert" className="notice notice-error">
          No pudimos cargar los alojamientos en este momento. Inténtalo de nuevo más tarde.
        </div>
      </div>
    );
  }

  return (
    <div className="container">
      <h1>Alojamientos</h1>
      <p className="lead">Elige un alojamiento y envíanos tu solicitud de reserva. No necesitas registrarte.</p>
      {accommodations.length === 0 ? (
        <p className="notice">Por ahora no hay alojamientos disponibles para solicitar.</p>
      ) : (
        <ul className="cards" aria-label="Alojamientos disponibles">
          {accommodations.map((a) => (
            <li key={a.id} className="card">
              <span className="badge">{typeLabels[a.accommodation_type] ?? a.accommodation_type}</span>
              <h2>{a.name}</h2>
              {a.address && <p className="muted">{a.address}</p>}
              {a.description && <p>{a.description}</p>}
              <Link className="button" href={`/alojamientos/${a.id}/solicitar`}>
                Solicitar reserva <span className="sr-only">en {a.name}</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
