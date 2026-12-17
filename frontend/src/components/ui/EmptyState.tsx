import styles from "./EmptyState.module.css";

type Props = {
  title: string;
  children?: React.ReactNode;
  action?: React.ReactNode;
};

// Estado vacío: informativo, no un error (SPEC-EF-03 §3).
export default function EmptyState({ title, children, action }: Props) {
  return (
    <div className={styles.empty}>
      <h2 className={styles.title}>{title}</h2>
      {children && <div className={styles.body}>{children}</div>}
      {action && <div className={styles.action}>{action}</div>}
    </div>
  );
}
