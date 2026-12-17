-- SPEC-EF-02 §3.2 / TICKET-003 / data-model.md §3.1: cuentas de usuario.
-- En el MVP solo se crean cuentas ADMIN con `make admin-create` (D-EF-01);
-- no hay registro público. DC-02: role en {TOURIST, ADMIN}.

CREATE TABLE users (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(200),
    email         VARCHAR(254) NOT NULL
        CONSTRAINT users_email_key UNIQUE
        CONSTRAINT users_email_lower_chk CHECK (email = lower(email)),
    password_hash VARCHAR(100),
    role          VARCHAR(10)  NOT NULL DEFAULT 'TOURIST'
        CONSTRAINT users_role_chk CHECK (role IN ('TOURIST', 'ADMIN')),
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
