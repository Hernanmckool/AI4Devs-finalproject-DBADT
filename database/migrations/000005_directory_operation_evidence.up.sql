-- SPEC-EF-04 §6, criterio 5 (D-EF-25): la fecha de modificación de un sitio no prueba
-- que el establecimiento funcione. Un candidato VERIFICADO o PROMOVIDO debe citar una
-- publicación independiente y reciente que lo muestre operando. Migración aditiva.

ALTER TABLE accommodation_candidates
    ADD COLUMN operation_url  TEXT,
    ADD COLUMN operation_date DATE,
    ADD CONSTRAINT accommodation_candidates_operation_url_chk
        CHECK (operation_url IS NULL OR operation_url ~ '^https://');

-- NOT VALID: se exige en toda fila nueva o modificada desde ahora. En una base creada
-- desde cero no hay filas previas; en una que ya tenga candidatos de 000004, el
-- siguiente `accommodations-directory review` los regulariza (o los retira) y el
-- informe `report` lista los publicados que aún no la cumplen.
ALTER TABLE accommodation_candidates
    ADD CONSTRAINT accommodation_candidates_operation_chk
        CHECK (status NOT IN ('VERIFICADO', 'PROMOVIDO')
               OR (operation_url IS NOT NULL AND operation_date IS NOT NULL)) NOT VALID;
