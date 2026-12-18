import type { Accommodation } from "@/types/api";

// Etiquetas de accommodation_type (openapi.yaml AccommodationType).
export const typeLabels: Record<string, string> = {
  HOTEL: "Hotel",
  POSADA: "Posada",
  APARTAHOTEL: "Apartahotel",
  APARTAMENTO: "Apartamento",
  CASA_VACACIONAL: "Casa vacacional",
  ALQUILER_TEMPORAL: "Alquiler temporal",
  OTRO: "Otro",
};

export const typeLabel = (t: string) => typeLabels[t] ?? t;

const dateFmt = new Intl.DateTimeFormat("es-VE", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });

/** "2026-12-18" → "18 de diciembre de 2026". La fecha del contrato no tiene hora. */
export function formatVerifiedDate(iso: string): string {
  const d = new Date(`${iso}T00:00:00Z`);
  return Number.isNaN(d.getTime()) ? iso : dateFmt.format(d);
}

export type DirectoryFilters = { type: string; locality: string };

/**
 * Filtros de /alojamientos desde la URL (SPEC-EF-04 §4.3). Solo se aceptan valores
 * presentes en los datos: un valor desconocido se ignora en lugar de provocar un 400.
 */
export function readFilters(
  params: Record<string, string | string[] | undefined>,
  all: Accommodation[],
): DirectoryFilters {
  const one = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v)?.trim() ?? "";
  const type = one(params.type).toUpperCase();
  const locality = one(params.locality);
  return {
    type: all.some((a) => a.accommodation_type === type) ? type : "",
    locality: all.some((a) => a.locality?.toLowerCase() === locality.toLowerCase()) ? locality : "",
  };
}

/** Opciones de filtro a partir de los datos, ordenadas y sin repetidos. */
export function filterOptions(all: Accommodation[]) {
  const types = [...new Set(all.map((a) => a.accommodation_type))].sort((a, b) =>
    typeLabel(a).localeCompare(typeLabel(b), "es"),
  );
  const localities = [...new Set(all.map((a) => a.locality).filter((l): l is string => !!l))].sort((a, b) =>
    a.localeCompare(b, "es"),
  );
  return { types, localities };
}
