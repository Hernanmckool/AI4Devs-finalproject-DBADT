import Link from "next/link";
import { notFound } from "next/navigation";
import BookingForm from "@/components/BookingForm";
import { listAccommodations } from "@/services/api";

export const dynamic = "force-dynamic";

export default async function RequestBookingPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  // Sin endpoint de detalle en el contrato: se busca en la lista de activos (D-E2-01).
  const accommodation = (await listAccommodations()).find((a) => a.id === id);
  if (!accommodation) notFound();

  return (
    <>
      <p>
        <Link href="/">← Volver a alojamientos</Link>
      </p>
      <h1>Solicitar reserva</h1>
      <p className="lead">
        <strong>{accommodation.name}</strong>
        {accommodation.address ? ` · ${accommodation.address}` : ""}
      </p>
      <BookingForm accommodationId={accommodation.id} accommodationName={accommodation.name} />
    </>
  );
}
