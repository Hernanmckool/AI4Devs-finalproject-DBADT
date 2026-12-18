import Link from "next/link";
import styles from "./SiteFooter.module.css";

// Pie (SPEC-EF-03 §3): el acceso a Administración vive aquí, fuera de la navegación principal.
export default function SiteFooter() {
  return (
    <footer className={styles.footer}>
      <div className={styles.inner}>
        <div className={styles.brandBlock}>
          <p className={styles.brand}>
            Descubre <span>Barquisimeto</span>
          </p>
          <p className={styles.note}>
            Agencia digital de turismo de la Ciudad de los Crepúsculos. Las solicitudes de reserva no confirman
            disponibilidad ni generan pagos: la agencia las revisa una a una.
          </p>
        </div>
        <nav aria-label="Pie de página">
          <ul className={styles.links}>
            <li>
              <Link href="/atractivos">Atractivos</Link>
            </li>
            <li>
              <Link href="/alojamientos">Alojamientos</Link>
            </li>
            <li>
              <Link href="/admin/login">Administración</Link>
            </li>
          </ul>
        </nav>
        <p className={styles.small}>
          Fotografías auténticas con el crédito de su autor y su licencia en cada imagen. Los alojamientos marcados
          como «Demostración» y el tour son ficticios; el directorio enlaza a establecimientos reales verificados en su
          sitio oficial. Proyecto académico del Máster AI4Devs.
        </p>
      </div>
    </footer>
  );
}
