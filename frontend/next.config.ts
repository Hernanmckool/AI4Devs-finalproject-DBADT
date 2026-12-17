import type { NextConfig } from "next";

// D-E2-03: el navegador llama a /api/v1/* en el mismo origen y Next.js lo
// reenvía a la API Go. Así no se expone otro origen ni se configura CORS.
//
// API_URL es obligatoria y no tiene valor por defecto: las rewrites se fijan al
// compilar, y un valor supuesto podría apuntar a la API de otro proyecto que use
// el mismo puerto. `make web` y `make web-prod` la cargan desde .env.
const apiUrl = process.env.API_URL?.trim();
if (!apiUrl) {
  throw new Error(
    "API_URL no está definida. Copia .env.example a .env (cp .env.example .env), revisa sus puertos " +
      "y usa `make web-prod` o `make web`. Si ejecutas npm a mano, exporta antes las variables: " +
      "set -a; . ../.env; set +a",
  );
}

const nextConfig: NextConfig = {
  async rewrites() {
    return [{ source: "/api/v1/:path*", destination: `${apiUrl}/api/v1/:path*` }];
  },
};

export default nextConfig;
