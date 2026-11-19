import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "Descubre Barquisimeto",
  description: "Solicita una reserva de alojamiento en Barquisimeto.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="es">
      <body>
        <header className="site-header">
          <Link href="/" className="brand">
            Descubre Barquisimeto
          </Link>
        </header>
        <main className="container">{children}</main>
      </body>
    </html>
  );
}
