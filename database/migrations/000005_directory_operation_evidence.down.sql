-- Revierte 000005. Solo quita columnas de evidencia del registro de candidatos;
-- no toca alojamientos ni solicitudes.
ALTER TABLE accommodation_candidates
    DROP CONSTRAINT IF EXISTS accommodation_candidates_operation_chk,
    DROP CONSTRAINT IF EXISTS accommodation_candidates_operation_url_chk,
    DROP COLUMN IF EXISTS operation_date,
    DROP COLUMN IF EXISTS operation_url;
