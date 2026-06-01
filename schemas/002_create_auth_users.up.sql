-- ============================================================
-- 002_create_auth_users.up.sql
-- Schema: auth
-- Konta użytkowników, uwierzytelnianie, subskrypcja.
-- ============================================================

CREATE TABLE auth.users (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email               TEXT        NOT NULL UNIQUE,
    password_hash       TEXT        NOT NULL,
    age                 INT         CHECK (age >= 5 AND age <= 120),

    -- Pas i belki jako oddzielne pola — biały 4 belki
    -- to zupełnie inna historia niż świeży niebieski
    belt_rank           TEXT        NOT NULL DEFAULT 'white'
                                    CHECK (belt_rank IN (
                                        'white','blue','purple','brown','black'
                                    )),
    stripes             INT         NOT NULL DEFAULT 0
                                    CHECK (stripes >= 0 AND stripes <= 4),

    academy             TEXT,
    weight_kg           NUMERIC(5,2) CHECK (weight_kg > 0),

    -- Preferencja stylu wpływa na domyślne filtrowanie technik
    preferred_style     TEXT        NOT NULL DEFAULT 'both'
                                    CHECK (preferred_style IN ('gi','nogi','both')),

    -- Placeholder na monetyzację — zmiana z 'free' na 'premium'
    -- nie wymaga zmiany schematu
    subscription_status TEXT        NOT NULL DEFAULT 'free'
                                    CHECK (subscription_status IN ('free','premium')),

    email_verified      BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Trigger: auto updated_at
CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON auth.users
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- Indeks: wyszukiwanie przy logowaniu (case-insensitive)
CREATE UNIQUE INDEX idx_users_email_lower
    ON auth.users (LOWER(email));
