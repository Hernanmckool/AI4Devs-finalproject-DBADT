import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import BookingForm from "@/components/BookingForm";
import { typeLabel } from "@/lib/accommodations";
import { listAccommodations } from "@/services/api";
import styles from "../../alojamientos.module.css";

export const dynamic = "force-dynamic";

export const metadata: Metadata = { title: "Solicitar reserva · Descubre Barquisimeto" };

export default async function RequestBookingPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  // Sin endpoint de detalle en el contrato: se busca en la lista de activos (D-E2-01).
  // SPEC-EF-04 §4.3: un alojamiento del directorio no admite solicitudes → 404.
  const accommodation = (await listAccommodations({ listing_mode: "SOLICITUD_HABILITADA" })).find((a) => a.id === id);
  if (!accommodation || accommodation.listing_mode !== "SOLICITUD_HABILITADA") notFound();

  return (
    <div className={styles.page}>
      <Link href="/alojamientos" className={styles.back}>
        ← Volver a alojamientos
      </Link>
      <div className={styles.request}>
        <aside className={styles.requestAside}>
          <p className={styles.eyebrow}>Solicitud sin registro</p>
          <h1 className={styles.title}>Solicitar reserva</h1>
          <div className={styles.summary}>
            <p className={styles.type}>
              {typeLabel(accommodation.accommodation_type)}
              {accommodation.is_demo && " · Demostración"}
            </p>
            <h2>{accommodation.name}</h2>
            {accommodation.address && <p>{accommodation.address}</p>}
          </div>
          <ol className={styles.steps}>
            <li>Indica tus datos de contacto, fechas y cuántas personas viajan.</li>
            <li>Recibes un número de referencia con estado pendiente.</li>
            <li>La agencia revisa la disponibilidad y te escribe para confirmarla.</li>
          </ol>
        </aside>
        <BookingForm accommodationId={accommodation.id} accommodationName={accommodation.name} />
      </div>
    </div>
  );
}
