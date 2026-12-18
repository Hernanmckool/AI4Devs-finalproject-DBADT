import { expect, test } from "@playwright/test";
import { Client } from "pg";

// SPEC-EF-04: EF4-AC07, AC10, AC11 y AC12 contra el sistema real. Cada worker crea su
// propio alojamiento de directorio ficticio (example.com), con nombre, localidad y
// slug únicos, y lo borra al terminar: los workers en paralelo no se pisan y la
// prueba no depende de los establecimientos reales que haya cargados.
const DATABASE_URL = process.env.DATABASE_URL!;
const RUN = `${process.pid}`;
let NAME = "";
let LOCALITY = "";
let SLUG = "";
let fixtureId = "";

async function db<T>(fn: (c: Client) => Promise<T>): Promise<T> {
  const c = new Client({ connectionString: DATABASE_URL });
  await c.connect();
  try {
    return await fn(c);
  } finally {
    await c.end();
  }
}

test.beforeAll(async ({}, info) => {
  const tag = `${RUN}-${info.workerIndex}`;
  NAME = `Posada Directorio E2E ${tag}`;
  LOCALITY = `Localidad E2E ${tag}`;
  SLUG = `e2e-directorio-${tag}`;
  fixtureId = await db(async (c) => {
    await c.query("DELETE FROM accommodations WHERE slug = $1", [SLUG]);
    const { rows } = await c.query(
      `INSERT INTO accommodations (name, accommodation_type, slug, listing_mode, is_demo, locality, zone,
         official_url, source_url, verified_at, verification_method)
       VALUES ($1, 'POSADA', $3, 'DIRECTORIO', FALSE, $2, 'Zona E2E',
         'https://example.com/e2e', 'https://example.com/e2e', CURRENT_DATE, 'SITIO_OFICIAL')
       RETURNING id::text`,
      [NAME, LOCALITY, SLUG],
    );
    return rows[0].id as string;
  });
});

test.afterAll(async () => {
  await db((c) => c.query("DELETE FROM accommodations WHERE slug = $1", [SLUG]));
});

test("EF4-AC10: solicitud habilitada y directorio verificado, con acciones distintas", async ({ page }) => {
  await page.goto("/alojamientos");
  await expect(page.getByRole("heading", { level: 1, name: "Alojamientos" })).toBeVisible();

  // Los datos demo siguen en la lista de solicitudes y llevan la etiqueta Demostración.
  const bookable = page.getByRole("list", { name: "Alojamientos disponibles" });
  const demo = bookable.getByRole("listitem").filter({ hasText: "Hotel Crepúsculo Demo" });
  await expect(demo.getByText("Demostración")).toBeVisible();
  await expect(demo.getByRole("link", { name: "Solicitar reserva en Hotel Crepúsculo Demo" })).toBeVisible();
  await expect(bookable.getByText(NAME)).toHaveCount(0);

  // La ficha de directorio: enlace oficial seguro, fecha de verificación y sin reserva.
  const directory = page.getByRole("list", { name: "Directorio de alojamientos verificados" });
  const entry = directory.getByRole("listitem").filter({ hasText: NAME });
  await expect(entry.getByRole("heading", { name: NAME })).toBeVisible();
  await expect(entry).toContainText(`Posada · ${LOCALITY}`);
  await expect(entry).toContainText("Zona E2E");
  await expect(entry).toContainText(/Verificado el \d{1,2} de \p{L}+ de \d{4} en su sitio oficial/u);
  const official = entry.getByRole("link", { name: `Sitio oficial de ${NAME} (se abre en una pestaña nueva)` });
  await expect(official).toHaveAttribute("href", "https://example.com/e2e");
  await expect(official).toHaveAttribute("target", "_blank");
  await expect(official).toHaveAttribute("rel", /noopener/);
  await expect(official).toHaveAttribute("rel", /noreferrer/);
  await expect(entry.getByRole("link", { name: /Solicitar reserva/ })).toHaveCount(0);
  await expect(entry.getByText("Demostración")).toHaveCount(0);
});

