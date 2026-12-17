import Link from "next/link";
import { redirect } from "next/navigation";
import AdminFilters from "@/components/admin/AdminFilters";
import BookingCard from "@/components/admin/BookingCard";
import SubmitButton from "@/components/admin/SubmitButton";
import EmptyState from "@/components/ui/EmptyState";
import Notice from "@/components/ui/Notice";
import Pagination from "@/components/ui/Pagination";
import { adminHref, readAdminFilters, STATUS_LABEL, toApiQuery, UUID_RE } from "@/lib/adminFilters";
import { getSessionToken } from "@/lib/session";
import { apiListBookings } from "@/services/admin";
import { logoutAction } from "../actions";
import styles from "../admin.module.css";

type Props = { searchParams: Promise<Record<string, string | string[] | undefined>> };

const VIEW_TITLE: Record<string, string> = {
  PENDING: "Pendientes de respuesta",
  CONFIRMED: "Confirmadas",
  REJECTED: "Rechazadas",
  ALL: "Todas las solicitudes",
};

/** Resultado de la última acción, leído de la URL y validado (no se pinta texto arbitrario). */
function Flash({ sp }: { sp: Record<string, string | string[] | undefined> }) {
  const aviso = typeof sp.aviso === "string" ? sp.aviso : "";
  const ref = typeof sp.ref === "string" && UUID_RE.test(sp.ref) ? sp.ref : "";
  const short = ref ? ` ${ref.slice(0, 8)}` : "";
  switch (aviso) {
    case "confirmada":
      return <Notice tone="info" title={`Solicitud${short} confirmada.`}>El estado quedó guardado como Confirmada.</Notice>;
    case "rechazada":
      return <Notice tone="info" title={`Solicitud${short} rechazada.`}>El estado quedó guardado como Rechazada.</Notice>;
    case "conflicto": {
      const actual = typeof sp.actual === "string" ? STATUS_LABEL[sp.actual] : undefined;
      return (
        <Notice tone="error" title={`La solicitud${short} ya fue resuelta.`}>
          Otra persona la resolvió antes{actual ? `: su estado actual es ${actual}` : ""}. No se aplicó ningún cambio.
        </Notice>
      );
    }
    case "no-existe":
      return <Notice tone="error" title={`La solicitud${short} no existe.`} />;
    case "error":
      return <Notice tone="error" title="No se pudo actualizar la solicitud.">Inténtalo de nuevo en unos minutos.</Notice>;
    default:
      return null;
  }
}

export default async function AdminBookingsPage({ searchParams }: Props) {
  const sp = await searchParams;
  const token = await getSessionToken();
  if (!token) redirect("/admin/login");

  const filters = readAdminFilters(sp);
  const result = await apiListBookings(token, toApiQuery(filters));
  if (!result.ok && (result.status === 401 || result.status === 403)) redirect("/admin/sesion-expirada");
  if (!result.ok && result.status !== 400) {
    throw new Error(`GET /booking-requests → ${result.status}`);
  }
  const back = adminHref(filters);

  return (
    <>
      <header className={styles.head}>
        <div>
          <p className={styles.eyebrow}>Administración</p>
          <h1 className={styles.title}>Solicitudes de reserva</h1>
        </div>
        <form action={logoutAction}>
          <SubmitButton variant="secondary" pendingText="Cerrando…">
            Cerrar sesión
          </SubmitButton>
        </form>
      </header>

      <AdminFilters filters={filters} key={back} />
      <Flash sp={sp} />

      {!result.ok ? (
        <Notice tone="error" title="Los filtros no son válidos." action={<Link href="/admin/solicitudes">Restablecer filtros</Link>}>
          {result.error?.details ? (
            <ul>
              {Object.values(result.error.details).map((m) => (
                <li key={m}>{m}</li>
              ))}
            </ul>
          ) : (
            result.error?.message
          )}
        </Notice>
      ) : (
        <section aria-labelledby="view-title" className={styles.results}>
          <div className={styles.summary}>
            <h2 id="view-title" className={styles.viewTitle}>
              {VIEW_TITLE[filters.status] ?? "Solicitudes"}
            </h2>
            <p className={styles.muted} role="status">
              {result.data.pagination.total === 1 ? "1 solicitud" : `${result.data.pagination.total} solicitudes`}
            </p>
          </div>
          {result.data.data.length === 0 ? (
            <EmptyState title="No hay solicitudes con estos filtros.">
              {filters.status === "PENDING" ? "Todo al día: no queda ninguna solicitud por responder." : "Prueba con otro estado o con otras fechas."}
            </EmptyState>
          ) : (
            <ul className={styles.list} aria-label="Solicitudes">
              {result.data.data.map((b) => (
                <li key={b.id}>
                  <BookingCard booking={b} back={back} />
                </li>
              ))}
            </ul>
          )}
          <Pagination
            page={result.data.pagination.page}
            totalPages={result.data.pagination.total_pages}
            hrefFor={(n) => adminHref({ ...filters, page: String(n) })}
          />
        </section>
      )}
    </>
  );
}
