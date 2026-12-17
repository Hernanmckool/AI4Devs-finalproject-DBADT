import styles from "../admin.module.css";

export default function Loading() {
  return (
    <div aria-busy="true" aria-live="polite" className={styles.loading}>
      <span className="sr-only">Cargando solicitudes…</span>
      {[0, 1, 2].map((i) => (
        <div key={i} className={styles.skeleton} aria-hidden="true" />
      ))}
    </div>
  );
}
