import Link from "next/link";
import type { Category } from "@/types/api";
import { catalogHref, type CatalogFilters } from "@/lib/catalog";
import styles from "./CategoryChips.module.css";

type Props = { categories: Category[]; filters: CatalogFilters };

// Filtro por categoría con enlaces: cada vista tiene su URL (SPEC-EF-01 §7).
export default function CategoryChips({ categories, filters }: Props) {
  const options = [{ name: "Todas", slug: "" }, ...categories];
  return (
    <nav aria-label="Categorías" className={styles.wrap}>
      <p className={styles.label} aria-hidden="true">
        Categorías
      </p>
      <ul className={styles.list}>
        {options.map((c) => (
          <li key={c.slug || "todas"}>
            <Link
              href={catalogHref({ q: filters.q, category: c.slug, limit: filters.limit })}
              aria-current={filters.category === c.slug ? "page" : undefined}
              className={styles.chip}
              scroll={false}
            >
              {c.name}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
