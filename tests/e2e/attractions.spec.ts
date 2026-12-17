import { expect, test, type APIRequestContext, type Locator, type Page } from "@playwright/test";

// SPEC-EF-01 §7–§8 (HU-001): catálogo de atractivos contra el sistema real.
// Lo esperado se obtiene de la propia API, para no fijar el contenido del seed en la prueba.

type Image = { image_url: string; author: string | null; license: string | null; source_url: string | null };
type Attraction = { id: string; name: string; location: string; categories: { name: string; slug: string }[]; images: Image[] };
type Listing = { data: Attraction[]; pagination: { page: number; limit: number; total: number; total_pages: number } };

async function api(request: APIRequestContext, query = ""): Promise<Listing> {
  const res = await request.get(`/api/v1/attractions${query}`);
  expect(res.ok()).toBeTruthy();
  return res.json();
}

function results(page: Page): Locator {
  return page.getByRole("list", { name: "Atractivos" }).locator(":scope > li");
}

async function shownNames(page: Page): Promise<string[]> {
  return results(page).getByRole("heading", { level: 2 }).allInnerTexts();
}

// Tras navegar en el cliente, la URL cambia antes de que lleguen los resultados:
// la aserción reintenta hasta que la lista muestra exactamente estos nombres.
async function expectNames(page: Page, names: string[]): Promise<void> {
  await expect(results(page).getByRole("heading", { level: 2 })).toHaveText(names);
}

