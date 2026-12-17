-- Atractivos REALES de Barquisimeto y alrededores (D-EF-06, SPEC-EF-01 §6).
-- Descripciones redactadas por el proyecto a partir de las fuentes registradas en
-- docs/data/attractions-sources.md. Sin coordenadas: no se publican sin verificar.
-- Fotografías de Wikimedia Commons con su atribución (D-EF-07, D-EF-12).
-- Idempotente: puede ejecutarse varias veces.

INSERT INTO categories (id, name, slug) VALUES
    ('e0d25cd2-4774-4611-8756-bc208bd78273', 'Cultural', 'cultural'),
    ('20b4ad91-4f81-45e0-bad6-83f4152369a8', 'Deportivo', 'deportivo'),
    ('6f353571-9803-478b-803d-ce075518741f', 'Entretenimiento', 'entretenimiento'),
    ('31a61828-4fd8-401d-b921-dc424c195d67', 'Gastronómico', 'gastronomico'),
    ('26308107-f6a8-4777-8f28-627f4bd1d385', 'Histórico', 'historico'),
    ('a4f1403e-b6bd-42ee-b9a8-eaa09099c622', 'Naturaleza', 'naturaleza'),
    ('b72591a1-6ab8-4429-9373-93c2b0d5df24', 'Religioso', 'religioso')
ON CONFLICT (id) DO NOTHING;

INSERT INTO attractions (id, name, description, location, is_active) VALUES
    ('ae34319c-1dc9-4822-a93a-51847b41d6f3', 'Obelisco de Barquisimeto',
     'Torre de 75 metros de altura construida en 1952 para conmemorar los 400 años de la fundación de la ciudad. Es uno de los íconos más representativos del estado Lara y tiene ascensor interno y un reloj en su parte superior.',
     'Oeste de Barquisimeto', TRUE),
    ('ceb83802-cf41-412f-a47f-2dbd5c7c31b0', 'Catedral Metropolitana de Barquisimeto',
     'Catedral de Nuestra Señora del Carmen, obra de Jahn Bergkamp terminada en 1968 y consagrada en 1969. Tiene forma de paraboloide hiperbólico, con dos alas unidas por una torre central y un techo de paneles de acrílico, y fue una obra de ingeniería avanzada para su época.',
     'Avenida Venezuela entre avenida Simón Rodríguez y calle 30, Barquisimeto', TRUE),
    ('c76469e3-5ba4-4774-80d6-6406bb1a75f1', 'Flor de Venezuela',
     'Estructura del arquitecto Fruto Vivas con 16 pétalos que pueden abrirse y cerrarse, inspirada en los tepuyes y en la orquídea, flor nacional de Venezuela. Representó al país en la Exposición Universal de Hannover 2000 y fue inaugurada en Barquisimeto en 2008.',
     'Triángulo del Este, Barquisimeto', TRUE),
    ('bdb77ac7-94ad-4b00-a0c8-bb800652f6d7', 'Monumento al Sol Naciente',
     'Obra del artista plástico Carlos Cruz-Diez creada en 1989, también conocida como Redoma al Sol Naciente. Se encuentra en una de las intersecciones de la avenida Libertador.',
     'Avenida Libertador, frente al Complejo Ferial de Barquisimeto', TRUE),
    ('9d648e9c-a1da-4c3e-84f4-0c2c8073b061', 'Iglesia de Santa Rosa, santuario de la Divina Pastora',
     'Templo católico que alberga a la Divina Pastora, una de las advocaciones marianas más seguidas de Venezuela. Cada 14 de enero parte desde aquí la procesión que lleva la imagen hasta la Catedral de Barquisimeto.',
     'Santa Rosa, al este de Barquisimeto', TRUE),
    ('bc9f067d-3465-43c9-9fed-a43a5093bed2', 'Museo de Barquisimeto',
     'Museo creado en 1982 para preservar y difundir la memoria histórica y cultural de la ciudad. Funciona en el antiguo Hospital de la Caridad, un edificio neoclásico construido entre 1878 y 1917, con la Capilla de San Miguel en su patio interior.',
     'Casco histórico de Barquisimeto', TRUE),
    ('851a0c56-1ebe-424c-871a-5d5c799cd52a', 'Teatro Juares',
     'Primera sala de espectáculos del estado Lara, inaugurada en 1905 como Teatro Municipal. Desde 1912 lleva el nombre de Juares.',
     'Carrera 19 con calle 25, centro de Barquisimeto', TRUE),
    ('0f6bce57-4404-4ce3-b267-bd71e171a507', 'Parque Zoológico y Botánico Bararida',
     'Zoológico de referencia nacional que también exhibe una colección de árboles autóctonos y del extranjero. Funciona como servicio descentralizado adscrito a la Gobernación del estado Lara.',
     'Barquisimeto', TRUE),
    ('96646f7c-a3f1-46ed-a303-8bf64886fcdc', 'Estadio Antonio Herrera Gutiérrez',
     'Estadio multiusos dedicado principalmente al béisbol y sede de los Cardenales de Lara. Tiene capacidad para 20 450 espectadores.',
     'Barquisimeto', TRUE),
    ('d51284d0-bedb-4dd8-b892-4415209642bc', 'Parque Nacional Terepaima',
     'Parque nacional decretado en 1976 para proteger los recursos hídricos y la biodiversidad de la región. Abarca 18 971 hectáreas y en sus zonas altas predomina la selva nublada.',
     'Al sureste de Barquisimeto, estados Lara y Portuguesa', TRUE),
    ('df8037e3-9550-4287-a078-ac71a5140283', 'Plaza Bolívar de Barquisimeto',
     'Plaza del casco histórico situada junto a la iglesia de la Inmaculada Concepción y la sede del gobierno municipal de Iribarren. Ocupa un espacio donde antes había viviendas derrumbadas por el terremoto de 1812.',
     'Entre calles 25 y 26 y carreras 16 y 17, casco histórico de Barquisimeto', TRUE)
