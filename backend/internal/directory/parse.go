package directory

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Candidate es una fila válida del inventario de candidatos.
type Candidate struct {
	Line        int
	Key         string
	Name        string
	Type        string
	Locality    string
	Zone        string
	SourceURL   string
	SourceKind  string
	SourceNotes string
}

// Rejection es una fila que no se importa, con su motivo.
type Rejection struct {
	Line   int
	Name   string
	Reason string
}

var typeMap = map[string]string{
	"hotel": "HOTEL", "posada": "POSADA", "apartahotel": "APARTAHOTEL", "apartamento": "APARTAMENTO",
	"casa_vacacional": "CASA_VACACIONAL", "alquiler_temporal": "ALQUILER_TEMPORAL", "otro": "OTRO",
}

var sourceKinds = []string{"DIRECTORIO_HISTORICO", "DIRECTORIO_PUBLICO", "AGREGADOR", "PRENSA", "SITIO_OFICIAL", "RED_SOCIAL", "SIN_FUENTE", "OTRO"}

// excludedListingHosts publican anuncios de particulares: la fila entera se rechaza
// y no se guarda nada de ella (D-EF-19).
var excludedListingHosts = []string{"airbnb", "vrbo", "homeaway"}

// aggregatorHosts son plataformas de reservas o reseñas: sirven como pista, nunca
// como fuente de verificación (§6).
var aggregatorHosts = []string{"booking.com", "expedia.", "tripadvisor.", "hotels.com", "trivago.", "kayak.", "despegar.", "trip.com", "agoda."}

// ownerChannelHosts son redes sociales: las controla el propio establecimiento, así
// que no sirven como evidencia independiente de que opera (§6, criterio 5).
var ownerChannelHosts = []string{"instagram.com", "facebook.com", "tiktok.com", "x.com", "twitter.com", "youtube.com", "wa.me", "whatsapp.com"}

func hostMatches(host string, patterns []string) bool {
	host = strings.TrimPrefix(strings.ToLower(host), "www.")
	for _, p := range patterns {
		if strings.HasSuffix(p, ".") {
			if strings.HasPrefix(host, p) || strings.Contains(host, "."+p) {
				return true
			}
		} else if host == p || strings.HasSuffix(host, "."+p) || strings.HasPrefix(host, p+".") || strings.Contains(host, "."+p+".") {
			return true
		}
	}
	return false
}

// IsExcludedListing indica si la URL es de una plataforma de anuncios de particulares.
func IsExcludedListing(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && u.Host != "" && hostMatches(u.Host, excludedListingHosts)
}

// IsAggregator indica si la URL es de una plataforma de reservas o reseñas.
func IsAggregator(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && u.Host != "" && hostMatches(u.Host, aggregatorHosts)
}

// hostOfURL devuelve el host sin «www.», en minúsculas.
func hostOfURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func validHTTPURL(raw string, httpsOnly bool) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || strings.ContainsAny(raw, " \t\n") {
		return false
	}
	return u.Scheme == "https" || (!httpsOnly && u.Scheme == "http")
}

// readTable lee un CSV con cabecera y devuelve cada fila como mapa columna → valor.
func readTable(r io.Reader, required []string) ([]map[string]string, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("cabecera: %w", err)
	}
	for i := range header {
		header[i] = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(header[i], "\ufeff")))
	}
	for _, col := range required {
		if !slices.Contains(header, col) {
			return nil, fmt.Errorf("falta la columna obligatoria %q", col)
		}
	}
	var rows []map[string]string
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		row := map[string]string{}
		for i, col := range header {
			if i < len(rec) {
				row[col] = strings.TrimSpace(rec[i])
			}
		}
		rows = append(rows, row)
	}
}

