import { STATUS_LABEL } from "@/lib/adminFilters";
import styles from "./admin-ui.module.css";

const ICON: Record<string, string> = { PENDING: "●", CONFIRMED: "✓", REJECTED: "✕" };

// El estado se lee como texto y con un símbolo distinto, no solo por el color.
export default function StatusBadge({ status }: { status: string }) {
  return (
    <span className={`${styles.badge} ${styles[`badge${status}`] ?? ""}`}>
      <span aria-hidden="true" className={styles.badgeIcon}>
        {ICON[status] ?? "?"}
      </span>
      {STATUS_LABEL[status] ?? status}
    </span>
  );
}
