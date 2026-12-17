import styles from "./PhotoPlaceholder.module.css";

// Estado visual alternativo cuando no hay foto con licencia adecuada (D-EF-07):
// un panel tipográfico, nunca una imagen de relleno.
export default function PhotoPlaceholder({ name, ratio }: { name: string; ratio: string }) {
  return (
    <div className={styles.placeholder} style={{ aspectRatio: ratio }}>
      <span className={styles.name} aria-hidden="true">
        {name}
      </span>
      <span className={styles.note}>Sin fotografía disponible</span>
    </div>
  );
}
