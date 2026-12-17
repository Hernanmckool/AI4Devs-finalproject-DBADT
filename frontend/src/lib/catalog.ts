// Filtros del catálogo en la URL (SPEC-EF-01 §7): toda vista se puede compartir.
export type CatalogFilters = {
  q: string;
  category: string;
  page: string;
  limit: string;
};

type SearchParams = Record<string, string | string[] | undefined>;

function first(v: string | string[] | undefined): string {
  return (Array.isArray(v) ? v[0] : v) ?? "";
}

export function readFilters(sp: SearchParams): CatalogFilters {
  return { q: first(sp.q), category: first(sp.category), page: first(sp.page), limit: first(sp.limit) };
}

/** URL del catálogo con los filtros dados; omite los vacíos y la página 1. */
export function catalogHref(f: Partial<CatalogFilters>): string {
  const params = new URLSearchParams();
  if (f.q?.trim()) params.set("q", f.q.trim());
  if (f.category) params.set("category", f.category);
  if (f.page && f.page !== "1") params.set("page", f.page);
  if (f.limit) params.set("limit", f.limit);
  const qs = params.toString();
  return qs ? `/atractivos?${qs}` : "/atractivos";
}
