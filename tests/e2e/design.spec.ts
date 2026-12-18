import { expect, test } from "@playwright/test";

// SPEC-EF-03 §6 (F2): home editorial, navegación, responsive y movimiento reducido.

test("home: hero con foto auténtica y crédito, búsqueda hacia el catálogo y acceso a alojamientos", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toContainText("La Ciudad de los");
  const hero = page.locator("figure").first();
  await expect(hero.getByRole("img")).toHaveAttribute("alt", /Catedral/);
  await expect(hero.locator("figcaption")).toContainText("Foto:");
  await expect(hero.locator("figcaption").getByRole("link", { name: /CC BY/ })).toBeVisible();

  await expect(page.getByRole("list", { name: "Atractivos destacados" }).getByRole("listitem")).toHaveCount(4);
  // Regresión de F2: sin la pieza destacada, la primera pieza quedaba en una columna de 1/12.
  const firstTile = await page.getByRole("list", { name: "Atractivos destacados" }).getByRole("listitem").first().boundingBox();
  expect(firstTile!.width).toBeGreaterThan(500);
  await page.getByRole("link", { name: "Histórico" }).click();
  await expect(page).toHaveURL(/\/atractivos\?category=historico$/);

  await page.goto("/");
  await page.getByLabel("Buscar por nombre").fill("obelisco");
  await page.getByLabel("Buscar por nombre").press("Enter");
  await expect(page).toHaveURL(/\/atractivos\?q=obelisco/);
  await expect(page.getByRole("list", { name: "Atractivos" }).getByRole("heading", { name: "Obelisco de Barquisimeto" })).toBeVisible();

  await page.goto("/");
  await page.getByRole("link", { name: "Ver alojamientos", exact: true }).click();
  await expect(page).toHaveURL(/\/alojamientos$/);
  await expect(page.getByRole("navigation", { name: "Principal" }).getByRole("link", { name: "Alojamientos" })).toHaveAttribute("aria-current", "page");
});

test("Administración solo se ofrece en el pie", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("navigation", { name: "Principal" }).getByRole("link", { name: "Administración" })).toHaveCount(0);
  await page.getByRole("contentinfo").getByRole("link", { name: "Administración" }).click();
  await expect(page).toHaveURL(/\/admin\/login$/);
});

const pages = ["/", "/atractivos", "/alojamientos", "/alojamientos/8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13/solicitar", "/admin/login"];

for (const width of [360, 768, 1280]) {
  test(`EF3-AC04: sin scroll horizontal a ${width} px en las pantallas públicas`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    for (const path of pages) {
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
      expect(overflow, `${path} a ${width}px`).toBeLessThanOrEqual(0);
    }
  });
}

test.describe("con movimiento reducido", () => {
  test.use({ reducedMotion: "reduce" });
  test("EF3-AC05: el home, el catálogo y los alojamientos no animan", async ({ page }) => {
    for (const path of ["/", "/atractivos", "/alojamientos"]) {
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      // Recorre la página: el parallax y los revelados de Motion se disparan con el scroll.
      await page.evaluate(async () => {
        for (let y = 0; y < document.body.scrollHeight; y += 400) {
          window.scrollTo(0, y);
          await new Promise((r) => setTimeout(r, 30));
        }
      });
      const animated = await page.evaluate(() =>
        [...document.querySelectorAll("*")].filter((el) => {
          const cs = getComputedStyle(el);
          return cs.animationName !== "none" || (cs.transitionDuration !== "0s" && cs.transitionProperty !== "none");
        }).length,
      );
      expect(animated, path).toBe(0);
      // Animaciones de Motion (Web Animations API) y estilos de movimiento en línea.
      const motion = await page.evaluate(() => ({
        running: document.getAnimations().length,
        inline: [...document.querySelectorAll<HTMLElement>("[style]")].filter((el) =>
          /translate|scale|clip-path:\s*inset|opacity/.test(el.getAttribute("style") ?? ""),
        ).length,
      }));
      expect(motion, path).toEqual({ running: 0, inline: 0 });
    }
  });
});

test("un alojamiento inexistente muestra la página 404 del sitio", async ({ page }) => {
  const res = await page.goto("/alojamientos/5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b/solicitar");
  expect(res?.status()).toBe(404);
  await expect(page.getByRole("heading", { name: "No encontramos esta página." })).toBeVisible();
});

// Iteración de movimiento (docs/design/motion.md): nada queda oculto y la cabecera reacciona al scroll.
test("movimiento: la cabecera del home es transparente arriba y sólida al bajar", async ({ page }) => {
  await page.goto("/");
  const header = page.getByRole("banner");
  await expect(header).toHaveAttribute("data-overlay", "true");
  await page.mouse.wheel(0, 600);
  await expect(header).not.toHaveAttribute("data-overlay", "true");
  await page.goto("/atractivos");
  await expect(header).not.toHaveAttribute("data-overlay", "true");
});

test("movimiento: tras recorrer la página no queda contenido oculto ni recortado", async ({ page }) => {
  for (const path of ["/", "/atractivos?limit=100", "/alojamientos"]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    for (let i = 0; i < 40; i++) {
      await page.mouse.wheel(0, 400);
      await page.waitForTimeout(40);
    }
    await page.waitForTimeout(2000); // duración máxima de un revelado (1,4 s) con margen
    const hidden = await page.evaluate(() =>
      [...document.querySelectorAll("main *")].filter((el) => {
        const cs = getComputedStyle(el);
        // Telón cerrado (inset 100 %) u opacidad sin completar.
        return Number(cs.opacity) < 0.99 || /inset\(100%/.test(cs.clipPath);
      }).map((el) => el.outerHTML.slice(0, 80)),
    );
    expect(hidden, path).toEqual([]);
  }
});