ON CONFLICT (id) DO NOTHING;

INSERT INTO attraction_categories (attraction_id, category_id) VALUES
    ('ae34319c-1dc9-4822-a93a-51847b41d6f3', '26308107-f6a8-4777-8f28-627f4bd1d385'),
    ('ae34319c-1dc9-4822-a93a-51847b41d6f3', 'e0d25cd2-4774-4611-8756-bc208bd78273'),
    ('ceb83802-cf41-412f-a47f-2dbd5c7c31b0', 'b72591a1-6ab8-4429-9373-93c2b0d5df24'),
    ('ceb83802-cf41-412f-a47f-2dbd5c7c31b0', 'e0d25cd2-4774-4611-8756-bc208bd78273'),
    ('c76469e3-5ba4-4774-80d6-6406bb1a75f1', 'e0d25cd2-4774-4611-8756-bc208bd78273'),
    ('bdb77ac7-94ad-4b00-a0c8-bb800652f6d7', 'e0d25cd2-4774-4611-8756-bc208bd78273'),
    ('9d648e9c-a1da-4c3e-84f4-0c2c8073b061', 'b72591a1-6ab8-4429-9373-93c2b0d5df24'),
    ('9d648e9c-a1da-4c3e-84f4-0c2c8073b061', '26308107-f6a8-4777-8f28-627f4bd1d385'),
    ('bc9f067d-3465-43c9-9fed-a43a5093bed2', 'e0d25cd2-4774-4611-8756-bc208bd78273'),
    ('bc9f067d-3465-43c9-9fed-a43a5093bed2', '26308107-f6a8-4777-8f28-627f4bd1d385'),
    ('851a0c56-1ebe-424c-871a-5d5c799cd52a', 'e0d25cd2-4774-4611-8756-bc208bd78273'),
    ('851a0c56-1ebe-424c-871a-5d5c799cd52a', '6f353571-9803-478b-803d-ce075518741f'),
    ('0f6bce57-4404-4ce3-b267-bd71e171a507', 'a4f1403e-b6bd-42ee-b9a8-eaa09099c622'),
    ('0f6bce57-4404-4ce3-b267-bd71e171a507', '6f353571-9803-478b-803d-ce075518741f'),
    ('96646f7c-a3f1-46ed-a303-8bf64886fcdc', '20b4ad91-4f81-45e0-bad6-83f4152369a8'),
    ('d51284d0-bedb-4dd8-b892-4415209642bc', 'a4f1403e-b6bd-42ee-b9a8-eaa09099c622'),
    ('df8037e3-9550-4287-a078-ac71a5140283', '26308107-f6a8-4777-8f28-627f4bd1d385')
ON CONFLICT DO NOTHING;

