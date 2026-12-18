// Package directory implementa la cola de candidatos y la promoción al directorio
// de alojamientos reales (SPEC-EF-04 §5). No accede a la red: solo lee archivos
// versionados y escribe en PostgreSQL dentro de la transacción que recibe.
package directory

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// stopwords son palabras de tipo y de enlace que no distinguen un establecimiento
// (SPEC-EF-04 §5.1). "Hotel Jirahara" y "Jirahara" producen los mismos tokens.
var stopwords = map[string]bool{
	"hotel": true, "posada": true, "apartahotel": true, "aparta": true, "suites": true, "suite": true,
	"hostal": true, "hosteria": true, "la": true, "el": true, "los": true, "las": true, "de": true, "del": true,
}

// fold pasa a minúsculas, quita tildes y sustituye la puntuación por espacios.
func fold(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
			// marca diacrítica: se descarta
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Tokens devuelve las palabras significativas del nombre, en orden.
func Tokens(name string) []string {
	out := []string{}
	for _, w := range strings.Fields(fold(name)) {
		if !stopwords[w] {
			out = append(out, w)
		}
	}
	return out
}

// NormalizeName es el nombre normalizado de §5.1; "" si no queda ninguna palabra significativa.
func NormalizeName(name string) string { return strings.Join(Tokens(name), " ") }

// NormalizeLocality pliega la localidad sin quitar palabras.
func NormalizeLocality(locality string) string { return fold(locality) }

// DedupeKey es la clave de idempotencia de la importación (tipo + nombre + localidad).
// NO es una prueba de identidad (D-EF-23): las coincidencias parecidas se detectan
// aparte con Similar y van a revisión humana. ok es false si el nombre o la localidad
// quedan vacíos.
func DedupeKey(name, accType, locality string) (string, bool) {
	n, l := NormalizeName(name), NormalizeLocality(locality)
	if n == "" || l == "" || accType == "" {
		return "", false
	}
	return strings.ToLower(accType) + "|" + n + "|" + l, true
}

// Slug es el identificador estable de un alojamiento promovido, p. ej. "hotel-jirahara-barquisimeto".
func Slug(name, accType, locality string) string {
	parts := append([]string{strings.ToLower(strings.ReplaceAll(accType, "_", "-"))}, Tokens(name)...)
	parts = append(parts, strings.Fields(NormalizeLocality(locality))...)
	return strings.Join(parts, "-")
}

// Similar indica si dos listas de tokens podrían nombrar el mismo establecimiento:
// Jaccard ≥ 0,5 o una contenida en la otra (§5.2).
func Similar(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	inter := 0
	for _, t := range dedupe(a) {
		if slices.Contains(b, t) {
			inter++
		}
	}
	union := len(dedupe(append(slices.Clone(a), b...)))
	small := min(len(dedupe(a)), len(dedupe(b)))
	return inter == small || float64(inter)/float64(union) >= 0.5
}

func dedupe(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}
