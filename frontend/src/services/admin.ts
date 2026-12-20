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

/**
 * En el despliegue público (deploy/vercel-demo) la API solo acepta el login con el
 * token compartido LOGIN_PROXY_TOKEN y limita los fallos por la IP de cliente que se
 * reenvía aquí. Sin la variable (instalación local) la petición es la de siempre.
 */
export function apiLogin(email: string, password: string, clientIp?: string) {
  const proxyToken = process.env.LOGIN_PROXY_TOKEN?.trim();
  const headers: Record<string, string> = { ...json };
  if (proxyToken) {
    headers["X-Login-Proxy-Token"] = proxyToken;
    if (clientIp) headers["X-Login-Client-IP"] = clientIp;
  }
  return call<LoginResponse>("/auth/login", { method: "POST", headers, body: JSON.stringify({ email, password }) });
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
