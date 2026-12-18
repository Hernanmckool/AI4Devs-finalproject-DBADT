// Recorrido de verificación y capturas de la versión integrada (no es una prueba). Uso,
// con .env cargado y los servicios en marcha:
//   node capture-integracion.mjs ../../docs/delivery/evidence/integracion
// Inicia sesión con ADMIN_EMAIL y ADMIN_PASSWORD de .env; no imprime credenciales.
import { chromium } from "@playwright/test";

const base = process.env.WEB_URL ?? `http://localhost:${process.env.WEB_PORT}`;
const out = process.argv[2];
const log = (...a) => console.log(...a);
const browser = await chromium.launch();

// 1. Home: fotogramas del titular mientras anima y estado final.
{
  const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
  await page.goto(base + "/");
  for (const ms of [0, 300, 1500]) {
    if (ms) await page.waitForTimeout(ms === 300 ? 300 : 1200);
    await page.screenshot({ path: `${out}/home-${String(ms).padStart(4, "0")}ms.png` });
  }
  const running = await page.evaluate(() => document.getAnimations().length);
  await page.mouse.wheel(0, 700);
  await page.waitForTimeout(400);
  const overlay = await page.getByRole("banner").getAttribute("data-overlay");
  log(`home: animaciones activas al cargar=${running}; cabecera tras scroll data-overlay=${overlay}`);
  await page.close();
}

// 2. Páginas completas en escritorio y móvil (tras recorrerlas, para que los revelados terminen).
// Atractivos ya tiene sus capturas en docs/delivery/evidence/motion/.
const pages = [
  ["home", "/"],
  ["alojamientos", "/alojamientos"],
];
for (const [vpName, viewport] of [["escritorio", { width: 1280, height: 900 }], ["movil", { width: 390, height: 844 }]]) {
  for (const [name, path] of pages) {
    const page = await browser.newPage({ viewport });
    await page.goto(base + path, { waitUntil: "networkidle" });
    for (let i = 0; i < 30; i++) {
      await page.mouse.wheel(0, 400);
      await page.waitForTimeout(40);
    }
    await page.waitForTimeout(1600);
    await page.evaluate(() => window.scrollTo(0, 0));
    await page.waitForTimeout(300);
    await page.screenshot({ path: `${out}/${vpName}-${name}.png`, fullPage: true });
    await page.close();
  }
}

// 3. Catálogo: búsqueda.
{
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  await page.goto(base + "/atractivos?q=obelisco", { waitUntil: "networkidle" });
  const names = await page.getByRole("list", { name: "Atractivos" }).locator(":scope > li").getByRole("heading", { level: 2 }).allTextContents();
  log(`atractivos?q=obelisco: ${names.length} resultado(s) [${names.join(", ")}]`);
  await page.close();
}

// 4. Alojamientos: reales y demo.
{
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  await page.goto(base + "/alojamientos", { waitUntil: "networkidle" });
  const dir = page.getByRole("list", { name: "Directorio de alojamientos verificados" }).getByRole("listitem");
  const bookable = page.getByRole("list", { name: "Alojamientos disponibles" }).getByRole("listitem");
  log(`alojamientos: directorio=${await dir.count()} [${(await dir.getByRole("heading").allTextContents()).join(", ")}]`);
  log(`  botones de reserva en el directorio=${await dir.getByRole("link", { name: /Solicitar reserva/ }).count()}`);
  log(`  con solicitud=${await bookable.count()}; etiquetas Demostración=${await bookable.getByText("Demostración").count()}`);
  await page.close();
}

// 5. Reserva demo por el formulario.
let reference = "";
{
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  await page.goto(base + "/alojamientos", { waitUntil: "networkidle" });
  await page.getByRole("link", { name: "Solicitar reserva en Posada Cardenalito Demo" }).click();
  await page.getByLabel(/Nombre/).fill("Visitante Verificación");
  await page.getByLabel(/Correo/).fill("verificacion@example.com");
  await page.getByLabel(/entrada/i).fill("2033-07-10");
  await page.getByLabel(/salida/i).fill("2033-07-12");
  await page.getByLabel(/personas/i).fill("2");
  await page.getByRole("button", { name: /Enviar solicitud/ }).click();
  await page.getByRole("heading", { name: /Solicitud recibida/ }).waitFor();
  const text = await page.locator("main").innerText();
  reference = (text.match(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/) ?? [""])[0];
  log(`reserva demo: referencia=${reference}; PENDING visible=${text.includes("PENDING")}`);
  await page.screenshot({ path: `${out}/escritorio-reserva-demo.png`, fullPage: true });
  await page.close();
}

// 6. Panel ADMIN: login, la solicitud aparece en pendientes, confirmar, cerrar sesión.
{
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  await page.goto(base + "/admin/login");
  await page.getByLabel(/Correo/).fill(process.env.ADMIN_EMAIL);
  await page.getByLabel(/Contraseña/).fill(process.env.ADMIN_PASSWORD);
  await page.getByRole("button", { name: /Entrar|Iniciar/ }).click();
  await page.waitForURL(/\/admin\/solicitudes/);
  const card = page.getByRole("listitem").filter({ hasText: reference.slice(0, 8) });
  await card.first().waitFor();
  log(`admin: bandeja abierta; solicitud nueva visible=${await card.first().isVisible()}`);
  await page.screenshot({ path: `${out}/escritorio-admin-bandeja.png` });
  await card.getByRole("button", { name: /^Confirmar/ }).click();
  await page.getByRole("main").getByRole("status").filter({ hasText: "confirmada" }).waitFor();
  log("admin: solicitud confirmada");
  await page.getByRole("button", { name: /Cerrar sesión/ }).click();
  await page.waitForURL(/\/admin\/login/);
  await page.goto(base + "/admin/solicitudes");
  log(`admin: tras cerrar sesión /admin/solicitudes → ${new URL(page.url()).pathname}`);
  await page.close();
}

await browser.close();
log("capturas en", out);
