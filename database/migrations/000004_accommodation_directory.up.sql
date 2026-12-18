-- SPEC-EF-04 §3: directorio de alojamientos reales. Migración ADITIVA: no borra ni
-- cambia columnas existentes. Los datos demo conservan nombre, UUID y comportamiento.

-- Tipos: se amplían (APARTAHOTEL, ALQUILER_TEMPORAL) sin quitar los anteriores.
ALTER TABLE accommodations DROP CONSTRAINT accommodations_type_chk;
ALTER TABLE accommodations ADD CONSTRAINT accommodations_type_chk CHECK (accommodation_type IN
    ('HOTEL', 'POSADA', 'APARTAMENTO', 'CASA_VACACIONAL', 'OTRO', 'APARTAHOTEL', 'ALQUILER_TEMPORAL'));

ALTER TABLE accommodations
    ADD COLUMN slug                      VARCHAR(120),
    ADD COLUMN listing_mode              VARCHAR(25) NOT NULL DEFAULT 'SOLICITUD_HABILITADA',
    ADD COLUMN is_demo                   BOOLEAN     NOT NULL DEFAULT FALSE,
    ADD COLUMN locality                  VARCHAR(80),
    ADD COLUMN zone                      VARCHAR(120),
    ADD COLUMN official_url              VARCHAR(500),
    ADD COLUMN source_url                VARCHAR(500),
    ADD COLUMN verified_at               DATE,
    ADD COLUMN verification_method       VARCHAR(30),
    ADD COLUMN booking_authorization_ref VARCHAR(200);

-- Bases que ya tenían los datos sintéticos (seed 001): se marcan antes de las restricciones.
-- Su dirección ficticia ya decía "Barquisimeto"; la localidad permite filtrarlos igual.
UPDATE accommodations SET is_demo = TRUE, locality = COALESCE(locality, 'Barquisimeto') WHERE id IN (
    '8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13',
    '3c1d5b7e-2a4f-4e8b-9c6d-1f2e3a4b5c6d',
    '5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b');

ALTER TABLE accommodations
    ADD CONSTRAINT accommodations_slug_uq UNIQUE (slug),
    -- DC-20
    ADD CONSTRAINT accommodations_listing_mode_chk
        CHECK (listing_mode IN ('DIRECTORIO', 'SOLICITUD_HABILITADA')),
    ADD CONSTRAINT accommodations_verification_method_chk
        CHECK (verification_method IN ('SITIO_OFICIAL', 'CONTACTO_DIRECTO')),
    -- DC-21
    ADD CONSTRAINT accommodations_directory_url_chk
        CHECK (listing_mode <> 'DIRECTORIO' OR official_url IS NOT NULL),
    -- DC-22: un alojamiento real siempre tiene fuente y verificación
    ADD CONSTRAINT accommodations_real_verified_chk
        CHECK (is_demo OR (slug IS NOT NULL AND official_url IS NOT NULL AND source_url IS NOT NULL
                           AND verified_at IS NOT NULL AND verification_method IS NOT NULL)),
    -- DC-23 (D-EF-22): nunca solicitudes reales sin autorización documentada
    ADD CONSTRAINT accommodations_booking_authorized_chk
        CHECK (is_demo OR listing_mode <> 'SOLICITUD_HABILITADA' OR booking_authorization_ref IS NOT NULL),
    -- DC-24
    ADD CONSTRAINT accommodations_urls_chk
        CHECK ((official_url IS NULL OR official_url ~ '^https?://')
           AND (source_url IS NULL OR source_url ~ '^https?://'));

CREATE INDEX accommodations_listing_idx ON accommodations (listing_mode, locality);

-- D-EF-18: cola de investigación. Ninguna operación de la API la lee.
CREATE TABLE accommodation_candidates (
    id                   UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    dedupe_key           VARCHAR(250) NOT NULL CONSTRAINT accommodation_candidates_key_uq UNIQUE,
    name                 VARCHAR(200) NOT NULL,
    accommodation_type   VARCHAR(20)  NOT NULL CONSTRAINT accommodation_candidates_type_chk CHECK (accommodation_type IN
        ('HOTEL', 'POSADA', 'APARTAMENTO', 'CASA_VACACIONAL', 'OTRO', 'APARTAHOTEL', 'ALQUILER_TEMPORAL')),
    locality             VARCHAR(80)  NOT NULL,
    zone                 VARCHAR(120),
    source_url           VARCHAR(500),
    source_kind          VARCHAR(25)  NOT NULL CONSTRAINT accommodation_candidates_source_kind_chk CHECK (source_kind IN
        ('DIRECTORIO_HISTORICO', 'DIRECTORIO_PUBLICO', 'AGREGADOR', 'PRENSA', 'SITIO_OFICIAL', 'RED_SOCIAL', 'SIN_FUENTE', 'OTRO')),
    source_notes         TEXT,
    status               VARCHAR(15)  NOT NULL DEFAULT 'CANDIDATO' CONSTRAINT accommodation_candidates_status_chk CHECK (status IN
        ('CANDIDATO', 'EN_REVISION', 'VERIFICADO', 'PENDIENTE', 'DESCARTADO', 'PROMOVIDO')),
    collision_note       TEXT,
    collision_resolution TEXT,
    official_url         VARCHAR(500),
    verification_url     VARCHAR(500), -- página concreta en la que se comprobó (por defecto, official_url)
    verified_at          DATE,
    verification_method  VARCHAR(30)  CONSTRAINT accommodation_candidates_method_chk
        CHECK (verification_method IN ('SITIO_OFICIAL', 'CONTACTO_DIRECTO')),
    verified_zone        VARCHAR(120), -- zona tal como la publica la fuente oficial (la del CSV no se publica)
    evidence             TEXT,
    review_note          TEXT,
    reviewed_at          TIMESTAMPTZ,
    accommodation_id     UUID         REFERENCES accommodations (id),
    import_batch         VARCHAR(60)  NOT NULL,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT accommodation_candidates_urls_chk
        CHECK ((source_url IS NULL OR source_url ~ '^https?://')
           AND (official_url IS NULL OR official_url ~ '^https://')
           AND (verification_url IS NULL OR verification_url ~ '^https://')),
    -- DC-25
    CONSTRAINT accommodation_candidates_verified_chk CHECK (status NOT IN ('VERIFICADO', 'PROMOVIDO') OR
        (official_url IS NOT NULL AND verified_at IS NOT NULL AND verification_method IS NOT NULL
         AND evidence IS NOT NULL AND (collision_note IS NULL OR collision_resolution IS NOT NULL))),
    CONSTRAINT accommodation_candidates_promoted_chk CHECK ((status = 'PROMOVIDO') = (accommodation_id IS NOT NULL)),
    CONSTRAINT accommodation_candidates_reason_chk CHECK (status NOT IN ('PENDIENTE', 'DESCARTADO') OR review_note IS NOT NULL)
);

CREATE INDEX accommodation_candidates_status_idx ON accommodation_candidates (status);
CREATE INDEX accommodation_candidates_batch_idx  ON accommodation_candidates (import_batch);
