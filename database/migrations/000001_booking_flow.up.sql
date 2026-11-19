-- SPEC-E2-01 / D-E2-05: subconjunto mínimo del modelo (3 de 15 tablas) para el flujo
-- de solicitud de reserva. Restricciones DC-04, DC-05, DC-09 a DC-13 de data-model.md.
-- gen_random_uuid() es nativo desde PostgreSQL 13.

CREATE TABLE accommodations (
    id                 UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name               VARCHAR(200) NOT NULL,
    accommodation_type VARCHAR(20)  NOT NULL
        CONSTRAINT accommodations_type_chk
        CHECK (accommodation_type IN ('HOTEL', 'POSADA', 'APARTAMENTO', 'CASA_VACACIONAL', 'OTRO')),
    description        TEXT,
    address            VARCHAR(300),
    latitude           NUMERIC(9,6) CONSTRAINT accommodations_latitude_chk  CHECK (latitude  BETWEEN -90  AND 90),
    longitude          NUMERIC(9,6) CONSTRAINT accommodations_longitude_chk CHECK (longitude BETWEEN -180 AND 180),
    contact            VARCHAR(300),
    is_active          BOOLEAN      NOT NULL DEFAULT TRUE
);

-- IX-09
CREATE INDEX accommodations_type_idx ON accommodations (accommodation_type);

CREATE TABLE tours (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name             VARCHAR(200) NOT NULL,
    description      TEXT,
    itinerary        TEXT,
    duration_minutes INTEGER      CONSTRAINT tours_duration_chk CHECK (duration_minutes > 0),
    meeting_point    VARCHAR(300),
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE
);

CREATE TABLE booking_requests (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    accommodation_id UUID         REFERENCES accommodations (id),
    tour_id          UUID         REFERENCES tours (id),
    contact_name     VARCHAR(200) NOT NULL,
    contact_email    VARCHAR(254) NOT NULL,
    contact_phone    VARCHAR(30),
    start_date       DATE         NOT NULL,
    end_date         DATE,
    people_count     INTEGER      NOT NULL,
    observations     TEXT,
    status           VARCHAR(10)  NOT NULL DEFAULT 'PENDING',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),

    -- DC-10: exactamente un servicio
    CONSTRAINT booking_requests_one_service_chk CHECK (
        (accommodation_id IS NOT NULL AND tour_id IS NULL) OR
        (accommodation_id IS NULL AND tour_id IS NOT NULL)
    ),
    -- DC-11
    CONSTRAINT booking_requests_people_chk CHECK (people_count > 0),
    -- DC-12: alojamiento con salida posterior; tour sin salida
    CONSTRAINT booking_requests_dates_chk CHECK (
        (accommodation_id IS NOT NULL AND end_date IS NOT NULL AND end_date > start_date) OR
        (tour_id IS NOT NULL AND end_date IS NULL)
    ),
    -- DC-13
    CONSTRAINT booking_requests_status_chk CHECK (status IN ('PENDING', 'CONFIRMED', 'REJECTED'))
);

-- IX-10
CREATE INDEX booking_requests_status_idx           ON booking_requests (status);
CREATE INDEX booking_requests_created_at_idx       ON booking_requests (created_at);
CREATE INDEX booking_requests_accommodation_id_idx ON booking_requests (accommodation_id);
CREATE INDEX booking_requests_tour_id_idx          ON booking_requests (tour_id);
