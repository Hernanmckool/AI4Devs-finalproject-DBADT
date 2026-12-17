import Notice from "@/components/ui/Notice";
import LoginForm from "./LoginForm";
import styles from "../admin.module.css";

type Props = { searchParams: Promise<Record<string, string | string[] | undefined>> };

export default async function AdminLoginPage({ searchParams }: Props) {
  const sp = await searchParams;
  return (
    <section className={styles.loginWrap} aria-labelledby="login-title">
      <div className={styles.loginCard}>
        <p className={styles.eyebrow}>Administración</p>
        <h1 id="login-title" className={styles.loginTitle}>
          Inicia sesión
        </h1>
        <p className={styles.muted}>Acceso exclusivo para el equipo que gestiona las solicitudes de reserva.</p>
        {sp.motivo === "expirada" && (
          <Notice tone="info" title="Tu sesión terminó.">
            Vuelve a iniciar sesión para continuar.
          </Notice>
        )}
        {sp.salida === "1" && <Notice tone="info" title="Sesión cerrada." />}
        <LoginForm />
      </div>
    </section>
  );
}
