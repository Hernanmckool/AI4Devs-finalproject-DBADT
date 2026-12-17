import { NextResponse, type NextRequest } from "next/server";
import { SESSION_COOKIE } from "@/lib/session";

// La API respondió 401/403 mientras se pintaba la bandeja (token caducado o
// cuenta desactivada). Un Server Component no puede borrar cookies, así que se
// pasa por aquí: se borra la sesión y se vuelve al login.
export function GET(request: NextRequest) {
  const res = NextResponse.redirect(new URL("/admin/login?motivo=expirada", request.url), 303);
  res.cookies.delete(SESSION_COOKIE);
  return res;
}
