import { defineConfig, devices } from "@playwright/test";

// Recorrido real: requiere PostgreSQL (make db-up db-migrate db-seed),
// la API (make api) y el frontend (make web-prod) en marcha.
//
// Sin valores por defecto: la URL sale de WEB_URL o de WEB_PORT (ver .env.example).
// Un puerto supuesto podría ser el frontend de otro proyecto. Antes de ejecutar
// ningún test, global-setup.ts comprueba que el frontend y la base son los de
// este proyecto.
const baseURL = process.env.WEB_URL?.trim() || (process.env.WEB_PORT?.trim() && `http://localhost:${process.env.WEB_PORT.trim()}`);
if (!baseURL) {
  throw new Error(
    "Define WEB_URL o WEB_PORT (ver .env.example). Lo más simple: `make test-e2e`, que carga .env.",
  );
}

export default defineConfig({
  testDir: ".",
  timeout: 30_000,
  retries: 0,
  reporter: [["list"], ["html", { open: "never" }]],
  globalSetup: "./global-setup.ts",
  use: {
    baseURL,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});
