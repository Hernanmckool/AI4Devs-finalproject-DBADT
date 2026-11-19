import type {
  Accommodation,
  AccommodationBookingRequest,
  ApiError,
  BookingCreated,
} from "@/types/api";

// En el servidor (Server Components) se llama directo a la API; en el navegador
// se usa la ruta relativa que Next.js reenvía (D-E2-03).
function baseUrl(): string {
  if (typeof window === "undefined") {
    return process.env.API_URL ?? "http://localhost:8080";
  }
  return "";
}

export async function listAccommodations(): Promise<Accommodation[]> {
  const res = await fetch(`${baseUrl()}/api/v1/accommodations`, { cache: "no-store" });
  if (!res.ok) throw new Error(`GET /accommodations → ${res.status}`);
  const body = (await res.json()) as { data: Accommodation[] };
  return body.data;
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
