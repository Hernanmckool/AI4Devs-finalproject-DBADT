import { expect, test } from "@playwright/test";
import { Client } from "pg";

// SPEC-E2-01: E2-AC02, AC03, AC05, AC08, AC09 contra el sistema real.
// Sin valor por defecto: global-setup.ts exige DATABASE_URL y comprueba que sea la base del proyecto.
const DATABASE_URL = process.env.DATABASE_URL!;

async function fetchBooking(id: string) {
  const db = new Client({ connectionString: DATABASE_URL });
  await db.connect();
  try {
    const { rows } = await db.query(
      `SELECT a.name AS accommodation, b.status, b.contact_email, b.people_count,
              b.start_date::text AS start_date, b.end_date::text AS end_date, b.tour_id
       FROM booking_requests b JOIN accommodations a ON a.id = b.accommodation_id
       WHERE b.id = $1`,
      [id],
    );
    return rows[0];
  } finally {
    await db.end();
  }
}

test("el visitante solicita un alojamiento precargado y queda PENDING", async ({ page }) => {
  // Correo único por ejecución para identificar la fila sin datos reales.
  const email = `e2e+${Date.now()}@example.com`;

  // F2 (D-EF-09): el listado se movió de "/" a "/alojamientos"; es el único cambio de este archivo (EF3-AC01).
  await page.goto("/alojamientos");
  await expect(page.getByRole("heading", { name: "Alojamientos" })).toBeVisible();
  const list = page.getByRole("list", { name: "Alojamientos disponibles" });
  await expect(list.getByRole("heading", { name: "Hotel Crepúsculo Demo" })).toBeVisible();
  await expect(list.getByText("Apartamento Cerro Demo (inactivo)")).toHaveCount(0);

  await page.getByRole("link", { name: "Solicitar reserva en Posada Cardenalito Demo" }).click();
  await expect(page.getByRole("heading", { name: "Solicitar reserva" })).toBeVisible();

  await page.getByLabel("Nombre completo *").fill("Visitante E2E");
  await page.getByLabel("Correo electrónico *").fill(email);
  await page.getByLabel("Fecha de entrada *").fill("2027-01-10");
  await page.getByLabel("Fecha de salida *").fill("2027-01-12");
  await page.getByLabel("Cantidad de personas *").fill("3");
  await page.getByRole("button", { name: "Enviar solicitud" }).click();

  const confirmation = page.getByTestId("booking-confirmation");
  await expect(confirmation).toBeVisible();
  await expect(confirmation.getByRole("heading", { name: "Solicitud recibida" })).toBeVisible();
  await expect(confirmation).toContainText("no confirma la disponibilidad ni genera ningún pago");
  await expect(page.getByTestId("booking-status")).toContainText("PENDING");

  const reference = (await page.getByTestId("booking-reference").textContent())?.trim() ?? "";
  expect(reference).toMatch(/^[0-9a-f-]{36}$/);
  await page.screenshot({ path: "test-results/confirmacion-solicitud.png", fullPage: true });

  // La referencia mostrada corresponde a una fila PENDING real en PostgreSQL.
  const row = await fetchBooking(reference);
  expect(row).toMatchObject({
    accommodation: "Posada Cardenalito Demo",
    status: "PENDING",
    contact_email: email,
    people_count: 3,
    start_date: "2027-01-10",
    end_date: "2027-01-12",
    tour_id: null,
  });
});

test("fechas inválidas muestran el error de la API y no confirman", async ({ page }) => {
  await page.goto("/alojamientos/8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13/solicitar");
  await page.getByLabel("Nombre completo *").fill("Visitante E2E");
  await page.getByLabel("Correo electrónico *").fill("e2e-invalido@example.com");
  await page.getByLabel("Fecha de entrada *").fill("2027-01-12");
  await page.getByLabel("Fecha de salida *").fill("2027-01-10");
  await page.getByRole("button", { name: "Enviar solicitud" }).click();

  await expect(page.getByTestId("form-error")).toContainText(
    "La fecha de salida debe ser posterior a la fecha de entrada.",
  );
  await expect(page.getByLabel("Fecha de salida *")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByTestId("booking-confirmation")).toHaveCount(0);
});

test("un alojamiento inactivo no tiene formulario", async ({ page }) => {
  const res = await page.goto("/alojamientos/5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b/solicitar");
  expect(res?.status()).toBe(404);
});