INSERT INTO attraction_images (id, attraction_id, image_url, is_primary, display_order, author, license, source_url) VALUES
    ('7752d101-b64b-44b2-a059-b98d706e5105', 'ae34319c-1dc9-4822-a93a-51847b41d6f3', '/images/attractions/obelisco-de-barquisimeto.webp', TRUE, 0,
     'Miguel Ahiezer Salcedo', 'CC BY-SA 3.0', 'https://commons.wikimedia.org/wiki/File:Obelisco_de_barquisimeto_vista_frontal.jpg'),
    ('3638e7d5-d332-4ddb-966a-403c8e827ba3', 'ceb83802-cf41-412f-a47f-2dbd5c7c31b0', '/images/attractions/catedral-de-barquisimeto.webp', TRUE, 0,
     'Rube96pinto', 'CC BY-SA 4.0', 'https://commons.wikimedia.org/wiki/File:Santa_Iglesia_Catedral_Metropolitana,_Catedral_de_Barquisimeto.jpg'),
    ('da1a69b8-2141-4ae6-8807-8e4b9aba09ca', 'c76469e3-5ba4-4774-80d6-6406bb1a75f1', '/images/attractions/flor-de-venezuela.webp', TRUE, 0,
     'Miguel Ahiezer Salcedo', 'CC BY-SA 3.0', 'https://commons.wikimedia.org/wiki/File:Flor_de_Venezuela_(Barquisimeto).jpg'),
    ('e8693f9d-55cf-4c44-81b3-34e538a50e99', 'bdb77ac7-94ad-4b00-a0c8-bb800652f6d7', '/images/attractions/monumento-al-sol-naciente.webp', TRUE, 0,
     'Jesús David Ríos', 'CC BY-SA 2.0', 'https://commons.wikimedia.org/wiki/File:Redoma_del_Sol.jpg'),
    ('0b2b87c6-ec7c-4f62-8342-4815c3f1df45', '9d648e9c-a1da-4c3e-84f4-0c2c8073b061', '/images/attractions/iglesia-de-santa-rosa.webp', TRUE, 0,
     'José Ocanto', 'CC BY-SA 4.0', 'https://commons.wikimedia.org/wiki/File:Iglesia_del_pueblo_de_Santa_Rosa_1.jpg'),
    ('cf0be9de-4725-4d3b-ac05-d897471737cf', 'bc9f067d-3465-43c9-9fed-a43a5093bed2', '/images/attractions/museo-de-barquisimeto.webp', TRUE, 0,
     'Rodolfo pimentel', 'CC BY-SA 4.0', 'https://commons.wikimedia.org/wiki/File:Museo_de_Barquisimeto_fachada.jpg'),
    ('8f56b74a-8fbd-4a24-a283-8f67e630d5aa', '851a0c56-1ebe-424c-871a-5d5c799cd52a', '/images/attractions/teatro-juares.webp', TRUE, 0,
     'Wilfredo Rodríguez (Wilfredor)', 'CC BY-SA 3.0', 'https://commons.wikimedia.org/wiki/File:Teatro_Juares.jpg'),
    ('85bbf3a7-37ee-459b-8554-e724915da2f8', '96646f7c-a3f1-46ed-a303-8bf64886fcdc', '/images/attractions/estadio-antonio-herrera-gutierrez.webp', TRUE, 0,
     'Rodolfo pimentel', 'CC BY-SA 4.0', 'https://commons.wikimedia.org/wiki/File:Estadio_Don_Antonio_Herrera_Guti%C3%A9rrez1.jpg'),
    ('70827577-0cf8-41bf-abb8-8409ce84cf81', 'd51284d0-bedb-4dd8-b892-4415209642bc', '/images/attractions/parque-nacional-terepaima.webp', TRUE, 0,
     'Johnny Marchan A.', 'CC BY-SA 4.0', 'https://commons.wikimedia.org/wiki/File:Parque_Nacional_Terepaima.jpg'),
    ('f95a426e-dbec-4ace-893e-fc246462a12c', 'df8037e3-9550-4287-a078-ac71a5140283', '/images/attractions/plaza-bolivar-de-barquisimeto.webp', TRUE, 0,
     'Gamaliel Cuicas', 'CC BY-SA 4.0', 'https://commons.wikimedia.org/wiki/File:Plaza_Bol%C3%ADvar_de_Barquisimeto.jpg')
ON CONFLICT (id) DO NOTHING;
