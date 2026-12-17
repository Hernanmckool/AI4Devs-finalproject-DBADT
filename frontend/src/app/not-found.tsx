import ButtonLink from "@/components/ui/ButtonLink";
import EmptyState from "@/components/ui/EmptyState";

export default function NotFound() {
  return (
    <div style={{ maxWidth: "var(--container)", margin: "0 auto", padding: "var(--space-10) var(--gutter)" }}>
      <EmptyState title="No encontramos esta página." action={<ButtonLink href="/">Volver al inicio</ButtonLink>}>
        Puede que el enlace sea antiguo o que el alojamiento ya no admita solicitudes.
      </EmptyState>
    </div>
  );
}
