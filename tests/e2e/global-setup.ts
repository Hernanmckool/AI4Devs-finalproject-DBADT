import type { FullConfig } from "@playwright/test";
import { Client } from "pg";

// Comprobaciones de identidad, solo de lectura, antes de cualquier test: evitan
// que el recorrido escriba en la API o lea la base de otro proyecto que use los
// mismos puertos (incidente de F4, ver docs/architecture/testing-strategy.md).
export default async function globalSetup(config: FullConfig): Promise<void> {
  const baseURL = config.projects[0].use.baseURL!;

  // 1. El frontend reenvía /api/v1/* a la API de Descubre Barquisimeto.
  let status = 0;
  let ours = false;
  try {
    const res = await fetch(`${baseURL}/api/v1/categories`);
    status = res.status;
    const body = (await res.json().catch(() => null)) as { data?: { slug?: unknown }[] } | null;
    ours = res.ok && Array.isArray(body?.data) && body!.data!.some((c) => c.slug === "historico");
  } catch {
    status = 0;
  }
  if (!ours) {
    throw new Error(
      `El frontend en ${baseURL} no reenvía a la API de este proyecto ` +
        `(GET /api/v1/categories → ${status || "sin respuesta"}). Revisa WEB_PORT/WEB_URL y API_URL en .env, ` +
        "y recompila con `make web-prod`: las rewrites se fijan al compilar.",
    );
  }

  // 2. DATABASE_URL es la base de este proyecto (la usa booking-request.spec.ts).
  const url = process.env.DATABASE_URL?.trim();
  if (!url) throw new Error("DATABASE_URL no está definida (ver .env.example o usa `make test-e2e`).");
  const db = new Client({ connectionString: url });
  try {
    await db.connect();
    const { rows } = await db.query(
      "SELECT to_regclass('public.booking_requests') IS NOT NULL AND to_regclass('public.attraction_images') IS NOT NULL AND to_regclass('public.users') IS NOT NULL AS ours",
    );
    if (!rows[0]?.ours) throw new Error("faltan las tablas booking_requests, attraction_images o users (¿migraciones aplicadas?)");
  } catch (err) {
    throw new Error(
      `DATABASE_URL no apunta a la base de este proyecto: ${(err as Error).message}. Revisa POSTGRES_PORT y DATABASE_URL en .env.`,
    );
  } finally {
    await db.end().catch(() => undefined);
  }
}
