import ResultsSkeleton from "./ResultsSkeleton";
import styles from "./page.module.css";

export default function Loading() {
  return (
    <div className={styles.page}>
      <div className={styles.intro} aria-hidden="true">
        <div className={`${styles.block} ${styles.blockTitle}`} />
      </div>
      <ResultsSkeleton />
    </div>
  );
}
