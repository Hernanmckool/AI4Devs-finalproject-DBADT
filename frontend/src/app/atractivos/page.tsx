import type { Metadata } from "next";
import { Suspense } from "react";
import { listAttractions, listCategories } from "@/services/api";
import type { Category } from "@/types/api";
import { catalogHref, readFilters, type CatalogFilters } from "@/lib/catalog";
import AttractionGrid from "@/components/attractions/AttractionGrid";
import CategoryChips from "@/components/attractions/CategoryChips";
import SearchBar from "@/components/attractions/SearchBar";
import ButtonLink from "@/components/ui/ButtonLink";
import SplitWords from "@/components/motion/SplitWords";
import EmptyState from "@/components/ui/EmptyState";
import Notice from "@/components/ui/Notice";
import Pagination from "@/components/ui/Pagination";
import ResultsSkeleton from "./ResultsSkeleton";
import styles from "./page.module.css";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Atractivos de Barquisimeto · Descubre Barquisimeto",
  description: "Monumentos, templos, museos y naturaleza de Barquisimeto y sus alrededores, con fotografías auténticas.",
};

type PageProps = { searchParams: Promise<Record<string, string | string[] | undefined>> };

export default async function AttractionsPage({ searchParams }: PageProps) {
  const filters = readFilters(await searchParams);

  let categories: Category[];
  try {
    categories = await listCategories();
  } catch {
    return (
      <Shell>
        <LoadError filters={filters} />
      </Shell>
    );
  }

  return (
    <Shell>
      <section aria-label="Buscar y filtrar" className={styles.controls}>
        <SearchBar q={filters.q} category={filters.category} limit={filters.limit} />
        <CategoryChips categories={categories} filters={filters} />
      </section>
      <Suspense key={catalogHref(filters)} fallback={<ResultsSkeleton />}>
        <Results filters={filters} categories={categories} />
      </Suspense>
    </Shell>
  );
}

function Shell({ children }: { children: React.ReactNode }) {
  return (
    <div className={styles.page}>
      <header className={styles.intro}>
        <p className={styles.eyebrow}>Barquisimeto y alrededores · Estado Lara</p>
        <h1 className={styles.title}>
          <SplitWords text="Atractivos de Barquisimeto" accent={[2]} accentClassName={styles.accent} />
        </h1>
        <p className={styles.lead}>
          Monumentos, templos, museos, parques y escenarios de la Ciudad de los Crepúsculos. Cada fotografía es
          auténtica y lleva el crédito de su autor.
        </p>
      </header>
      {children}
    </div>
  );
}

async function Results({ filters, categories }: { filters: CatalogFilters; categories: Category[] }) {
  let result;
  try {
    result = await listAttractions(filters);
  } catch {
    return <LoadError filters={filters} />;
  }

  if (!result.ok) {
    return (
      <Notice
        tone="error"
        title="Los filtros de la dirección no son válidos."
        action={<ButtonLink href="/atractivos">Volver al catálogo</ButtonLink>}
      >
        <p>Puede que el enlace esté incompleto o se haya modificado a mano.</p>
      </Notice>
    );
  }

  const { data, pagination } = result.data;
  const categoryName = categories.find((c) => c.slug === filters.category)?.name;

  return (
    <section aria-label="Resultados" className={styles.results}>
      <p className={styles.summary} aria-live="polite">
        {summaryText(pagination.total, filters.q.trim(), categoryName)}
      </p>

      {data.length === 0 ? (
        pagination.total > 0 ? (
          <EmptyState
            title="No hay atractivos en esta página"
            action={
              <ButtonLink href={catalogHref({ ...filters, page: "1" })} variant="secondary">
                Ir a la primera página
              </ButtonLink>
            }
          >
            <p>
              El catálogo tiene {pagination.total_pages === 1 ? "una página" : `${pagination.total_pages} páginas`}{" "}
              con estos filtros.
            </p>
          </EmptyState>
        ) : (
          <EmptyState
            title="No encontramos atractivos que coincidan con tu búsqueda"
            action={<ButtonLink href="/atractivos">Limpiar filtros</ButtonLink>}
          >
            <p>
              Prueba con otra palabra o elige otra categoría. La búsqueda distingue tildes: escribe «Bolívar», no
              «Bolivar».
            </p>
          </EmptyState>
        )
      ) : (
        <>
          <AttractionGrid attractions={data} firstNumber={(pagination.page - 1) * pagination.limit + 1} />
          <Pagination
            page={pagination.page}
            totalPages={pagination.total_pages}
            hrefFor={(page) => catalogHref({ ...filters, page: String(page) })}
          />
        </>
      )}
    </section>
  );
}

function summaryText(total: number, q: string, categoryName?: string): string {
  const count = total === 1 ? "1 atractivo" : `${total} atractivos`;
  const parts = [count];
  if (q) parts.push(`para «${q}»`);
  if (categoryName) parts.push(`en ${categoryName}`);
  return parts.join(" ");
}

function LoadError({ filters }: { filters: CatalogFilters }) {
  return (
    <Notice
      tone="error"
      title="No pudimos cargar los atractivos en este momento."
      action={<ButtonLink href={catalogHref(filters)}>Reintentar</ButtonLink>}
    >
      <p>Comprueba tu conexión o vuelve a intentarlo en unos minutos.</p>
    </Notice>
  );
}
