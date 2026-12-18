import Link from "next/link";
import HeaderFrame from "./HeaderFrame";
import NavLinks from "./NavLinks";
import styles from "./SiteHeader.module.css";

export default function SiteHeader() {
  return (
    <HeaderFrame>
      <a className={styles.skip} href="#contenido">
        Saltar al contenido
      </a>
      <div className={styles.inner}>
        <Link href="/" className={styles.brand}>
          Descubre <span>Barquisimeto</span>
        </Link>
        <NavLinks />
      </div>
    </HeaderFrame>
  );
}
