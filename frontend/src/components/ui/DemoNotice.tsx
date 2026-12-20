// Aviso del despliegue público de demostración (deploy/vercel-demo). Solo se muestra
// con PUBLIC_DEMO_NOTICE=1; en una instalación local no aparece.
import styles from "./DemoNotice.module.css";

export default function DemoNotice() {
  if (process.env.PUBLIC_DEMO_NOTICE !== "1") return null;
  return (
    <aside className={styles.notice} aria-label="Aviso de demostración">
      <strong>Demo académica.</strong> No escribas datos personales reales: usa nombres y correos de prueba (por
      ejemplo, <code>visitante@example.com</code>). Los alojamientos reservables son ficticios y la base se reinicia
      periódicamente.
    </aside>
  );
}
