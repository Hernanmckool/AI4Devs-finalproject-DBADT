"use client";

import Link from "next/link";
import Notice from "@/components/ui/Notice";
import buttonStyles from "@/components/ui/Button.module.css";
import styles from "./page.module.css";

// Red de seguridad para errores no previstos: mensaje sin detalles técnicos.
export default function AttractionsError({ retry }: { error: unknown; retry: () => void }) {
  return (
    <div className={`${styles.page} ${styles.fatal}`}>
      <Notice
        tone="error"
        title="No pudimos cargar los atractivos en este momento."
        action={
          <div className={styles.fatalActions}>
            <button type="button" onClick={() => retry()} className={`${buttonStyles.button} ${buttonStyles.primary}`}>
              Reintentar
            </button>
            <Link href="/atractivos">Volver al catálogo</Link>
          </div>
        }
      >
        <p>Comprueba tu conexión o vuelve a intentarlo en unos minutos.</p>
      </Notice>
    </div>
  );
}
