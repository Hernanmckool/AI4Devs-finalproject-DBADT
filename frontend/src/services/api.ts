import type {
  Accommodation,
  AccommodationFilters,
  AccommodationBookingRequest,
  ApiError,
  AttractionList,
  BookingCreated,
  Category,
} from "@/types/api";

// En el servidor (Server Components) se llama directo a la API; en el navegador
// se usa la ruta relativa que Next.js reenvía (D-E2-03). Sin valor por defecto:
// API_URL es obligatoria (ver next.config.ts).
export function baseUrl(): string {
  if (typeof window === "undefined") {
    const url = process.env.API_URL?.trim();
    if (!url) throw new Error("API_URL no está definida (ver .env.example)");
    return url;
  }
  return "";
}

export async function listAccommodations(filters: AccommodationFilters = {}): Promise<Accommodation[]> {
  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(filters)) if (v) qs.set(k, v);
  const suffix = qs.size ? `?${qs}` : "";
  const res = await fetch(`${baseUrl()}/api/v1/accommodations${suffix}`, { cache: "no-store" });
  if (!res.ok) throw new Error(`GET /accommodations → ${res.status}`);
  const body = (await res.json()) as { data: Accommodation[] };
  return body.data;
}

/** Filtros del catálogo tal como llegan en la URL; la API los valida (SPEC-EF-01 §7). */
export type AttractionQuery = {
  q?: string;
  category?: string;
  page?: string;
  limit?: string;
};

export type ListAttractionsResult =
  | { ok: true; data: AttractionList }
  | { ok: false; invalid: true; error: ApiError };

/**
 * GET /attractions. Un 400 (URL manipulada) se devuelve como resultado para que la
 * página ofrezca volver al catálogo; cualquier otro fallo lanza un error.
 */
export async function listAttractions(query: AttractionQuery): Promise<ListAttractionsResult> {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (value) params.set(key, value);
  }
  const qs = params.size > 0 ? `?${params}` : "";
  const res = await fetch(`${baseUrl()}/api/v1/attractions${qs}`, { cache: "no-store" });
  if (res.status === 400) {
    return { ok: false, invalid: true, error: (await res.json()) as ApiError };
  }
  if (!res.ok) throw new Error(`GET /attractions → ${res.status}`);
  return { ok: true, data: (await res.json()) as AttractionList };
}

export async function listCategories(): Promise<Category[]> {
  const res = await fetch(`${baseUrl()}/api/v1/categories`, { cache: "no-store" });
  if (!res.ok) throw new Error(`GET /categories → ${res.status}`);
  return ((await res.json()) as { data: Category[] }).data;
}

export type CreateBookingResult =
  | { ok: true; data: BookingCreated }
  | { ok: false; error: ApiError };

const genericError: ApiError = {
  error: "NETWORK_ERROR",
  message: "No pudimos enviar tu solicitud. Revisa tu conexión e inténtalo de nuevo.",
};

export async function createBookingRequest(
  payload: AccommodationBookingRequest,
): Promise<CreateBookingResult> {
  let res: Response;
  try {
    res = await fetch(`${baseUrl()}/api/v1/booking-requests`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
  } catch {
    return { ok: false, error: genericError };
  }
  const body = await res.json().catch(() => null);
  if (res.status === 201 && body) return { ok: true, data: body as BookingCreated };
  return { ok: false, error: (body as ApiError | null) ?? genericError };
}
