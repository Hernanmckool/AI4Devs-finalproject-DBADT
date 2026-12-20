"use server";

// Server Actions del panel (SPEC-EF-02 §3 y §5). Next.js comprueba el origen de
// cada Server Action, y la API solo acepta el token en la cabecera: una petición
// entre sitios no lleva credenciales.
import { headers } from "next/headers";
import { redirect } from "next/navigation";
import { apiLogin, apiResolveBooking } from "@/services/admin";
import { endSession, getSessionToken, startSession } from "@/lib/session";
import { UUID_RE } from "@/lib/adminFilters";

export type LoginState = { error?: string; email?: string };

export async function loginAction(_prev: LoginState, form: FormData): Promise<LoginState> {
  const email = String(form.get("email") ?? "").trim();
  const password = String(form.get("password") ?? "");
  if (!email || !password) {
    return { email, error: "Escribe tu correo y tu contraseña." };
  }
  let result: Awaited<ReturnType<typeof apiLogin>>;
  try {
    // En Vercel, x-forwarded-for lo fija la plataforma con la IP real del cliente.
    const h = await headers();
    const clientIp = h.get("x-forwarded-for")?.split(",")[0]?.trim() || h.get("x-real-ip") || undefined;
    result = await apiLogin(email, password, clientIp);
  } catch {
    return { email, error: "No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos." };
  }
  if (!result.ok) {
    if (result.status === 401) return { email, error: "Correo o contraseña incorrectos." };
    if (result.status === 400) return { email, error: "Revisa el correo y la contraseña." };
    if (result.status === 429) return { email, error: "Demasiados intentos fallidos. Espera unos minutos antes de volver a intentarlo." };
    return { email, error: "No pudimos iniciar sesión ahora. Inténtalo de nuevo en unos minutos." };
  }
  await startSession(result.data.access_token, result.data.expires_at);
  redirect("/admin/solicitudes");
}

export async function logoutAction(): Promise<void> {
  await endSession();
  redirect("/admin/login?salida=1");
}

/** Solo se vuelve a la bandeja; nunca a una URL externa (sin open redirect). */
function backTo(raw: FormDataEntryValue | null, extra: Record<string, string>): string {
  const back = typeof raw === "string" && raw.startsWith("/admin/solicitudes") && !raw.startsWith("//") ? raw : "/admin/solicitudes";
  const url = new URL(back, "http://local");
  for (const k of ["aviso", "ref", "actual"]) url.searchParams.delete(k);
  for (const [k, v] of Object.entries(extra)) url.searchParams.set(k, v);
  return `${url.pathname}${url.search}`;
}

export async function resolveAction(form: FormData): Promise<void> {
  const id = String(form.get("id") ?? "");
  const status = String(form.get("status") ?? "");
  const back = form.get("back");
  const token = await getSessionToken();
  if (!token) redirect("/admin/login");
  if (!UUID_RE.test(id) || (status !== "CONFIRMED" && status !== "REJECTED")) {
    redirect(backTo(back, { aviso: "error" }));
  }

  let result: Awaited<ReturnType<typeof apiResolveBooking>> | undefined;
  try {
    result = await apiResolveBooking(token, id, status);
  } catch {
    result = undefined;
  }
  if (result?.ok) {
    redirect(backTo(back, { aviso: status === "CONFIRMED" ? "confirmada" : "rechazada", ref: id }));
  }
  switch (result?.status) {
    case 401:
    case 403:
      await endSession();
      redirect("/admin/login?motivo=expirada");
    case 409: {
      const current = result.error?.details?.current_status ?? "";
      redirect(backTo(back, { aviso: "conflicto", ref: id, actual: String(current) }));
    }
    case 404:
      redirect(backTo(back, { aviso: "no-existe", ref: id }));
    default:
      redirect(backTo(back, { aviso: "error", ref: id }));
  }
}
