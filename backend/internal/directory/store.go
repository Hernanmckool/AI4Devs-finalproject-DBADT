package directory

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ImportReport resume una importación.
type ImportReport struct {
	New, Updated, Unchanged, Frozen int
	Rejected                        []Rejection
	Collisions                      []string // "Nombre: nota"
}

// Import inserta o actualiza candidatos por dedupe_key. Solo actualiza campos de
// procedencia, y solo si el candidato sigue en CANDIDATO; nunca toca el estado ni
// las decisiones humanas (§5.3). Después recalcula las colisiones.
func Import(ctx context.Context, tx pgx.Tx, cands []Candidate, rejected []Rejection, batch string) (ImportReport, error) {
	rep := ImportReport{Rejected: rejected}
	for _, c := range cands {
		var status, name, typ, loc string
		var zone, src, notes *string
		var kind string
		err := tx.QueryRow(ctx, `SELECT status, name, accommodation_type, locality, zone, source_url, source_kind, source_notes
			FROM accommodation_candidates WHERE dedupe_key = $1 FOR UPDATE`, c.Key).
			Scan(&status, &name, &typ, &loc, &zone, &src, &kind, &notes)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			if _, err := tx.Exec(ctx, `INSERT INTO accommodation_candidates
				(dedupe_key, name, accommodation_type, locality, zone, source_url, source_kind, source_notes, import_batch)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				c.Key, c.Name, c.Type, c.Locality, nullable(c.Zone), nullable(c.SourceURL), c.SourceKind, nullable(c.SourceNotes), batch); err != nil {
				return rep, fmt.Errorf("insertar %q: %w", c.Name, err)
			}
			rep.New++
		case err != nil:
			return rep, fmt.Errorf("buscar %q: %w", c.Name, err)
		case status != StatusCandidate:
			rep.Frozen++ // decisión humana o revisión en curso: no se toca
		case name == c.Name && typ == c.Type && loc == c.Locality && deref(zone) == c.Zone &&
			deref(src) == c.SourceURL && kind == c.SourceKind && deref(notes) == c.SourceNotes:
			rep.Unchanged++
		default:
			if _, err := tx.Exec(ctx, `UPDATE accommodation_candidates
				SET name = $2, locality = $3, zone = $4, source_url = $5, source_kind = $6, source_notes = $7, updated_at = now()
				WHERE dedupe_key = $1 AND status = 'CANDIDATO'`,
				c.Key, c.Name, c.Locality, nullable(c.Zone), nullable(c.SourceURL), c.SourceKind, nullable(c.SourceNotes)); err != nil {
				return rep, fmt.Errorf("actualizar %q: %w", c.Name, err)
			}
			rep.Updated++
		}
	}
	notes, err := DetectCollisions(ctx, tx)
	rep.Collisions = notes
	return rep, err
}

type ref struct {
	id, kind, name, locality, host string
	tokens                         []string
	ownAcc                         string // alojamiento promovido desde este candidato
	status                         string
}

func hostOf(raw *string) string {
	if raw == nil {
		return ""
	}
	u, err := url.Parse(*raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Host), "www.")
}

// DetectCollisions compara cada candidato con el resto de candidatos y con todos los
// alojamientos (demo incluidos) por nombre parecido o mismo dominio oficial (§5.2).
// Solo escribe en candidatos CANDIDATO o EN_REVISION: CANDIDATO con coincidencias
// pasa a EN_REVISION y EN_REVISION sin coincidencias vuelve a CANDIDATO. Nunca fusiona.
func DetectCollisions(ctx context.Context, tx pgx.Tx) ([]string, error) {
	var cands, accs []ref
	rows, err := tx.Query(ctx, `SELECT id::text, name, locality, official_url, COALESCE(accommodation_id::text, ''), status
		FROM accommodation_candidates ORDER BY name, id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var r ref
		var off *string
		if err := rows.Scan(&r.id, &r.name, &r.locality, &off, &r.ownAcc, &r.status); err != nil {
			rows.Close()
			return nil, err
		}
		r.kind, r.host, r.tokens = "candidato", hostOf(off), Tokens(r.name)
		cands = append(cands, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT id::text, name, COALESCE(locality, ''), official_url, is_demo FROM accommodations ORDER BY name, id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var r ref
		var off *string
		var demo bool
		if err := rows.Scan(&r.id, &r.name, &r.locality, &off, &demo); err != nil {
			rows.Close()
			return nil, err
		}
		r.kind = "alojamiento"
		if demo {
			r.kind = "alojamiento demo"
		}
		r.host, r.tokens = hostOf(off), Tokens(r.name)
		accs = append(accs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var report []string
	for _, c := range cands {
		var hits []string
		for _, o := range append(append([]ref{}, cands...), accs...) {
			if o.id == c.id || o.id == c.ownAcc {
				continue
			}
			sameHost := c.host != "" && c.host == o.host
			if Similar(c.tokens, o.tokens) || sameHost {
				h := fmt.Sprintf("%s «%s»", o.kind, o.name)
				if o.locality != "" {
					h += " (" + o.locality + ")"
				}
				if sameHost {
					h += " [mismo dominio " + o.host + "]"
				}
				hits = append(hits, h)
			}
		}
		sort.Strings(hits)
		var note *string
		if len(hits) > 0 {
			n := "Posible coincidencia con " + strings.Join(hits, "; ")
			note = &n
			report = append(report, c.name+": "+n)
		}
		if c.status != StatusCandidate && c.status != StatusReview {
			continue
		}
		next := StatusCandidate
		if note != nil {
			next = StatusReview
		}
		if _, err := tx.Exec(ctx, `UPDATE accommodation_candidates
			SET collision_note = $2, status = $3, updated_at = now()
			WHERE id = $1 AND (collision_note IS DISTINCT FROM $2 OR status <> $3)`, c.id, note, next); err != nil {
			return nil, fmt.Errorf("colisiones de %q: %w", c.name, err)
		}
	}
	return report, nil
}

// ReviewReport resume la aplicación del registro de verificación.
type ReviewReport struct {
	Applied   map[string]int
	Unchanged int
	Missing   []string // decisiones sin candidato
	Refused   []string // decisiones que no pueden aplicarse, con motivo
	Withdrawn []string // publicados que dejan de cumplir §6 y se retiran del directorio
}

// ApplyDecisions registra las decisiones humanas (§5.3 review). Un VERIFICADO con
// colisión exige su resolución. Un PROMOVIDO admite una reverificación o, si la
// decisión pasa a PENDIENTE o DESCARTADO, su retirada del directorio (§9).
func ApplyDecisions(ctx context.Context, tx pgx.Tx, decisions []Decision) (ReviewReport, error) {
	rep := ReviewReport{Applied: map[string]int{}}
	for _, d := range decisions {
		var id, status string
		var collision *string
		err := tx.QueryRow(ctx, `SELECT id::text, status, collision_note FROM accommodation_candidates WHERE dedupe_key = $1 FOR UPDATE`, d.Key).
			Scan(&id, &status, &collision)
		if errors.Is(err, pgx.ErrNoRows) {
			rep.Missing = append(rep.Missing, d.Name)
			continue
		}
		if err != nil {
			return rep, err
		}
		if status == StatusPromoted && d.Status != StatusVerified {
			withdrawn, reason, err := withdraw(ctx, tx, id, d)
			if err != nil {
				return rep, err
			}
			if !withdrawn {
				rep.Refused = append(rep.Refused, d.Name+": "+reason)
				continue
			}
			rep.Withdrawn = append(rep.Withdrawn, d.Name)
			rep.Applied[d.Status]++
			continue
		}
		if d.Status == StatusVerified && collision != nil && strings.TrimSpace(d.CollisionResolution) == "" {
			rep.Refused = append(rep.Refused, d.Name+": tiene una posible coincidencia sin resolver ("+*collision+")")
			continue
		}
		next := d.Status
		if status == StatusPromoted {
			next = StatusPromoted // reverificación: sigue publicado
		}
		tag, err := tx.Exec(ctx, updateDecisionSQL+` AND (status, official_url, verification_url, verified_at, verification_method,
				verified_zone, evidence, operation_url, operation_date, collision_resolution, review_note)
				IS DISTINCT FROM ($2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`, decisionArgs(id, next, d)...)
		if err != nil {
			return rep, fmt.Errorf("decisión %q: %w", d.Name, err)
		}
		if tag.RowsAffected() == 0 {
			rep.Unchanged++
		} else {
			rep.Applied[d.Status]++
		}
	}
	return rep, nil
}

const updateDecisionSQL = `UPDATE accommodation_candidates SET
		status = $2, official_url = $3, verification_url = $4, verified_at = $5, verification_method = $6,
		verified_zone = $7, evidence = $8, operation_url = $9, operation_date = $10,
		collision_resolution = $11, review_note = $12, reviewed_at = now(), updated_at = now()
	WHERE id = $1`

func decisionArgs(id, status string, d Decision) []any {
	date := func(t time.Time) *time.Time {
		if t.IsZero() {
			return nil
		}
		return &t
	}
	return []any{id, status, nullable(d.OfficialURL), nullable(d.VerificationURL), date(d.VerifiedAt), nullable(d.Method),
		nullable(d.VerifiedZone), nullable(d.Evidence), nullable(d.OperationURL), date(d.OperationDate),
		nullable(d.CollisionResolution), nullable(d.Note)}
}

// withdraw retira del directorio un alojamiento promovido cuya decisión pasa a
// PENDIENTE o DESCARTADO: borra la ficha y deja el candidato con su nuevo estado y
// motivo. Solo retira fichas en modo DIRECTORIO; una con solicitudes habilitadas
// tiene una autorización documentada y su baja es una decisión manual.
func withdraw(ctx context.Context, tx pgx.Tx, candidateID string, d Decision) (bool, string, error) {
	var accID, mode string
	err := tx.QueryRow(ctx, `SELECT a.id::text, a.listing_mode FROM accommodation_candidates c
		JOIN accommodations a ON a.id = c.accommodation_id WHERE c.id = $1 FOR UPDATE OF a`, candidateID).Scan(&accID, &mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, "promovido sin alojamiento asociado; lo decide una persona", nil
	}
	if err != nil {
		return false, "", err
	}
	if mode != "DIRECTORIO" {
		return false, "tiene solicitudes habilitadas por autorización; su baja es manual (§9)", nil
	}
	// Una sola sentencia: el estado y la desvinculación cambian a la vez (promoted_chk).
	unlink := strings.Replace(updateDecisionSQL, "reviewed_at = now()", "accommodation_id = NULL, reviewed_at = now()", 1)
	if _, err := tx.Exec(ctx, unlink, decisionArgs(candidateID, d.Status, d)...); err != nil {
		return false, "", fmt.Errorf("retirar %q: %w", d.Name, err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM accommodations WHERE id = $1 AND listing_mode = 'DIRECTORIO' AND NOT is_demo`, accID); err != nil {
		return false, "", fmt.Errorf("retirar %q: %w", d.Name, err)
	}
	return true, "", nil
}

// PromoteReport resume una promoción.
type PromoteReport struct {
	Promoted, Reverified, Unchanged int
	Conflicts                       []string
}

// Promote publica los candidatos VERIFICADO como alojamientos DIRECTORIO y
// sincroniza la verificación de los ya promovidos. Sin descripción, dirección ni
// contacto (D-EF-24). Un slug en uso por otro alojamiento no se pisa.
func Promote(ctx context.Context, tx pgx.Tx) (PromoteReport, error) {
	var rep PromoteReport
	type row struct {
		id, name, typ, locality, official, verURL, method, status, accID string
		zone                                                             *string
		verifiedAt                                                       time.Time
	}
	rows, err := tx.Query(ctx, `SELECT id::text, name, accommodation_type, locality, official_url, verification_url,
			verification_method, status, COALESCE(accommodation_id::text, ''), verified_zone, verified_at
		FROM accommodation_candidates WHERE status IN ('VERIFICADO', 'PROMOVIDO') ORDER BY name, id`)
	if err != nil {
		return rep, err
	}
	var list []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.name, &r.typ, &r.locality, &r.official, &r.verURL, &r.method, &r.status, &r.accID, &r.zone, &r.verifiedAt); err != nil {
			rows.Close()
			return rep, err
		}
		list = append(list, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return rep, err
	}

	for _, r := range list {
		slug := Slug(r.name, r.typ, r.locality)
		var existing string
		err := tx.QueryRow(ctx, `SELECT id::text FROM accommodations WHERE slug = $1`, slug).Scan(&existing)
		switch {
		case errors.Is(err, pgx.ErrNoRows) && r.status == StatusVerified:
			var accID string
			if err := tx.QueryRow(ctx, `INSERT INTO accommodations
					(name, accommodation_type, slug, listing_mode, is_demo, is_active, locality, zone,
					 official_url, source_url, verified_at, verification_method)
				VALUES ($1, $2, $3, 'DIRECTORIO', FALSE, TRUE, $4, $5, $6, $7, $8, $9) RETURNING id::text`,
				r.name, r.typ, slug, r.locality, r.zone, r.official, r.verURL, r.verifiedAt, r.method).Scan(&accID); err != nil {
				return rep, fmt.Errorf("promover %q: %w", r.name, err)
			}
			if _, err := tx.Exec(ctx, `UPDATE accommodation_candidates SET status = 'PROMOVIDO', accommodation_id = $2, updated_at = now() WHERE id = $1`, r.id, accID); err != nil {
				return rep, err
			}
			rep.Promoted++
		case errors.Is(err, pgx.ErrNoRows):
			// PROMOVIDO cuyo alojamiento ya no tiene ese slug: lo decide una persona.
			rep.Conflicts = append(rep.Conflicts, r.name+": promovido, pero no existe un alojamiento con slug "+slug)
		case err != nil:
			return rep, err
		case existing != r.accID:
			rep.Conflicts = append(rep.Conflicts, r.name+": el slug "+slug+" ya pertenece a otro alojamiento; no se promueve")
		default:
			tag, err := tx.Exec(ctx, `UPDATE accommodations SET zone = $2, official_url = $3, source_url = $4,
					verified_at = $5, verification_method = $6
				WHERE id = $1 AND (zone, official_url, source_url, verified_at, verification_method)
					IS DISTINCT FROM ($2, $3, $4, $5, $6)`,
				existing, r.zone, r.official, r.verURL, r.verifiedAt, r.method)
			if err != nil {
				return rep, fmt.Errorf("reverificar %q: %w", r.name, err)
			}
			if tag.RowsAffected() > 0 {
				rep.Reverified++
			} else {
				rep.Unchanged++
			}
		}
	}
	return rep, nil
}

// Summary cuenta candidatos por estado y lista las verificaciones publicadas que
// vencen en los próximos 30 días o ya vencieron.
type Summary struct {
	ByStatus  map[string]int
	Published int
	Expiring  []string
	// Publicados sin evidencia de operación vigente (§6, criterio 5): hay que
	// reverificarlos o retirarlos con el siguiente review.
	WithoutOperation []string
}

func Summarize(ctx context.Context, tx pgx.Tx, today time.Time) (Summary, error) {
	s := Summary{ByStatus: map[string]int{}}
	rows, err := tx.Query(ctx, `SELECT status, count(*) FROM accommodation_candidates GROUP BY status`)
	if err != nil {
		return s, err
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			rows.Close()
			return s, err
		}
		s.ByStatus[st] = n
	}
	rows.Close()
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM accommodations WHERE is_active AND NOT is_demo
		AND listing_mode = 'DIRECTORIO' AND verified_at >= $1::date - INTERVAL '12 months'`, today).Scan(&s.Published); err != nil {
		return s, err
	}
	rows, err = tx.Query(ctx, `SELECT name, verified_at FROM accommodations
		WHERE NOT is_demo AND verified_at < $1::date - INTERVAL '11 months' ORDER BY verified_at, name`, today)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var at time.Time
		if err := rows.Scan(&name, &at); err != nil {
			return s, err
		}
		s.Expiring = append(s.Expiring, fmt.Sprintf("%s (verificado el %s)", name, at.Format(time.DateOnly)))
	}
	if err := rows.Err(); err != nil {
		return s, err
	}
	rows.Close()
	rows, err = tx.Query(ctx, `SELECT name, operation_date FROM accommodation_candidates
		WHERE status = 'PROMOVIDO' AND (operation_url IS NULL OR operation_date IS NULL
			OR operation_date < $1::date - INTERVAL '11 months') ORDER BY name`, today)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var at *time.Time
		if err := rows.Scan(&name, &at); err != nil {
			return s, err
		}
		if at == nil {
			s.WithoutOperation = append(s.WithoutOperation, name+" (sin evidencia de operación)")
		} else {
			s.WithoutOperation = append(s.WithoutOperation, fmt.Sprintf("%s (evidencia de operación del %s)", name, at.Format(time.DateOnly)))
		}
	}
	return s, rows.Err()
}

func nullable(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
