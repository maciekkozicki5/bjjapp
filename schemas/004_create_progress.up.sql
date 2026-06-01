-- ============================================================
-- 004_create_progress.up.sql
-- Schema: progress
-- Postęp usera w każdej technice.
-- ============================================================

CREATE TABLE progress.user_technique_mastery (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID        NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    technique_id  UUID        NOT NULL REFERENCES catalog.techniques (id) ON DELETE CASCADE,

    -- Trzy stany mastery zgodnie ze specyfikacją:
    -- concept   → wiem jak to działa, obejrzałem tutorial
    -- drilled   → ćwiczyłem statycznie z partnerem
    -- mat_legal → trafiłem na żywym, opierającym się oponencie
    mastery_state TEXT        NOT NULL DEFAULT 'concept'
                              CHECK (mastery_state IN ('concept','drilled','mat_legal')),

    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Jeden rekord mastery per user per technika
    CONSTRAINT uq_mastery_user_technique UNIQUE (user_id, technique_id)
);

CREATE TRIGGER trg_mastery_updated_at
    BEFORE UPDATE ON progress.user_technique_mastery
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE INDEX idx_mastery_user_id      ON progress.user_technique_mastery (user_id);
CREATE INDEX idx_mastery_technique_id ON progress.user_technique_mastery (technique_id);
CREATE INDEX idx_mastery_state        ON progress.user_technique_mastery (user_id, mastery_state);
