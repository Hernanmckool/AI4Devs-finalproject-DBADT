// Filtros de la bandeja en la URL (SPEC-EF-02 §5). Por defecto se muestran las
// PENDING; "ALL" quita el filtro de estado. La API valida el resto (EF2-AC08).
export type AdminFilters = {
  status: string; // PENDING | CONFIRMED | REJECTED | ALL (o un valor inválido que la API rechazará)
  service_type: string;
  from: string;
  to: string;
  page: string;
};

type Params = Record<string, string | string[] | undefined>;
const one = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v)?.trim() ?? "";

export function readAdminFilters(sp: Params): AdminFilters {
  return {
    status: one(sp.status) || "PENDING",
    service_type: one(sp.service_type),
    from: one(sp.from),
    to: one(sp.to),
    page: one(sp.page),
  };
}

export function toApiQuery(f: AdminFilters): URLSearchParams {
  const q = new URLSearchParams();
  if (f.status !== "ALL") q.set("status", f.status);
  if (f.service_type) q.set("service_type", f.service_type);
  if (f.from) q.set("from", f.from);
  if (f.to) q.set("to", f.to);
  if (f.page) q.set("page", f.page);
  return q;
}

/** URL de la bandeja; omite los valores por defecto (PENDING y página 1). */
export function adminHref(f: AdminFilters, extra: Record<string, string> = {}): string {
  const q = new URLSearchParams();
  if (f.status !== "PENDING") q.set("status", f.status);
  if (f.service_type) q.set("service_type", f.service_type);
  if (f.from) q.set("from", f.from);
  if (f.to) q.set("to", f.to);
  if (f.page && f.page !== "1") q.set("page", f.page);
  for (const [k, v] of Object.entries(extra)) q.set(k, v);
  const qs = q.toString();
  return `/admin/solicitudes${qs ? `?${qs}` : ""}`;
}

export const STATUS_LABEL: Record<string, string> = {
  PENDING: "Pendiente",
  CONFIRMED: "Confirmada",
  REJECTED: "Rechazada",
};

export const SERVICE_LABEL: Record<string, string> = {
  ACCOMMODATION: "Alojamiento",
  TOUR: "Tour",
};

export const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
