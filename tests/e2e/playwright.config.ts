import { defineConfig, devices } from "@playwright/test";

// Recorrido real: requiere PostgreSQL (make db-up db-migrate db-seed),
// la API (make api) y el frontend (make web o npm start) en marcha.
export default defineConfig({
  testDir: ".",
  timeout: 30_000,
  retries: 0,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL: process.env.WEB_URL ?? "http://localhost:3000",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});
