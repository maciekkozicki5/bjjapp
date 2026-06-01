-- ============================================================
-- 007_create_roles.up.sql
-- Role i uprawnienia — kto może co robić w której schemacie.
--
-- Dwie role aplikacyjne:
--   rolldex_api  → serwer Go, pełny dostęp do danych usera
--   rolldex_seed → skrypty seedujące catalog (tylko admin)
-- ============================================================

-- ------------------------------------------------------------
-- Tworzymy role (IF NOT EXISTS żeby migracja była idempotentna)
-- ------------------------------------------------------------
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'rolldex_api') THEN
        CREATE ROLE rolldex_api LOGIN PASSWORD 'CHANGE_ME_IN_ENV';
    END IF;
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'rolldex_seed') THEN
        CREATE ROLE rolldex_seed LOGIN PASSWORD 'CHANGE_ME_IN_ENV';
    END IF;
END
$$;

-- ------------------------------------------------------------
-- rolldex_api: serwer Go
-- Czyta katalog, zarządza danymi userów
-- ------------------------------------------------------------

-- catalog: tylko odczyt (techniki i pozycje są globalne, nie zmienia ich user)
GRANT USAGE ON SCHEMA catalog TO rolldex_api;
GRANT SELECT ON ALL TABLES IN SCHEMA catalog TO rolldex_api;
ALTER DEFAULT PRIVILEGES IN SCHEMA catalog
    GRANT SELECT ON TABLES TO rolldex_api;

-- auth, training, progress, gameplan: pełny CRUD
GRANT USAGE ON SCHEMA auth, training, progress, gameplan TO rolldex_api;
GRANT SELECT, INSERT, UPDATE, DELETE
    ON ALL TABLES IN SCHEMA auth, training, progress, gameplan
    TO rolldex_api;
ALTER DEFAULT PRIVILEGES IN SCHEMA auth, training, progress, gameplan
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO rolldex_api;

-- ------------------------------------------------------------
-- rolldex_seed: skrypty seedujące bazę technik i pozycji
-- Tylko zapis do katalogu, nic więcej
-- ------------------------------------------------------------
GRANT USAGE ON SCHEMA catalog TO rolldex_seed;
GRANT SELECT, INSERT, UPDATE, DELETE
    ON ALL TABLES IN SCHEMA catalog TO rolldex_seed;
ALTER DEFAULT PRIVILEGES IN SCHEMA catalog
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO rolldex_seed;

-- ------------------------------------------------------------
-- Żadna rola nie ma dostępu do public poza funkcją set_updated_at
-- ------------------------------------------------------------
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.set_updated_at() TO rolldex_api;
