import type { AdminBooking } from "@/types/api";
import { resolveAction } from "@/app/admin/actions";
import { SERVICE_LABEL } from "@/lib/adminFilters";
import StatusBadge from "./StatusBadge";
import SubmitButton from "./SubmitButton";
import styles from "./admin-ui.module.css";

const day = new Intl.DateTimeFormat("es-VE", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });
const stamp = new Intl.DateTimeFormat("es-VE", {
  day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "America/Caracas",
});
const fmtDay = (d: string) => day.format(new Date(`${d}T00:00:00Z`));

type Props = { booking: AdminBooking; back: string };

export default function BookingCard({ booking: b, back }: Props) {
  const dates = b.end_date ? `${fmtDay(b.start_date)} → ${fmtDay(b.end_date)}` : fmtDay(b.start_date);
  return (
    <article className={styles.card} aria-labelledby={`b-${b.id}`} data-status={b.status}>
      <header className={styles.cardHead}>
        <div>
          <p className={styles.service}>
            {SERVICE_LABEL[b.service.type] ?? b.service.type} · {b.service.name}
          </p>
          <h2 id={`b-${b.id}`} className={styles.contact}>
            {b.contact_name}
          </h2>
        </div>
        <StatusBadge status={b.status} />
      </header>

      <dl className={styles.facts}>
        <div>
          <dt>{b.end_date ? "Fechas" : "Fecha"}</dt>
          <dd>{dates}</dd>
        </div>
        <div>
          <dt>Personas</dt>
          <dd>{b.people_count}</dd>
        </div>
        <div>
          <dt>Recibida</dt>
          <dd>
            <time dateTime={b.created_at}>{stamp.format(new Date(b.created_at))}</time>
          </dd>
        </div>
      </dl>

      <details className={styles.details}>
        <summary>Contacto y observaciones</summary>
        <dl className={styles.detailList}>
          <div>
            <dt>Correo</dt>
            <dd>
              <a href={`mailto:${b.contact_email}`}>{b.contact_email}</a>
            </dd>
          </div>
          <div>
            <dt>Teléfono</dt>
            <dd>{b.contact_phone ?? "No indicado"}</dd>
          </div>
          <div>
            <dt>Observaciones</dt>
            <dd className={styles.observations}>{b.observations ?? "Sin observaciones"}</dd>
          </div>
          <div>
            <dt>Referencia</dt>
            <dd>
              <code>{b.id}</code>
            </dd>
          </div>
        </dl>
      </details>

      {b.status === "PENDING" && (
        <div className={styles.cardActions}>
          <form action={resolveAction}>
            <input type="hidden" name="id" value={b.id} />
            <input type="hidden" name="status" value="CONFIRMED" />
            <input type="hidden" name="back" value={back} />
            <SubmitButton variant="primary" pendingText="Confirmando…" label={`Confirmar la solicitud de ${b.contact_name}`}>
              Confirmar
            </SubmitButton>
          </form>
          <form action={resolveAction}>
            <input type="hidden" name="id" value={b.id} />
            <input type="hidden" name="status" value="REJECTED" />
            <input type="hidden" name="back" value={back} />
            <SubmitButton variant="secondary" pendingText="Rechazando…" label={`Rechazar la solicitud de ${b.contact_name}`}>
              Rechazar
            </SubmitButton>
          </form>
        </div>
      )}
    </article>
  );
}
