import Link from "next/link";
import styles from "./Button.module.css";

type Props = {
  href: string;
  variant?: "primary" | "secondary" | "light";
  /** Flecha que avanza al pasar el cursor; oculta para lectores de pantalla. */
  arrow?: boolean;
  children: React.ReactNode;
};

export default function ButtonLink({ href, variant = "primary", arrow = false, children }: Props) {
  return (
    <Link href={href} className={`${styles.button} ${styles[variant]}`}>
      {children}
      {arrow && (
        <span className={styles.arrow} aria-hidden="true">
          →
        </span>
      )}
    </Link>
  );
}
