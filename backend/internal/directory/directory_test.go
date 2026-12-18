package directory

import (
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

// UNIT-D01 (§5.1)
func TestNormalizeAndKey(t *testing.T) {
	cases := []struct{ name, want string }{
		{"Hotel Jirahara", "jirahara"},
		{"Posada La Segoviana", "segoviana"},
		{"Hotel Crepúsculo", "crepusculo"},
		{"  HOTEL   crepusculo!! ", "crepusculo"},
		{"Aparta Hotel Rotaria", "rotaria"},
		{"Hacienda Las Mercedes / Hotel Boutique", "hacienda mercedes boutique"},
		{"Hotel Príncipe", "principe"},
		{"Hotel", ""},
	}
	for _, c := range cases {
		if got := NormalizeName(c.name); got != c.want {
			t.Errorf("NormalizeName(%q) = %q, se esperaba %q", c.name, got, c.want)
		}
	}
	k1, _ := DedupeKey("Hotel Crepúsculo", "HOTEL", "Barquisimeto")
	k2, _ := DedupeKey("HOTEL CREPUSCULO", "HOTEL", " barquisimeto ")
	if k1 != k2 || k1 != "hotel|crepusculo|barquisimeto" {
		t.Fatalf("claves = %q y %q", k1, k2)
	}
	// El tipo forma parte de la clave: una posada y un apartahotel homónimos no se pisan (D-EF-23).
	k3, _ := DedupeKey("Posada La Rotaria", "POSADA", "Barquisimeto")
	k4, _ := DedupeKey("Aparta Hotel Rotaria", "APARTAHOTEL", "Barquisimeto")
	if k3 == k4 {
		t.Fatal("dos establecimientos de distinto tipo comparten clave")
	}
	if _, ok := DedupeKey("Hotel", "HOTEL", "Barquisimeto"); ok {
		t.Fatal("un nombre vacío tras normalizar no debe producir clave")
	}
	if got := Slug("Posada Aeropuerto del Este", "POSADA", "Barquisimeto"); got != "posada-aeropuerto-este-barquisimeto" {
		t.Fatalf("Slug = %q", got)
	}
}

// UNIT-D02 (§5.2): parecidos que van a revisión humana; distintos que no.
func TestSimilar(t *testing.T) {
	yes := [][2]string{
		{"Hotel Crepúsculo", "Hotel Crepúsculo Demo"},
		{"Hotel Aeropuerto", "Posada Aeropuerto del Este"},
		{"Posada La Rotaria", "Hotel Rotaria Suites"},
		{"Hotel Los Leones", "Hotel Los Leones - anuncio"},
	}
	no := [][2]string{
		{"Hotel Trinitarias Suites", "Hotel Rotaria Suites"},
		{"Hotel Jirahara", "Lidotel Barquisimeto"},
		{"Posada Guaremal", "Posada La Segoviana"},
	}
	for _, p := range yes {
		if !Similar(Tokens(p[0]), Tokens(p[1])) {
			t.Errorf("%q y %q deberían marcarse como posible coincidencia", p[0], p[1])
		}
	}
	for _, p := range no {
		if Similar(Tokens(p[0]), Tokens(p[1])) {
			t.Errorf("%q y %q no deberían coincidir", p[0], p[1])
		}
	}
}

const researchCSV = "\ufeffnombre,tipo,localidad,zona,url_fuente,procedencia,estado_verificacion,modalidad_sugerida,requiere_acuerdo,imagen_autorizada,precio_verificado,notas\n" +
	"Lidotel Barquisimeto,hotel,Barquisimeto,Sambil,https://www.barquisimeto.com/hoteles/,ficha/directorio público,CANDIDATO,DIRECTORIO_ENLACE,PARA_SOLICITUDES,NO,NO,\"Directorio histórico. Verificar vigencia.\"\n" +
	"Posada Acapulco,posada,Barquisimeto,Nueva Segovia,,ficha de negocio; falta URL de fuente directa,CANDIDATO,DIRECTORIO_ENLACE,PARA_SOLICITUDES,NO,NO,validar\n" +
	"Casa de Fulana - Red Barquisimeto,alquiler_temporal,Barquisimeto,Ubicación exacta no publicada,https://www.airbnb.com/rooms/1,anuncio público Airbnb,REFERENCIA_EXTERNA,SOLO_ENLACE_EXTERNO,SI,NO,NO,x\n" +
	"Estudio,alquiler_temporal,Barquisimeto,,https://es.airbnb.com/rooms/2,anuncio,REFERENCIA_EXTERNA,SOLO_ENLACE_EXTERNO,SI,NO,NO,x\n" +
	"DECOTEL,hotel,Barquisimeto,Nueva Segovia,https://www.tripadvisor.com/,ficha/directorio público,CANDIDATO,DIRECTORIO_ENLACE,PARA_SOLICITUDES,NO,NO,x\n" +
	",hotel,Barquisimeto,,,x,,,,,,\n" +
	"Hotel Raro,castillo,Barquisimeto,,,x,,,,,,\n" +
	"Hotel Mal Enlace,hotel,Barquisimeto,,ftp://x.example/,x,,,,,,\n" +
	"LIDOTEL  barquisimeto,hotel,barquisimeto,,,x,,,,,,\n" +
	"Hotel Sin Localidad,hotel,,,,x,,,,,,\n"

// UNIT-D03 (EF4-AC03): plataformas excluidas, filas inválidas y duplicados del archivo.
func TestParseCandidates_ResearchFormat(t *testing.T) {
	cands, rej, err := ParseCandidates(strings.NewReader(researchCSV))
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 3 {
		t.Fatalf("válidas = %d (%+v), se esperaban 3", len(cands), cands)
	}
	byName := map[string]Candidate{}
	for _, c := range cands {
		byName[c.Name] = c
	}
	if k := byName["Lidotel Barquisimeto"].SourceKind; k != "DIRECTORIO_HISTORICO" {
		t.Errorf("Lidotel: source_kind = %s", k)
	}
	if k := byName["Posada Acapulco"].SourceKind; k != "SIN_FUENTE" {
		t.Errorf("Acapulco: source_kind = %s", k)
	}
	if k := byName["DECOTEL"].SourceKind; k != "AGREGADOR" {
		t.Errorf("DECOTEL: source_kind = %s", k)
	}
	reasons := map[string]int{}
	for _, r := range rej {
		reasons[strings.SplitN(r.Reason, " ", 2)[0]]++
		if strings.Contains(r.Name, "Fulana") {
			t.Error("el informe no debe conservar el título de un anuncio excluido (D-EF-19)")
		}
	}
	want := map[string]int{"plataforma_excluida": 2, "sin_nombre": 1, "tipo_desconocido": 1, "url_invalida": 1, "duplicado_en_archivo": 1, "sin_localidad": 1}
	for k, v := range want {
		if reasons[k] != v {
			t.Errorf("rechazos %s = %d, se esperaban %d (%v)", k, reasons[k], v, reasons)
		}
	}
}

func TestParseCandidates_MissingColumn(t *testing.T) {
	if _, _, err := ParseCandidates(strings.NewReader("nombre,localidad\nX,Y\n")); err == nil {
		t.Fatal("se esperaba error por falta de la columna tipo")
	}
}

func verified() Decision {
	return Decision{
		Name: "Hotel Jirahara", Status: StatusVerified, OfficialURL: "https://www.jiraharahotel.com.ve/",
		VerificationURL: "https://www.jiraharahotel.com.ve/", VerifiedAt: today, Method: "SITIO_OFICIAL",
		Evidence:     "Sitio propio con © 2026 y página /reservas",
		OperationURL: "https://prensa.example/2026/12/evento-en-el-hotel", OperationDate: today.AddDate(0, -2, 0),
	}
}

// UNIT-D04 (EF4-AC05, D-EF-20)
func TestValidateDecision(t *testing.T) {
	if err := ValidateDecision(verified(), today); err != nil {
		t.Fatalf("decisión válida rechazada: %v", err)
	}
	bad := map[string]func(*Decision){
		"http sin TLS": func(d *Decision) {
			d.OfficialURL = "http://www.jiraharahotel.com.ve/"
			d.VerificationURL = d.OfficialURL
		},
		"agregador": func(d *Decision) {
			d.OfficialURL = "https://www.booking.com/hotel/ve/x.html"
			d.VerificationURL = d.OfficialURL
		},
		"tripadvisor":           func(d *Decision) { d.VerificationURL = "https://www.tripadvisor.com.ve/Hotel_Review-x" },
		"airbnb":                func(d *Decision) { d.OfficialURL = "https://www.airbnb.com/rooms/1" },
		"sin fecha":             func(d *Decision) { d.VerifiedAt = time.Time{} },
		"fecha futura":          func(d *Decision) { d.VerifiedAt = today.AddDate(0, 0, 1) },
		"más de 12 meses":       func(d *Decision) { d.VerifiedAt = today.AddDate(-1, 0, -1) },
		"método inválido":       func(d *Decision) { d.Method = "INSTAGRAM" },
		"sin evidencia":         func(d *Decision) { d.Evidence = "  " },
		"estado desconocido":    func(d *Decision) { d.Status = "PUBLICADO" },
		"pendiente sin motivo":  func(d *Decision) { d.Status = StatusPending; d.Note = "" },
		"descartado sin motivo": func(d *Decision) { d.Status = StatusDiscarded; d.Note = "" },
		// §6, criterio 5: evidencia independiente de que opera.
		"sin url_operacion":             func(d *Decision) { d.OperationURL = "" },
		"url_operacion http":            func(d *Decision) { d.OperationURL = "http://prensa.example/nota" },
		"operación en el propio sitio":  func(d *Decision) { d.OperationURL = "https://jiraharahotel.com.ve/noticias" },
		"operación en su red social":    func(d *Decision) { d.OperationURL = "https://www.instagram.com/hotel/" },
		"operación en Facebook":         func(d *Decision) { d.OperationURL = "https://m.facebook.com/hotel/posts/1" },
		"operación en reseñas":          func(d *Decision) { d.OperationURL = "https://www.tripadvisor.com/Hotel_Review-x" },
		"operación en anuncio":          func(d *Decision) { d.OperationURL = "https://www.airbnb.com/rooms/1" },
		"sin fecha_operacion":           func(d *Decision) { d.OperationDate = time.Time{} },
		"fecha_operacion futura":        func(d *Decision) { d.OperationDate = today.AddDate(0, 0, 1) },
		"operación de más de 12 meses":  func(d *Decision) { d.OperationDate = today.AddDate(-1, 0, -1) },
		"solo la fecha de modificación": func(d *Decision) { d.OperationURL, d.OperationDate = "", time.Time{} },
	}
	for name, mut := range bad {
		d := verified()
		mut(&d)
		if err := ValidateDecision(d, today); err == nil {
			t.Errorf("%s: se esperaba rechazo", name)
		}
	}
	edge := verified()
	edge.VerifiedAt = today.AddDate(-1, 0, 0) // exactamente 12 meses: vigente
	if err := ValidateDecision(edge, today); err != nil {
		t.Errorf("12 meses justos deben ser vigentes: %v", err)
	}
	p := Decision{Status: StatusPending, Note: "Sitio oficial sin señal de vigencia"}
	if err := ValidateDecision(p, today); err != nil {
		t.Errorf("pendiente con motivo: %v", err)
	}
}

func TestParseDecisions_FileIsAllOrNothing(t *testing.T) {
	csv := "nombre,tipo,localidad,estado,url_oficial,fecha_verificacion,metodo,zona_verificada,evidencia,resolucion_colision,motivo,url_operacion,fecha_operacion\n" +
		"Hotel Jirahara,hotel,Barquisimeto,VERIFICADO,https://www.jiraharahotel.com.ve/,2026-12-18,SITIO_OFICIAL,Nueva Segovia,© 2026,,,https://prensa.example/nota,2026-11-02\n" +
		"Hotel Tiffany,hotel,Barquisimeto,PENDIENTE,,,,,,,Sitio oficial con © 2016\n"
	ds, err := ParseDecisions(strings.NewReader(csv), today)
	if err != nil || len(ds) != 2 {
		t.Fatalf("decisiones = %d, err = %v", len(ds), err)
	}
	if ds[0].VerificationURL != ds[0].OfficialURL {
		t.Error("url_verificacion debe tomar url_oficial por defecto")
	}
	if ds[0].OperationURL != "https://prensa.example/nota" || ds[0].OperationDate.Format(time.DateOnly) != "2026-11-02" {
		t.Errorf("evidencia de operación mal leída: %q %v", ds[0].OperationURL, ds[0].OperationDate)
	}
	noOp := strings.Replace(csv, "https://prensa.example/nota,2026-11-02", ",", 1)
	if _, err := ParseDecisions(strings.NewReader(noOp), today); err == nil {
		t.Fatal("un VERIFICADO sin evidencia de operación debe invalidar el archivo")
	}
	badDate := strings.Replace(csv, "2026-11-02", "02/11/2026", 1)
	if _, err := ParseDecisions(strings.NewReader(badDate), today); err == nil {
		t.Fatal("una fecha_operacion mal escrita debe invalidar el archivo")
	}
	bad := csv + "Hotel Los Leones,hotel,Barquisimeto,VERIFICADO,https://hotellosleones.com/,2024-03-17,SITIO_OFICIAL,,x,,\n"
	if _, err := ParseDecisions(strings.NewReader(bad), today); err == nil {
		t.Fatal("una verificación vencida debe invalidar el archivo entero")
	}
	dup := csv + "HOTEL JIRAHARA,hotel,barquisimeto,PENDIENTE,,,,,,,x\n"
	if _, err := ParseDecisions(strings.NewReader(dup), today); err == nil {
		t.Fatal("una decisión repetida debe invalidar el archivo")
	}
}
