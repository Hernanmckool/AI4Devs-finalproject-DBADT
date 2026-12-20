import type { Metadata } from "next";
import localFont from "next/font/local";
import SiteFooter from "@/components/ui/SiteFooter";
import SiteHeader from "@/components/ui/SiteHeader";
import DemoNotice from "@/components/ui/DemoNotice";
import "./globals.css";

// D-EF-08: fuentes locales (src/fonts/README.md), sin peticiones externas.
const display = localFont({
  src: "../fonts/BricolageGrotesque-latin.woff2",
  variable: "--font-display",
  weight: "200 800",
  display: "swap",
  declarations: [{ prop: "font-stretch", value: "75% 100%" }],
});

const body = localFont({
  src: "../fonts/InterVariable.woff2",
  variable: "--font-body",
  weight: "100 900",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Descubre Barquisimeto · La Ciudad de los Crepúsculos",
  description: "Atractivos turísticos de Barquisimeto con fotografías auténticas y solicitudes de alojamiento sin registro.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="es" className={`${display.variable} ${body.variable}`}>
      <body>
        <DemoNotice />
        <SiteHeader />
        <main id="contenido" tabIndex={-1}>
          {children}
        </main>
        <SiteFooter />
      </body>
    </html>
  );
}
