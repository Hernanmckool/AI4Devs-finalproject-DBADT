import type { NextConfig } from "next";

// D-E2-03: el navegador llama a /api/v1/* en el mismo origen y Next.js lo
// reenvía a la API Go. Así no se expone otro origen ni se configura CORS.
const apiUrl = process.env.API_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  async rewrites() {
    return [{ source: "/api/v1/:path*", destination: `${apiUrl}/api/v1/:path*` }];
  },
};

export default nextConfig;
