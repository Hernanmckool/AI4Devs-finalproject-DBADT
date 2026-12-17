import type { Metadata } from "next";
import styles from "./admin.module.css";

// El panel no se indexa ni aparece en la navegación pública (SPEC-EF-02 §5).
export const metadata: Metadata = {
  title: "Administración · Descubre Barquisimeto",
  robots: { index: false, follow: false },
};

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  return <div className={styles.shell}>{children}</div>;
}
