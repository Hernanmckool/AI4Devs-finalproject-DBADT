"use client";

import { useActionState } from "react";
import { loginAction, type LoginState } from "../actions";
import Notice from "@/components/ui/Notice";
import buttons from "@/components/ui/Button.module.css";
import styles from "../admin.module.css";

export default function LoginForm() {
  const [state, action, pending] = useActionState<LoginState, FormData>(loginAction, {});
  return (
    <form action={action} className={styles.loginForm} noValidate>
      {state.error && <Notice tone="error" title={state.error} />}
      <div className={styles.field}>
        <label htmlFor="email" className={styles.label}>
          Correo electrónico
        </label>
        <input
          id="email"
          name="email"
          type="email"
          autoComplete="username"
          required
          defaultValue={state.email}
          key={state.email ?? ""}
          className={styles.input}
          aria-invalid={state.error ? true : undefined}
        />
      </div>
      <div className={styles.field}>
        <label htmlFor="password" className={styles.label}>
          Contraseña
        </label>
        <input
          id="password"
          name="password"
          type="password"
          autoComplete="current-password"
          required
          className={styles.input}
          aria-invalid={state.error ? true : undefined}
        />
      </div>
      <button type="submit" className={`${buttons.button} ${buttons.primary}`} disabled={pending}>
        {pending ? "Entrando…" : "Iniciar sesión"}
      </button>
    </form>
  );
}