test.describe("sin JavaScript", () => {
  test.use({ javaScriptEnabled: false });

  test("EF4-AC11: los filtros por tipo y localidad funcionan y quedan en la URL", async ({ page }) => {
    await page.goto("/alojamientos");
    await page.getByLabel("Tipo").selectOption("POSADA");
    await page.getByLabel("Localidad").selectOption(LOCALITY);
    await page.getByRole("button", { name: "Filtrar" }).click();

    await expect(page).toHaveURL(/type=POSADA/);
    await expect(page).toHaveURL(new RegExp(`locality=${encodeURIComponent(LOCALITY).replace(/%20/g, "\\+")}`));
    await expect(page.getByLabel("Tipo")).toHaveValue("POSADA");
    await expect(page.getByRole("status").filter({ hasText: "coincide" })).toContainText("1 alojamiento coincide");
    const directory = page.getByRole("list", { name: "Directorio de alojamientos verificados" });
    await expect(directory.getByRole("listitem")).toHaveCount(1);
    await expect(directory).toContainText(NAME);
    await expect(page.getByText("Ningún alojamiento con solicitud habilitada coincide con los filtros.")).toBeVisible();

    await page.getByRole("link", { name: "Quitar filtros" }).click();
    await expect(page).toHaveURL(/\/alojamientos$/);
    await expect(page.getByRole("list", { name: "Alojamientos disponibles" })).toBeVisible();
  });

  test("un filtro con un valor desconocido se ignora en lugar de fallar", async ({ page }) => {
    const res = await page.goto("/alojamientos?type=CASTILLO&locality=Atlantida");
    expect(res?.status()).toBe(200);
    await expect(page.getByRole("list", { name: "Alojamientos disponibles" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Quitar filtros" })).toHaveCount(0);
  });
});

test("EF4-AC12: la página de solicitud de un alojamiento de directorio es 404", async ({ page }) => {
  const res = await page.goto(`/alojamientos/${fixtureId}/solicitar`);
  expect(res?.status()).toBe(404);
  await expect(page.getByRole("heading", { name: "No encontramos esta página." })).toBeVisible();
});

test("EF4-AC07: la API rechaza una solicitud a un alojamiento de directorio y no la guarda", async ({ request }) => {
  const count = () => db(async (c) => Number((await c.query("SELECT count(*) FROM booking_requests")).rows[0].count));
  const before = await count();
  const res = await request.post("/api/v1/booking-requests", {
    data: {
      accommodation_id: fixtureId,
      contact_name: "Visitante E2E",
      contact_email: `e2e+${Date.now()}@example.com`,
      start_date: "2027-01-10",
      end_date: "2027-01-12",
      people_count: 2,
    },
  });
  expect(res.status()).toBe(404);
  expect((await res.json()).error).toBe("SERVICE_NOT_AVAILABLE");
  expect(await count()).toBe(before);
});

// EF4-AC13: los alojamientos reales que la API publica (no la ficha ficticia de esta prueba)
// aparecen en /alojamientos con su enlace oficial, sin botón de reserva y sin la etiqueta
// de demostración; su página de solicitud es 404. Los dos demo conservan su etiqueta.
// En una instalación nueva no hay reales hasta ejecutar `make directory-load APPLY=1`:
// entonces la prueba se omite y Playwright lo informa como skipped.
test("EF4-AC13: los alojamientos reales publicados se ven sin botón de reserva", async ({ page, request }) => {
  type Item = { id: string; name: string; listing_mode: string; is_demo: boolean; official_url?: string | null };
  const res = await request.get("/api/v1/accommodations");
  expect(res.ok()).toBeTruthy();
  const items = ((await res.json()).data as Item[]).filter((a) => !a.name.includes(" E2E "));
  const real = items.filter((a) => a.listing_mode === "DIRECTORIO" && !a.is_demo);
  const demos = items.filter((a) => a.is_demo);
  test.skip(real.length === 0, "No hay alojamientos reales cargados (make directory-load APPLY=1)");

  await page.goto("/alojamientos");
  const directory = page.getByRole("list", { name: "Directorio de alojamientos verificados" });
  for (const a of real) {
    const entry = directory.getByRole("listitem").filter({ has: page.getByRole("heading", { name: a.name, exact: true }) });
    await expect(entry, a.name).toHaveCount(1);
    await expect(entry.getByRole("link", { name: /Sitio oficial/ })).toHaveAttribute("href", a.official_url!);
    await expect(entry.getByRole("link", { name: /Solicitar reserva/ })).toHaveCount(0);
    await expect(entry.getByText("Demostración")).toHaveCount(0);
  }

  const bookable = page.getByRole("list", { name: "Alojamientos disponibles" });
  for (const a of demos) {
    const card = bookable.getByRole("listitem").filter({ hasText: a.name });
    await expect(card.getByText("Demostración"), a.name).toBeVisible();
  }
  for (const a of real) {
    await expect(bookable.getByText(a.name, { exact: true }), a.name).toHaveCount(0);
    const solicitar = await page.goto(`/alojamientos/${a.id}/solicitar`);
    expect(solicitar?.status(), a.name).toBe(404);
  }
});
