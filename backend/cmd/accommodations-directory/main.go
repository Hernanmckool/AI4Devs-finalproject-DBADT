// Comando accommodations-directory: cola de candidatos y directorio de alojamientos
// reales (SPEC-EF-04 §5.3). Por defecto SIMULA: ejecuta todo en una transacción que
// revierte e imprime el informe. Con -apply la confirma. No accede a la red.
//
//	go run ./cmd/accommodations-directory import  -file ../database/data/accommodation-candidates.csv [-batch nombre] [-apply]
//	go run ./cmd/accommodations-directory review  -file ../database/data/accommodation-verification.csv [-apply]
//	go run ./cmd/accommodations-directory promote [-apply]
//	go run ./cmd/accommodations-directory report
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hernanmckool/AI4Devs-finalproject-DBADT/backend/internal/directory"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "accommodations-directory:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("uso: accommodations-directory import|review|promote|report [opciones]")
	}
	cmd := args[0]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	file := fs.String("file", "", "CSV de entrada (import, review)")
	batch := fs.String("batch", "", "lote de importación (por defecto, el nombre del archivo)")
	apply := fs.Bool("apply", false, "confirma los cambios; sin él, simula y revierte")
	todayFlag := fs.String("today", "", "fecha de referencia AAAA-MM-DD (por defecto, hoy)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if *todayFlag != "" {
		t, err := time.Parse(time.DateOnly, *todayFlag)
		if err != nil {
			return fmt.Errorf("-today: %w", err)
		}
		today = t
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL es obligatoria (ver .env.example)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sin efecto tras Commit

	mode := "SIMULACIÓN (sin cambios; usa -apply para confirmar)"
	if *apply {
		mode = "APLICADO"
	}
	if cmd == "report" {
		mode, *apply = "SOLO LECTURA", false
	}
	fmt.Fprintf(out, "== %s · %s · referencia %s\n", cmd, mode, today.Format(time.DateOnly))

	switch cmd {
	case "import":
		if err := doImport(ctx, tx, out, *file, *batch); err != nil {
			return err
		}
	case "review":
		if err := doReview(ctx, tx, out, *file, today); err != nil {
			return err
		}
	case "promote":
		rep, err := directory.Promote(ctx, tx)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "promovidos: %d · reverificados: %d · sin cambios: %d\n", rep.Promoted, rep.Reverified, rep.Unchanged)
		printList(out, "conflictos (no se promueven)", rep.Conflicts)
	case "report":
	default:
		return fmt.Errorf("subcomando desconocido %q", cmd)
	}
	if err := printSummary(ctx, tx, out, today); err != nil {
		return err
	}
	if !*apply {
		return nil // el defer revierte
	}
	return tx.Commit(ctx)
}

func doImport(ctx context.Context, tx pgx.Tx, out io.Writer, file, batch string) error {
	if file == "" {
		return errors.New("import exige -file")
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	cands, rejected, err := directory.ParseCandidates(f)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if batch == "" {
		batch = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	rep, err := directory.Import(ctx, tx, cands, rejected, batch)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "filas válidas: %d · nuevas: %d · actualizadas: %d · sin cambios: %d · con decisión (no se tocan): %d · rechazadas: %d\n",
		len(cands), rep.New, rep.Updated, rep.Unchanged, rep.Frozen, len(rep.Rejected))
	reasons := map[string]int{}
	for _, r := range rep.Rejected {
		reasons[strings.SplitN(r.Reason, " ", 2)[0]]++
	}
	keys := make([]string, 0, len(reasons))
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(out, "  rechazo %s: %d\n", k, reasons[k])
	}
	printList(out, "posibles coincidencias (revisión humana)", rep.Collisions)
	return nil
}

func doReview(ctx context.Context, tx pgx.Tx, out io.Writer, file string, today time.Time) error {
	if file == "" {
		return errors.New("review exige -file")
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	decisions, err := directory.ParseDecisions(f, today)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	rep, err := directory.ApplyDecisions(ctx, tx, decisions)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "decisiones: %d · aplicadas %v · sin cambios: %d\n", len(decisions), rep.Applied, rep.Unchanged)
	printList(out, "decisiones sin candidato", rep.Missing)
	printList(out, "decisiones rechazadas", rep.Refused)
	printList(out, "retirados del directorio (dejan de cumplir §6)", rep.Withdrawn)
	if len(rep.Missing) > 0 || len(rep.Refused) > 0 {
		return errors.New("hay decisiones que no se pudieron aplicar; no se confirma nada")
	}
	return nil
}

func printSummary(ctx context.Context, tx pgx.Tx, out io.Writer, today time.Time) error {
	s, err := directory.Summarize(ctx, tx, today)
	if err != nil {
		return err
	}
	total := 0
	parts := []string{}
	for _, st := range []string{"CANDIDATO", "EN_REVISION", "VERIFICADO", "PENDIENTE", "DESCARTADO", "PROMOVIDO"} {
		total += s.ByStatus[st]
		parts = append(parts, fmt.Sprintf("%s %d", st, s.ByStatus[st]))
	}
	fmt.Fprintf(out, "candidatos: %d (%s)\n", total, strings.Join(parts, " · "))
	fmt.Fprintf(out, "publicados en el directorio (vigentes): %d\n", s.Published)
	printList(out, "verificaciones vencidas o que vencen en 30 días", s.Expiring)
	printList(out, "publicados sin evidencia de operación vigente", s.WithoutOperation)
	return nil
}

func printList(out io.Writer, title string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(out, "%s (%d):\n", title, len(items))
	for _, it := range items {
		fmt.Fprintln(out, "  -", it)
	}
}
