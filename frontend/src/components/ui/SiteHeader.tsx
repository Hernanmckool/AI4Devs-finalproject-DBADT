import Link from "next/link";
import NavLinks from "./NavLinks";
import styles from "./SiteHeader.module.css";

export default function SiteHeader() {
  return (
    <header className={styles.header}>
      <a className={styles.skip} href="#contenido">
        Saltar al contenido
      </a>
      <div className={styles.inner}>
        <Link href="/" className={styles.brand}>
          Descubre <span>Barquisimeto</span>
        </Link>
        <NavLinks />
      </div>
    </header>
  );
}
