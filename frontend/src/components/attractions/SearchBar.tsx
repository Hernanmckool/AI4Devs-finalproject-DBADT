import Form from "next/form";
import buttonStyles from "@/components/ui/Button.module.css";
import styles from "./SearchBar.module.css";

type Props = { q: string; category: string; limit: string };

// Formulario GET: funciona sin JavaScript y, con él, navega sin recargar (next/form).
// Conserva la categoría y el límite; la búsqueda vuelve a la página 1.
export default function SearchBar({ q, category, limit }: Props) {
  return (
    <Form action="/atractivos" role="search" className={styles.form} scroll={false}>
      <label htmlFor="catalog-q" className={styles.label}>
        Buscar por nombre
      </label>
      <div className={styles.row}>
        <input
          key={q}
          id="catalog-q"
          name="q"
          type="search"
          defaultValue={q}
          maxLength={100}
          placeholder="Obelisco, catedral, parque…"
          autoComplete="off"
          className={styles.input}
        />
        <button type="submit" className={`${buttonStyles.button} ${buttonStyles.primary}`}>
          Buscar
        </button>
      </div>
      {category && <input type="hidden" name="category" value={category} />}
      {limit && <input type="hidden" name="limit" value={limit} />}
    </Form>
  );
}
