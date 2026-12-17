import Form from "next/form";
import Link from "next/link";
import type { AdminFilters as Filters } from "@/lib/adminFilters";
import buttons from "@/components/ui/Button.module.css";
import styles from "./admin-ui.module.css";

// Filtros por GET: la URL refleja la vista y se puede compartir o recargar.
export default function AdminFilters({ filters }: { filters: Filters }) {
  return (
    <Form action="/admin/solicitudes" className={styles.filters} aria-label="Filtrar solicitudes">
      <div className={styles.field}>
        <label htmlFor="f-status" className={styles.label}>
          Estado
        </label>
        <select id="f-status" name="status" defaultValue={filters.status} className={styles.control}>
          <option value="PENDING">Pendientes</option>
          <option value="CONFIRMED">Confirmadas</option>
          <option value="REJECTED">Rechazadas</option>
          <option value="ALL">Todas</option>
        </select>
      </div>
      <div className={styles.field}>
        <label htmlFor="f-type" className={styles.label}>
          Servicio
        </label>
        <select id="f-type" name="service_type" defaultValue={filters.service_type} className={styles.control}>
          <option value="">Todos</option>
          <option value="ACCOMMODATION">Alojamiento</option>
          <option value="TOUR">Tour</option>
        </select>
      </div>
      <div className={styles.field}>
        <label htmlFor="f-from" className={styles.label}>
          Llegada desde
        </label>
        <input id="f-from" name="from" type="date" defaultValue={filters.from} className={styles.control} />
      </div>
      <div className={styles.field}>
        <label htmlFor="f-to" className={styles.label}>
          Llegada hasta
        </label>
        <input id="f-to" name="to" type="date" defaultValue={filters.to} className={styles.control} />
      </div>
      <div className={styles.filterActions}>
        <button type="submit" className={`${buttons.button} ${buttons.primary}`}>
          Aplicar filtros
        </button>
        <Link href="/admin/solicitudes" className={styles.reset}>
          Restablecer
        </Link>
      </div>
    </Form>
  );
}
