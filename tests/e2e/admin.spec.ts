import { execFileSync } from "node:child_process";
import { randomBytes } from "node:crypto";
import path from "node:path";
import { expect, test, type Page } from "@playwright/test";
import { Client } from "pg";

// SPEC-EF-02 §6: E2E-ADM01 a E2E-ADM05 contra el sistema real (HU-003).
// La prueba crea su propio ADMIN con `cmd/create-admin` y una contraseña
// generada en la ejecución (no se versiona), y sus propias solicitudes en una
// fecha única de 2033; al terminar elimina ambos.

const DATABASE_URL = process.env.DATABASE_URL!;
const ACTIVE_ACC = "8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13";
const ACTIVE_TOUR = "a2b4569c-15d3-49c7-b6fa-980c35e0ab12";

const run = randomBytes(4).toString("hex");
const adminEmail = `e2e-admin-${run}@example.com`;
const adminPassword = randomBytes(18).toString("base64url");
const day = new Date(Date.UTC(2033, 0, 1) + (parseInt(run, 16) % 330) * 86_400_000).toISOString().slice(0, 10);
const name = (k: string) => `E2E ${run} ${k}`;
const created: Record<string, string> = {};

async function db<T = Record<string, unknown>>(sql: string, params: unknown[] = []): Promise<T[]> {
  const c = new Client({ connectionString: DATABASE_URL });
  await c.connect();
  try {
    return (await c.query(sql, params)).rows as T[];
  } finally {
    await c.end();
  }
}

const statusOf = async (id: string) => (await db<{ status: string }>("SELECT status FROM booking_requests WHERE id = $1", [id]))[0]?.status;

test.describe.configure({ mode: "serial" });

test.beforeAll(async ({ request }) => {
  execFileSync("go", ["run", "./cmd/create-admin"], {
    cwd: path.resolve(__dirname, "../../backend"),
    env: { ...process.env, ADMIN_EMAIL: adminEmail, ADMIN_NAME: "Admin E2E", ADMIN_PASSWORD: adminPassword },
    stdio: "pipe",
  });
  const end = new Date(Date.parse(day) + 2 * 86_400_000).toISOString().slice(0, 10);
  for (const k of ["A", "B", "C"]) {
    const body =
      k === "B"
        ? { tour_id: ACTIVE_TOUR, contact_name: name(k), contact_email: `e2e-${run}@example.com`, start_date: day, people_count: 3 }
        : { accommodation_id: ACTIVE_ACC, contact_name: name(k), contact_email: `e2e-${run}@example.com`, contact_phone: "+58 251 555 0000", start_date: day, end_date: end, people_count: 2, observations: "Llegada después de las 20:00" };
    const res = await request.post("/api/v1/booking-requests", { data: body });
    expect(res.status()).toBe(201);
    created[k] = (await res.json()).id;
  }
});

test.afterAll(async () => {
  const ids = Object.values(created);
  if (ids.length) await db("DELETE FROM booking_requests WHERE id = ANY($1::uuid[])", [ids]);
  await db("DELETE FROM users WHERE email = $1", [adminEmail]);
});

const inbox = (extra = "") => `/admin/solicitudes?from=${day}&to=${day}${extra}`;
const card = (page: Page, k: string) => page.getByRole("article", { name: name(k) });

async function login(page: Page) {
  await page.goto("/admin/login");
  await page.getByLabel("Correo electrónico").fill(adminEmail);
  await page.getByLabel("Contraseña").fill(adminPassword);
  await page.getByLabel("Contraseña").press("Enter");
  await expect(page).toHaveURL(/\/admin\/solicitudes$/);
}

test("E2E-ADM01: sin sesión, la bandeja redirige al login y la API no entrega datos", async ({ page, request }) => {
  await page.goto("/admin/solicitudes");
  await expect(page).toHaveURL(/\/admin\/login$/);
  await expect(page.getByRole("heading", { name: "Inicia sesión" })).toBeVisible();

  const list = await request.get("/api/v1/booking-requests");
  expect(list.status()).toBe(401);
  expect(await list.text()).not.toContain(`e2e-${run}@example.com`);
  const patch = await request.patch(`/api/v1/booking-requests/${created.A}/status`, { data: { status: "CONFIRMED" } });
  expect(patch.status()).toBe(401);
  expect(await statusOf(created.A)).toBe("PENDING");
});

