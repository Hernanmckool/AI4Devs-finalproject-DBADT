import { NextResponse, type NextRequest } from "next/server";

// SPEC-EF-02 §5: sin cookie de sesión, /admin/* (salvo el login) redirige al login.
// La validez real del token la decide la API en cada petición (D-EF-13); aquí
// solo se comprueba que la cookie exista. El nombre se repite a propósito: Proxy
// no debe depender de módulos compartidos.
const SESSION_COOKIE = "db_admin_session";

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const hasSession = request.cookies.has(SESSION_COOKIE);
  let response: NextResponse;
  if (pathname === "/admin/login") {
    response = hasSession ? NextResponse.redirect(new URL("/admin/solicitudes", request.url)) : NextResponse.next();
  } else if (!hasSession) {
    response = NextResponse.redirect(new URL("/admin/login", request.url));
  } else {
    response = NextResponse.next();
  }
  response.headers.set("X-Robots-Tag", "noindex, nofollow");
  response.headers.set("Cache-Control", "no-store");
  return response;
}

export const config = {
  matcher: ["/admin", "/admin/:path*"],
};
