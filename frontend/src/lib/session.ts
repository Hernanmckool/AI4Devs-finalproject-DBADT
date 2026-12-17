// Sesión administrativa (SPEC-EF-02 §3): el JWT vive solo en una cookie HttpOnly
// que el navegador no puede leer. Escribir o borrar la cookie solo es posible en
// Server Actions y Route Handlers.
import { cookies, headers } from "next/headers";

export const SESSION_COOKIE = "db_admin_session";

export async function getSessionToken(): Promise<string | undefined> {
  return (await cookies()).get(SESSION_COOKIE)?.value || undefined;
}

/** Secure cuando el sitio se sirve por HTTPS (directamente o tras un proxy). */
async function servedOverHttps(): Promise<boolean> {
  const h = await headers();
  const proto = h.get("x-forwarded-proto")?.split(",")[0]?.trim();
  if (proto) return proto === "https";
  return h.get("origin")?.startsWith("https://") ?? false;
}

export async function startSession(token: string, expiresAt: string): Promise<void> {
  const maxAge = Math.max(0, Math.floor((Date.parse(expiresAt) - Date.now()) / 1000));
  (await cookies()).set(SESSION_COOKIE, token, {
    httpOnly: true,
    sameSite: "strict",
    path: "/",
    maxAge,
    secure: await servedOverHttps(),
  });
}

export async function endSession(): Promise<void> {
  (await cookies()).delete(SESSION_COOKIE);
}
