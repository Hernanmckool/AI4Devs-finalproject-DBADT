// Llamadas administrativas a la API Go. Solo se importan desde código de
// servidor (Server Components, Server Actions): el token nunca llega al navegador
// (D-EF-01, EF2-AC14).
import type { AdminBookingList, ApiError, BookingStatus, LoginResponse } from "@/types/api";
import { baseUrl } from "./api";

export type ApiResult<T> = { ok: true; data: T } | { ok: false; status: number; error?: ApiError };

async function call<T>(path: string, init: RequestInit): Promise<ApiResult<T>> {
  const res = await fetch(`${baseUrl()}/api/v1${path}`, { ...init, cache: "no-store" });
  const body = (await res.json().catch(() => undefined)) as unknown;
  if (res.ok) return { ok: true, data: body as T };
  return { ok: false, status: res.status, error: body as ApiError | undefined };
}

const json = { "Content-Type": "application/json" };
const bearer = (token: string) => ({ Authorization: `Bearer ${token}` });

export function apiLogin(email: string, password: string) {
  return call<LoginResponse>("/auth/login", { method: "POST", headers: json, body: JSON.stringify({ email, password }) });
}

export function apiListBookings(token: string, query: URLSearchParams) {
  const qs = query.toString();
  return call<AdminBookingList>(`/booking-requests${qs ? `?${qs}` : ""}`, { headers: bearer(token) });
}

export function apiResolveBooking(token: string, id: string, status: Exclude<BookingStatus, "PENDING">) {
  return call<{ id: string; status: BookingStatus; message: string }>(
    `/booking-requests/${encodeURIComponent(id)}/status`,
    { method: "PATCH", headers: { ...json, ...bearer(token) }, body: JSON.stringify({ status }) },
  );
}
