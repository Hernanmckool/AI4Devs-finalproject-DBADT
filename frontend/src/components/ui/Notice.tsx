import styles from "./Notice.module.css";

type Props = {
  tone: "error" | "info";
  title: string;
  children?: React.ReactNode;
  action?: React.ReactNode;
};

// Aviso accesible: los errores se anuncian de inmediato (role="alert").
export default function Notice({ tone, title, children, action }: Props) {
  return (
    <div role={tone === "error" ? "alert" : "status"} className={`${styles.notice} ${styles[tone]}`}>
      <p className={styles.title}>{title}</p>
      {children && <div className={styles.body}>{children}</div>}
      {action && <div className={styles.action}>{action}</div>}
    </div>
  );
}