// ParseCandidates valida el inventario. Acepta el CSV de investigación original
// (procedencia, notas) y el inventario saneado (tipo_fuente). Una clave repetida en
// el mismo archivo se rechaza como duplicado_en_archivo.
func ParseCandidates(r io.Reader) ([]Candidate, []Rejection, error) {
	rows, err := readTable(r, []string{"nombre", "tipo", "localidad"})
	if err != nil {
		return nil, nil, err
	}
	var out []Candidate
	var rej []Rejection
	seen := map[string]int{}
	for i, row := range rows {
		line := i + 2
		name, src := row["nombre"], row["url_fuente"]
		reject := func(reason string) { rej = append(rej, Rejection{Line: line, Name: name, Reason: reason}) }

		lowerProc := strings.ToLower(row["procedencia"])
		switch {
		case IsExcludedListing(src) || strings.Contains(lowerProc, "airbnb"):
			// D-EF-19: ni el nombre del anuncio se conserva en el informe.
			rej = append(rej, Rejection{Line: line, Name: "(anuncio de plataforma excluida)", Reason: "plataforma_excluida"})
			continue
		case name == "":
			reject("sin_nombre")
			continue
		case row["localidad"] == "":
			reject("sin_localidad")
			continue
		}
		typ, ok := typeMap[strings.ToLower(row["tipo"])]
		if !ok {
			reject("tipo_desconocido")
			continue
		}
		if src != "" && !validHTTPURL(src, false) {
			reject("url_invalida")
			continue
		}
		kind := strings.ToUpper(row["tipo_fuente"])
		switch {
		case kind != "" && !slices.Contains(sourceKinds, kind):
			reject("tipo_fuente_desconocido")
			continue
		case src == "":
			kind = "SIN_FUENTE"
		case IsAggregator(src):
			kind = "AGREGADOR"
		case kind == "" && (strings.Contains(strings.ToLower(row["notas"]), "histór") || strings.Contains(lowerProc, "histór")):
			kind = "DIRECTORIO_HISTORICO"
		case kind == "" && strings.Contains(lowerProc, "directorio"):
			kind = "DIRECTORIO_PUBLICO"
		case kind == "":
			kind = "OTRO"
		}
		key, ok := DedupeKey(name, typ, row["localidad"])
		if !ok {
			reject("nombre_vacio_tras_normalizar")
			continue
		}
		if prev, dup := seen[key]; dup {
			reject(fmt.Sprintf("duplicado_en_archivo (línea %d)", prev))
			continue
		}
		seen[key] = line
		out = append(out, Candidate{
			Line: line, Key: key, Name: name, Type: typ, Locality: row["localidad"], Zone: row["zona"],
			SourceURL: src, SourceKind: kind, SourceNotes: row["notas"],
		})
	}
	return out, rej, nil
}

// Estados de un candidato (SPEC-EF-04 §3.2).
const (
	StatusCandidate = "CANDIDATO"
	StatusReview    = "EN_REVISION"
	StatusVerified  = "VERIFICADO"
	StatusPending   = "PENDIENTE"
	StatusDiscarded = "DESCARTADO"
	StatusPromoted  = "PROMOVIDO"
)

// MaxVerificationAge es la vigencia máxima de una verificación (D-EF-20).
const MaxVerificationAge = 12 // meses

// Decision es una fila del registro de verificación.
type Decision struct {
	Line                int
	Key                 string
	Name                string
	Type                string
	Locality            string
	Status              string
	OfficialURL         string
	VerificationURL     string
	VerifiedAt          time.Time
	Method              string
	VerifiedZone        string
	Evidence            string
	OperationURL        string    // publicación independiente que muestra que opera (§6, criterio 5)
	OperationDate       time.Time // fecha de esa publicación
	CollisionResolution string
	Note                string
}

