-- ============================================================
-- 001_create_schemas.up.sql
-- Tworzy wszystkie schematy i współdzielone funkcje pomocnicze.
-- Musi być uruchomiony jako PIERWSZY.
-- ============================================================

-- Schematy aplikacji
CREATE SCHEMA IF NOT EXISTS auth;        -- konta użytkowników
CREATE SCHEMA IF NOT EXISTS catalog;     -- globalna baza technik i pozycji
CREATE SCHEMA IF NOT EXISTS training;    -- logowanie treningów
CREATE SCHEMA IF NOT EXISTS progress;    -- postęp użytkownika
CREATE SCHEMA IF NOT EXISTS gameplan;    -- plany walki

-- ============================================================
-- Shared utility: automatyczna aktualizacja updated_at
-- Funkcja żyje w public bo jest współdzielona przez wszystkie schematy
-- ============================================================
CREATE OR REPLACE FUNCTION public.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
