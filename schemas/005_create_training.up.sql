-- ============================================================
-- 005_create_training.up.sql
-- Schema: training
-- Logowanie treningów, wpisów i partnerów sparingowych.
-- ============================================================

-- ------------------------------------------------------------
-- training.sparring_partners
-- Lista partnerów treningowych per user.
-- ------------------------------------------------------------
CREATE TABLE training.sparring_partners (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    academy    TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Ten sam partner nie może być dodany dwa razy przez tego samego usera
    CONSTRAINT uq_partner_user_name UNIQUE (user_id, name)
);

CREATE INDEX idx_partners_user_id ON training.sparring_partners (user_id);

-- ------------------------------------------------------------
-- training.sessions
-- Jedna sesja = jeden trening.
-- ------------------------------------------------------------
CREATE TABLE training.sessions (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    session_date DATE        NOT NULL DEFAULT CURRENT_DATE,
    mode         TEXT        NOT NULL CHECK (mode IN ('gi','nogi')),
    context      TEXT        NOT NULL CHECK (context IN (
                                 'class','sparring','open_mat','seminar'
                             )),
    notes        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indeks: historia treningów od najnowszej
CREATE INDEX idx_sessions_user_date
    ON training.sessions (user_id, session_date DESC);

-- ------------------------------------------------------------
-- training.entries
-- Co się wydarzyło w trakcie sesji.
--
-- entry_type:
--   hit           → trafiłeś technikę na żywym oponencie ✓
--   tapped_out    → odklepałeś kogoś submission
--   got_tapped    → ktoś Cię odklepał
--   lost_position → straciłeś dominującą pozycję
--   escaped       → uciekłeś ze złej pozycji
-- ------------------------------------------------------------
CREATE TABLE training.entries (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id   UUID        NOT NULL
                             REFERENCES training.sessions (id) ON DELETE CASCADE,
    entry_type   TEXT        NOT NULL
                             CHECK (entry_type IN (
                                 'hit',
                                 'tapped_out',
                                 'got_tapped',
                                 'lost_position',
                                 'escaped'
                             )),

    -- Nullable: nie każdy wpis musi mieć technikę (np. lost_position bez konkretnej techniki)
    technique_id UUID        REFERENCES catalog.techniques (id) ON DELETE SET NULL,

    -- Nullable: możesz zalogować co się stało bez przypisywania do pozycji
    position_id  UUID        REFERENCES catalog.positions (id) ON DELETE SET NULL,

    -- Nullable: możesz zalogować wpis bez konkretnego partnera
    partner_id   UUID        REFERENCES training.sparring_partners (id) ON DELETE SET NULL,

    note         TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_entries_session_id   ON training.entries (session_id);
CREATE INDEX idx_entries_partner_id   ON training.entries (partner_id);
CREATE INDEX idx_entries_technique_id ON training.entries (technique_id);
CREATE INDEX idx_entries_type         ON training.entries (session_id, entry_type);

-- ------------------------------------------------------------
-- Trigger: entry_type = 'hit' → auto mat_legal w progress
--
-- Gdy user zaloguje udane trafienie techniki, baza sama
-- aktualizuje jego mastery bez żadnej logiki w Go.
-- ------------------------------------------------------------
CREATE OR REPLACE FUNCTION training.auto_update_mastery()
RETURNS TRIGGER AS $$
DECLARE
    v_user_id UUID;
BEGIN
    IF NEW.entry_type = 'hit' AND NEW.technique_id IS NOT NULL THEN

        SELECT user_id INTO v_user_id
        FROM training.sessions
        WHERE id = NEW.session_id;

        INSERT INTO progress.user_technique_mastery (user_id, technique_id, mastery_state)
        VALUES (v_user_id, NEW.technique_id, 'mat_legal')
        ON CONFLICT (user_id, technique_id)
        DO UPDATE SET
            mastery_state = 'mat_legal',
            updated_at    = NOW()
        -- Nie cofaj mastery jeśli już jest na wyższym poziomie
        -- (teoretycznie mat_legal to max, ale zabezpieczenie na przyszłość)
        WHERE progress.user_technique_mastery.mastery_state != 'mat_legal';

    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_auto_mastery
    AFTER INSERT ON training.entries
    FOR EACH ROW EXECUTE FUNCTION training.auto_update_mastery();
