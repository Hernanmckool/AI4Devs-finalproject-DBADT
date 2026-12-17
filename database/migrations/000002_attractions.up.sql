-- SPEC-EF-01 §5 (HU-001): catálogo de atractivos. Tablas 3.2–3.5 de data-model.md
-- con los tipos físicos de D-E2-06 y la atribución de imágenes de D-EF-12.

CREATE TABLE categories (
    id   UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    -- DC-03 / IX-02
    CONSTRAINT categories_slug_key UNIQUE (slug)
);

CREATE TABLE attractions (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(200) NOT NULL,
    -- El contrato declara description y location como texto no nulo (SPEC-EF-01 §5).
    description TEXT         NOT NULL,
    location    VARCHAR(300) NOT NULL,
    latitude    NUMERIC(9,6),
    longitude   NUMERIC(9,6),
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    -- DC-04
    CONSTRAINT attractions_latitude_chk  CHECK (latitude  BETWEEN -90  AND 90),
    CONSTRAINT attractions_longitude_chk CHECK (longitude BETWEEN -180 AND 180)
);

-- IX-13: catálogo público ordenado por nombre, solo activos
CREATE INDEX attractions_active_name_idx ON attractions (name, id) WHERE is_active;

CREATE TABLE attraction_categories (
    attraction_id UUID NOT NULL REFERENCES attractions (id) ON DELETE RESTRICT,
    category_id   UUID NOT NULL REFERENCES categories (id)  ON DELETE RESTRICT,
    -- DC-06
    PRIMARY KEY (attraction_id, category_id)
);

-- IX-04
CREATE INDEX attraction_categories_category_id_idx ON attraction_categories (category_id);

CREATE TABLE attraction_images (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    attraction_id UUID         NOT NULL REFERENCES attractions (id) ON DELETE RESTRICT,
    -- D-EF-11: ruta relativa al sitio o URL absoluta
    image_url     VARCHAR(500) NOT NULL,
    is_primary    BOOLEAN      NOT NULL DEFAULT FALSE,
    display_order INTEGER      NOT NULL DEFAULT 0,
    -- D-EF-12: atribución exigida por la licencia de la fotografía
    author        VARCHAR(200),
    license       VARCHAR(100),
    source_url    VARCHAR(500),
    -- DC-07
    CONSTRAINT attraction_images_display_order_chk CHECK (display_order >= 0)
);

-- DC-08 / IX-08: como máximo una imagen principal por atractivo
CREATE UNIQUE INDEX attraction_images_one_primary_idx ON attraction_images (attraction_id) WHERE is_primary;
-- IX-07
CREATE INDEX attraction_images_order_idx ON attraction_images (attraction_id, display_order);
