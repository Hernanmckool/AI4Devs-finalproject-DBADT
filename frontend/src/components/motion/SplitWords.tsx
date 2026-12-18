import { Fragment } from "react";
import styles from "./SplitWords.module.css";

type Props = {
  text: string;
  /** Palabras (por índice) que reciben la clase de acento. */
  accent?: number[];
  accentClassName?: string;
  /** Retraso inicial en ms. */
  delay?: number;
};

// Titular que entra palabra a palabra desde una máscara. Es CSS puro: empieza con
// la primera pintura, sin esperar a la hidratación, y se anula con movimiento
// reducido (globals.css). Las palabras siguen siendo texto normal para lectores de
// pantalla y buscadores; los espacios quedan fuera de las máscaras para no perderse.
export default function SplitWords({ text, accent = [], accentClassName, delay = 0 }: Props) {
  const words = text.split(" ");
  return (
    <>
      {words.map((w, i) => (
        <Fragment key={i}>
          <span className={styles.mask}>
            <span
              className={accent.includes(i) && accentClassName ? `${styles.word} ${accentClassName}` : styles.word}
              style={{ animationDelay: `${delay + i * 70}ms` }}
            >
              {w}
            </span>
          </span>
          {i < words.length - 1 ? " " : null}
        </Fragment>
      ))}
    </>
  );
}
