-- Datos SINTÉTICOS de prueba (SPEC-E2-01 §4). Nombres ficticios; no representan
-- establecimientos reales. Idempotente: puede ejecutarse varias veces.
-- SPEC-EF-04 (D-EF-21): is_demo = TRUE los identifica como demostración; modalidad
-- SOLICITUD_HABILITADA por defecto, como antes.

INSERT INTO accommodations (id, name, accommodation_type, description, address, latitude, longitude, contact, is_active, is_demo, locality) VALUES
    ('8f7a2e41-1c99-4fd0-9b2c-87d9b10a6e13', 'Hotel Crepúsculo Demo', 'HOTEL',
     'Hotel ficticio de prueba cercano al centro.', 'Av. de Prueba 123, Barquisimeto', 10.067000, -69.322000, 'contacto@hotel-demo.example', TRUE, TRUE, 'Barquisimeto'),
    ('3c1d5b7e-2a4f-4e8b-9c6d-1f2e3a4b5c6d', 'Posada Cardenalito Demo', 'POSADA',
     'Posada ficticia de prueba con ambiente familiar.', 'Calle Ejemplo 45, Barquisimeto', 10.060000, -69.330000, 'contacto@posada-demo.example', TRUE, TRUE, 'Barquisimeto'),
    ('5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b', 'Apartamento Cerro Demo (inactivo)', 'APARTAMENTO',
     'Alojamiento ficticio desactivado: no admite solicitudes nuevas.', 'Sector Demo, Barquisimeto', NULL, NULL, NULL, FALSE, TRUE, 'Barquisimeto')
ON CONFLICT (id) DO NOTHING;

INSERT INTO tours (id, name, description, itinerary, duration_minutes, meeting_point, is_active) VALUES
    ('a2b4569c-15d3-49c7-b6fa-980c35e0ab12', 'Tour Centro Histórico Demo',
     'Tour ficticio de prueba.', 'Recorrido descriptivo de ejemplo.', 120, 'Punto de encuentro de prueba', TRUE)
ON CONFLICT (id) DO NOTHING;
