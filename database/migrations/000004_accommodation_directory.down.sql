-- Reversión de 000004 (SPEC-EF-04 §9). Borra los alojamientos reales del directorio
-- y la cola de candidatos. Si algún alojamiento real tiene solicitudes asociadas,
-- la FK de booking_requests hace FALLAR el DELETE y no se revierte nada.
DROP TABLE accommodation_candidates;

DELETE FROM accommodations WHERE NOT is_demo;

DROP INDEX accommodations_listing_idx;

ALTER TABLE accommodations
    DROP CONSTRAINT accommodations_urls_chk,
    DROP CONSTRAINT accommodations_booking_authorized_chk,
    DROP CONSTRAINT accommodations_real_verified_chk,
    DROP CONSTRAINT accommodations_directory_url_chk,
    DROP CONSTRAINT accommodations_verification_method_chk,
    DROP CONSTRAINT accommodations_listing_mode_chk,
    DROP CONSTRAINT accommodations_slug_uq,
    DROP COLUMN booking_authorization_ref,
    DROP COLUMN verification_method,
    DROP COLUMN verified_at,
    DROP COLUMN source_url,
    DROP COLUMN official_url,
    DROP COLUMN zone,
    DROP COLUMN locality,
    DROP COLUMN is_demo,
    DROP COLUMN listing_mode,
    DROP COLUMN slug;

-- Los tipos nuevos solo los usaban los alojamientos reales, ya borrados.
ALTER TABLE accommodations DROP CONSTRAINT accommodations_type_chk;
ALTER TABLE accommodations ADD CONSTRAINT accommodations_type_chk
    CHECK (accommodation_type IN ('HOTEL', 'POSADA', 'APARTAMENTO', 'CASA_VACACIONAL', 'OTRO'));
