import Link from "next/link";
import styles from "./Pagination.module.css";

type Props = {
  page: number;
  totalPages: number;
  hrefFor: (page: number) => string;
};

/** Páginas visibles: primera, última y las vecinas de la actual; null = salto. */
function pageWindow(page: number, total: number): (number | null)[] {
  const out: (number | null)[] = [];
  for (let n = 1; n <= total; n++) {
    if (n === 1 || n === total || Math.abs(n - page) <= 1) out.push(n);
    else if (out[out.length - 1] !== null) out.push(null);
  }
  return out;
}

export default function Pagination({ page, totalPages, hrefFor }: Props) {
  if (totalPages <= 1) return null;
  return (
    <nav aria-label="Paginación" className={styles.nav}>
      <p className={styles.status}>
        Página {page} de {totalPages}
      </p>
      <ul className={styles.list}>
        {page > 1 && (
          <li>
            <Link href={hrefFor(page - 1)} className={styles.step}>
              Anterior
            </Link>
          </li>
        )}
        {pageWindow(page, totalPages).map((n, i) =>
          n === null ? (
            <li key={`gap-${i}`} aria-hidden="true" className={styles.gap}>
              …
            </li>
          ) : n === page ? (
            <li key={n}>
              <span className="sr-only">Página actual, </span>
              <span aria-current="page" className={`${styles.number} ${styles.current}`}>
                {n}
              </span>
            </li>
          ) : (
            <li key={n}>
              <Link href={hrefFor(n)} className={styles.number} aria-label={`Página ${n}`}>
                {n}
              </Link>
            </li>
          ),
        )}
        {page < totalPages && (
          <li>
            <Link href={hrefFor(page + 1)} className={styles.step}>
              Siguiente
            </Link>
          </li>
        )}
      </ul>
    </nav>
  );
}
