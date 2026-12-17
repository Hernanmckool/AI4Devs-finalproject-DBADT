"use client";

import Notice from "@/components/ui/Notice";
import buttons from "@/components/ui/Button.module.css";

// Error no previsto al cargar la bandeja (API caída o 500): mensaje sin detalles internos.
export default function AdminBookingsError({ retry }: { error: unknown; retry: () => void }) {
  return (
    <Notice
      tone="error"
      title="No se pudieron cargar las solicitudes."
      action={
        <button type="button" onClick={() => retry()} className={`${buttons.button} ${buttons.secondary}`}>
          Reintentar
        </button>
      }
    >
      Comprueba la conexión con el servidor e inténtalo de nuevo.
    </Notice>
  );
}
