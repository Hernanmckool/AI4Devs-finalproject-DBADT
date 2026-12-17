import styles from "./page.module.css";

// Esqueleto de la rejilla mientras llegan los resultados (SPEC-EF-01 §7).
export default function ResultsSkeleton() {
  return (
    <div className={styles.skeleton} role="status">
      <span className="sr-only">Cargando atractivos…</span>
      <div className={`${styles.block} ${styles.blockLead}`} aria-hidden="true" />
      <div className={styles.block} aria-hidden="true" />
      <div className={`${styles.block} ${styles.blockNarrow}`} aria-hidden="true" />
    </div>
  );
}