test.describe("Catálogo de atractivos", () => {
  // E2E-A01 (EF1-AC01, EF1-AC06, EF1-AC12)
  test("muestra los atractivos reales con foto y crédito, o el panel sin foto", async ({ page, request }) => {
    const expected = await api(request, "?limit=100");
    await page.goto("/atractivos");

    await expect(page.getByRole("heading", { level: 1, name: "Atractivos de Barquisimeto" })).toBeVisible();
    await expect(page.getByText(`${expected.pagination.total} atractivos`)).toBeVisible();
    await expectNames(page, expected.data.map((a) => a.name));

    for (const a of expected.data) {
      const item = results(page).filter({ has: page.getByRole("heading", { level: 2, name: a.name, exact: true }) });
      await expect(item.getByText(a.location, { exact: true })).toBeVisible();
      const photo = a.images[0];
      if (!photo) {
        await expect(item.getByRole("img")).toHaveCount(0);
        await expect(item.getByText("Sin fotografía disponible")).toBeVisible();
        continue;
      }
      await expect(item.getByRole("img", { name: a.name, exact: true })).toBeVisible();
      const credit = item.locator("figcaption");
      await expect(credit).toBeVisible();
      await expect(credit).toContainText(photo.author!);
      await expect(credit).toContainText("Adaptada");
      const license = credit.getByRole("link", { name: photo.license!, exact: true });
      await expect(license).toHaveAttribute("href", /^https:\/\/creativecommons\.org\/licenses\//);
      await expect(credit.getByRole("link", { name: /^Ver original/ })).toHaveAttribute("href", photo.source_url!);
    }
  });

  // E2E-A02 (EF1-AC04)
  test("filtra por categoría desde los enlaces y la URL lo refleja", async ({ page, request }) => {
    const expected = await api(request, "?category=historico&limit=100");
    await page.goto("/atractivos");
    const categories = page.getByRole("navigation", { name: "Categorías" });

    await categories.getByRole("link", { name: "Histórico" }).click();
    await expect(page).toHaveURL(/[?&]category=historico\b/);
    await expect(categories.getByRole("link", { name: "Histórico" })).toHaveAttribute("aria-current", "page");
    await expectNames(page, expected.data.map((a) => a.name));

    await categories.getByRole("link", { name: "Todas" }).click();
    await expect(page).not.toHaveURL(/category=/);
    await expect(categories.getByRole("link", { name: "Todas" })).toHaveAttribute("aria-current", "page");
  });

  // E2E-A03 (EF1-AC03, EF1-AC05, EF1-AC08)
  test("busca por nombre, conserva la categoría y muestra el estado vacío", async ({ page }) => {
    await page.goto("/atractivos?category=historico");
    const search = page.getByLabel("Buscar por nombre");

    await search.fill("obelisco");
    await page.getByRole("button", { name: "Buscar" }).click();
    await expect(page).toHaveURL(/q=obelisco/);
    await expect(page).toHaveURL(/category=historico/);
    await expectNames(page, ["Obelisco de Barquisimeto"]);
    await expect(search).toHaveValue("obelisco");

    await search.fill("zzz sin coincidencias");
    await page.getByRole("button", { name: "Buscar" }).click();
    await expect(page.getByText("No encontramos atractivos que coincidan con tu búsqueda")).toBeVisible();
    await page.getByRole("link", { name: "Limpiar filtros" }).click();
    await expect(page).toHaveURL(/\/atractivos$/);
    await expect(results(page).first()).toBeVisible();
  });

  // E2E-A04 (EF1-AC07, EF1-AC08)
  test("pagina con limit pequeño sin repetir ni omitir atractivos", async ({ page, request }) => {
    const all = await api(request, "?limit=100");
    const pages = Math.ceil(all.pagination.total / 4);
    await page.goto("/atractivos?limit=4");
    const nav = page.getByRole("navigation", { name: "Paginación" });

    const seen: string[] = [];
    for (let n = 1; n <= pages; n++) {
      await expect(nav.getByText(`Página ${n} de ${pages}`)).toBeVisible();
      await expect(nav.locator('[aria-current="page"]')).toHaveText(String(n));
      seen.push(...(await shownNames(page)));
      if (n < pages) {
        await nav.getByRole("link", { name: "Siguiente" }).click();
        await expect(page).toHaveURL(new RegExp(`page=${n + 1}`));
        await expect(page).toHaveURL(/limit=4/);
      }
    }
    expect(seen).toEqual(all.data.map((a) => a.name));
    await expect(nav.getByRole("link", { name: "Siguiente" })).toHaveCount(0);

    await page.goto("/atractivos?limit=4&page=99");
    await expect(page.getByText("No hay atractivos en esta página")).toBeVisible();
    await page.getByRole("link", { name: "Ir a la primera página" }).click();
    await expect(results(page)).toHaveCount(4);
  });

  // E2E-A06 (EF1-AC09 en la UI)
  test("una URL manipulada ofrece volver al catálogo", async ({ page }) => {
    await page.goto("/atractivos?page=0");
    await expect(page.getByRole("main").getByRole("alert")).toContainText("Los filtros de la dirección no son válidos");
    await page.getByRole("link", { name: "Volver al catálogo" }).click();
    await expect(results(page).first()).toBeVisible();
  });

  // E2E-A07 (EF3-AC04, EF3-AC06)
  for (const width of [360, 768, 1280]) {
    test(`sin scroll horizontal y con créditos visibles a ${width} px`, async ({ page }, testInfo) => {
      await page.setViewportSize({ width, height: 900 });
      await page.goto("/atractivos?limit=100");
      await expect(results(page).first()).toBeVisible();

      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(overflow).toBe(0);

      const figures = results(page).locator("figure:has(img)");
      const count = await figures.count();
      expect(count).toBeGreaterThan(0);
      for (let i = 0; i < count; i++) {
        const caption = figures.nth(i).locator("figcaption");
        await caption.scrollIntoViewIfNeeded();
        await expect(caption).toBeVisible();
        const box = await caption.boundingBox();
        expect(box!.x).toBeGreaterThanOrEqual(0);
        expect(box!.x + box!.width).toBeLessThanOrEqual(width);
      }
      await page.evaluate(() => window.scrollTo(0, 0));
      await page.screenshot({ path: testInfo.outputPath(`atractivos-${width}.png`), fullPage: true });
    });
  }

  // E2E-A08 (EF3-AC02, EF3-AC05)
  test("se usa con teclado y respeta prefers-reduced-motion", async ({ page }) => {
    await page.goto("/atractivos");
    // Con la página aún en carga no hay nada enfocable en <main>: se espera al contenido.
    await expect(results(page).first()).toBeVisible();
    await page.keyboard.press("Tab");
    const skip = page.getByRole("link", { name: "Saltar al contenido" });
    await expect(skip).toBeFocused();
    await page.keyboard.press("Enter");
    await page.keyboard.press("Tab");
    await expect(page.getByLabel("Buscar por nombre")).toBeFocused();

    const animation = (p: Page) => results(p).first().evaluate((el) => getComputedStyle(el).animationName);
    expect(await animation(page)).not.toBe("none");
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.reload();
    expect(await animation(page)).toBe("none");
  });
});

// E2E-A05 (EF1-AC11): segunda instancia de Next.js con la API inaccesible (ver README de tests/e2e).
test.describe("Catálogo con la API caída", () => {
  const url = process.env.E2E_API_DOWN_URL;
  test.skip(!url, "Requiere E2E_API_DOWN_URL: instancia de Next.js con API_URL a un puerto cerrado");

  test("muestra un error comprensible y permite reintentar", async ({ page }) => {
    await page.goto(`${url}/atractivos?category=historico`);
    const alert = page.getByRole("main").getByRole("alert");
    await expect(alert).toContainText("No pudimos cargar los atractivos en este momento");
    await expect(alert).not.toContainText(/ECONNREFUSED|fetch failed|Error:|500/);
    await expect(page.getByRole("link", { name: "Reintentar" })).toHaveAttribute("href", "/atractivos?category=historico");
  });
});