test("E2E-ADM02: credenciales incorrectas muestran el error genérico", async ({ page }) => {
  await page.goto("/admin/login");
  await page.getByLabel("Correo electrónico").fill(adminEmail);
  await page.getByLabel("Contraseña").fill("no-es-la-contraseña");
  await page.getByRole("button", { name: "Iniciar sesión" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toHaveText("Correo o contraseña incorrectos.");
  await expect(page).toHaveURL(/\/admin\/login$/);
  expect((await page.context().cookies()).some((c) => c.name === "db_admin_session")).toBe(false);
});

test("E2E-ADM03 y ADM05: confirma una solicitud, persiste y la cookie es HttpOnly", async ({ page }) => {
  await login(page);

  const session = (await page.context().cookies()).find((c) => c.name === "db_admin_session");
  expect(session?.httpOnly).toBe(true);
  expect(session?.sameSite).toBe("Strict");
  expect(await page.evaluate(() => document.cookie)).not.toContain("db_admin_session");
  expect(page.url()).not.toContain(session!.value);

  await page.goto(inbox());
  await expect(page.getByRole("heading", { name: "Pendientes de respuesta" })).toBeVisible();
  const a = card(page, "A");
  await expect(a.getByText("Pendiente")).toBeVisible();
  await a.getByText("Contacto y observaciones").click();
  await expect(a.getByText("Llegada después de las 20:00")).toBeVisible();
  await a.getByRole("button", { name: /^Confirmar/ }).click();

  await expect(page.getByRole("main").getByRole("status").filter({ hasText: "confirmada" })).toBeVisible();
  await expect(card(page, "A")).toHaveCount(0); // ya no está entre las pendientes
  expect(await statusOf(created.A)).toBe("CONFIRMED");

  await page.getByLabel("Estado").selectOption("CONFIRMED");
  await page.getByRole("button", { name: "Aplicar filtros" }).click();
  await expect(page).toHaveURL(/status=CONFIRMED/);
  await expect(card(page, "A").getByText("Confirmada")).toBeVisible();
  await expect(card(page, "A").getByRole("button")).toHaveCount(0);
});

test("E2E-ADM04: conflicto 409 visible, rechazo persistido y cierre de sesión", async ({ page }) => {
  await login(page);
  await page.goto(inbox());
  await expect(card(page, "B")).toBeVisible();

  // Otro administrador la resuelve mientras esta pantalla sigue abierta.
  await db("UPDATE booking_requests SET status = 'CONFIRMED' WHERE id = $1", [created.B]);
  await card(page, "B").getByRole("button", { name: /^Rechazar/ }).click();
  const alert = page.getByRole("main").getByRole("alert");
  await expect(alert).toContainText("ya fue resuelta");
  await expect(alert).toContainText("Confirmada");
  expect(await statusOf(created.B)).toBe("CONFIRMED");

  await card(page, "C").getByRole("button", { name: /^Rechazar/ }).click();
  await expect(page.getByRole("main").getByRole("status").filter({ hasText: "rechazada" })).toBeVisible();
  expect(await statusOf(created.C)).toBe("REJECTED");

  await page.getByRole("button", { name: "Cerrar sesión" }).click();
  await expect(page).toHaveURL(/\/admin\/login\?salida=1$/);
  await expect(page.getByText("Sesión cerrada.")).toBeVisible();
  expect((await page.context().cookies()).some((c) => c.name === "db_admin_session")).toBe(false);
  await page.goto("/admin/solicitudes");
  await expect(page).toHaveURL(/\/admin\/login$/);
});

test("una cookie de sesión inválida se borra y vuelve al login", async ({ page, baseURL }) => {
  await page.context().addCookies([{ name: "db_admin_session", value: "token-falso", url: baseURL! }]);
  await page.goto("/admin/solicitudes");
  await expect(page).toHaveURL(/\/admin\/login\?motivo=expirada$/);
  await expect(page.getByText("Tu sesión terminó.")).toBeVisible();
  expect((await page.context().cookies()).some((c) => c.name === "db_admin_session")).toBe(false);
});