// ParseDecisions lee el registro de verificación y valida cada fila con ValidateDecision.
// Un error en cualquier fila invalida el archivo completo: las decisiones son evidencia.
func ParseDecisions(r io.Reader, today time.Time) ([]Decision, error) {
	rows, err := readTable(r, []string{"nombre", "tipo", "localidad", "estado"})
	if err != nil {
		return nil, err
	}
	var out []Decision
	var errs []error
	seen := map[string]int{}
	for i, row := range rows {
		line := i + 2
		typ, ok := typeMap[strings.ToLower(row["tipo"])]
		if !ok {
			errs = append(errs, fmt.Errorf("línea %d: tipo desconocido %q", line, row["tipo"]))
			continue
		}
		key, ok := DedupeKey(row["nombre"], typ, row["localidad"])
		if !ok {
			errs = append(errs, fmt.Errorf("línea %d: nombre o localidad vacíos", line))
			continue
		}
		if prev, dup := seen[key]; dup {
			errs = append(errs, fmt.Errorf("línea %d: decisión repetida (línea %d)", line, prev))
			continue
		}
		seen[key] = line
		d := Decision{
			Line: line, Key: key, Name: row["nombre"], Type: typ, Locality: row["localidad"],
			Status: strings.ToUpper(row["estado"]), OfficialURL: row["url_oficial"], VerificationURL: row["url_verificacion"],
			Method: strings.ToUpper(row["metodo"]), VerifiedZone: row["zona_verificada"], Evidence: row["evidencia"],
			OperationURL: row["url_operacion"], CollisionResolution: row["resolucion_colision"], Note: row["motivo"],
		}
		if raw := row["fecha_operacion"]; raw != "" {
			t, err := time.Parse(time.DateOnly, raw)
			if err != nil {
				errs = append(errs, fmt.Errorf("línea %d: fecha_operacion %q no es AAAA-MM-DD", line, raw))
				continue
			}
			d.OperationDate = t
		}
		if raw := row["fecha_verificacion"]; raw != "" {
			t, err := time.Parse(time.DateOnly, raw)
			if err != nil {
				errs = append(errs, fmt.Errorf("línea %d: fecha_verificacion %q no es AAAA-MM-DD", line, raw))
				continue
			}
			d.VerifiedAt = t
		}
		if d.VerificationURL == "" {
			d.VerificationURL = d.OfficialURL
		}
		if err := ValidateDecision(d, today); err != nil {
			errs = append(errs, fmt.Errorf("línea %d (%s): %w", line, d.Name, err))
			continue
		}
		out = append(out, d)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return out, nil
}

// ValidateDecision aplica los criterios de §6 que no dependen de la base.
func ValidateDecision(d Decision, today time.Time) error {
	switch d.Status {
	case StatusVerified:
		switch {
		case !validHTTPURL(d.OfficialURL, true):
			return errors.New("VERIFICADO exige url_oficial https")
		case !validHTTPURL(d.VerificationURL, true):
			return errors.New("VERIFICADO exige url_verificacion https")
		case IsAggregator(d.OfficialURL) || IsExcludedListing(d.OfficialURL) || IsAggregator(d.VerificationURL) || IsExcludedListing(d.VerificationURL):
			return errors.New("una plataforma de reservas o anuncios no es una fuente oficial")
		case d.VerifiedAt.IsZero():
			return errors.New("VERIFICADO exige fecha_verificacion")
		case d.VerifiedAt.After(today):
			return errors.New("fecha_verificacion en el futuro")
		case Expired(d.VerifiedAt, today):
			return fmt.Errorf("verificación de más de %d meses: hay que reverificar", MaxVerificationAge)
		case d.Method != "SITIO_OFICIAL" && d.Method != "CONTACTO_DIRECTO":
			return errors.New("metodo debe ser SITIO_OFICIAL o CONTACTO_DIRECTO")
		case strings.TrimSpace(d.Evidence) == "":
			return errors.New("VERIFICADO exige evidencia")
		}
		return validateOperation(d, today)
	case StatusPending, StatusDiscarded:
		if strings.TrimSpace(d.Note) == "" {
			return fmt.Errorf("%s exige motivo", d.Status)
		}
	default:
		return fmt.Errorf("estado %q no válido (VERIFICADO, PENDIENTE o DESCARTADO)", d.Status)
	}
	return nil
}

// validateOperation aplica el criterio 5 de §6: una fecha de modificación del sitio
// no prueba que el establecimiento funcione. Hace falta una publicación de un
// tercero independiente (prensa, institución, organizador de un evento) que lo
// nombre, fechada dentro de la vigencia. No valen el propio sitio, sus redes
// sociales, las plataformas de reservas o reseñas ni los anuncios.
func validateOperation(d Decision, today time.Time) error {
	op := d.OperationURL
	switch {
	case !validHTTPURL(op, true):
		return errors.New("VERIFICADO exige url_operacion https: una publicación independiente que muestre que opera")
	case IsAggregator(op) || IsExcludedListing(op):
		return errors.New("url_operacion: una plataforma de reservas, reseñas o anuncios no es evidencia independiente")
	case hostMatches(hostOfURL(op), ownerChannelHosts):
		return errors.New("url_operacion: una red social del establecimiento no es evidencia independiente")
	case hostOfURL(op) == hostOfURL(d.OfficialURL) || hostOfURL(op) == hostOfURL(d.VerificationURL):
		return errors.New("url_operacion: el sitio del propio establecimiento no es evidencia independiente")
	case d.OperationDate.IsZero():
		return errors.New("VERIFICADO exige fecha_operacion")
	case d.OperationDate.After(today):
		return errors.New("fecha_operacion en el futuro")
	case Expired(d.OperationDate, today):
		return fmt.Errorf("la evidencia de operación tiene más de %d meses", MaxVerificationAge)
	}
	return nil
}

// Expired indica si una verificación supera la vigencia máxima en la fecha dada.
func Expired(verifiedAt, today time.Time) bool {
	return verifiedAt.Before(today.AddDate(0, -MaxVerificationAge, 0))
}
