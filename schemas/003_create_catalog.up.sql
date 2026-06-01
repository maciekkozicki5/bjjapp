-- ============================================================
-- 003_create_catalog.up.sql
-- Schema: catalog
-- Globalna baza technik i pozycji — ta sama dla wszystkich userów.
-- Tylko adminzy mogą tu pisać, userzy tylko czytają.
-- ============================================================

-- ------------------------------------------------------------
-- catalog.positions
-- Trzypoziomowa hierarchia:
--   level 1 → Pillar:       Standing | Ground
--   level 2 → Position:     Half Guard | Mount | Side Control...
--   level 3 → Sub-position: Bottom Half Guard | Top Half Guard...
-- ------------------------------------------------------------
CREATE TABLE catalog.positions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- NULL tylko dla pozycji level 1 (Pillar)
    parent_id     UUID        REFERENCES catalog.positions (id) ON DELETE CASCADE,

    name          TEXT        NOT NULL,
    pillar        TEXT        NOT NULL
                              CHECK (pillar IN ('standing','ground')),
    gi_nogi       TEXT        NOT NULL DEFAULT 'both'
                              CHECK (gi_nogi IN ('gi','nogi','both')),
    level         INT         NOT NULL CHECK (level IN (1, 2, 3)),
    display_order INT         NOT NULL DEFAULT 0,

    -- Level 1 nie może mieć rodzica, level 2-3 musi go mieć
    CONSTRAINT chk_parent_required CHECK (
        (level = 1 AND parent_id IS NULL) OR
        (level > 1 AND parent_id IS NOT NULL)
    )
);

CREATE INDEX idx_positions_parent_id ON catalog.positions (parent_id);
CREATE INDEX idx_positions_pillar    ON catalog.positions (pillar);
CREATE INDEX idx_positions_level     ON catalog.positions (level);

-- ------------------------------------------------------------
-- catalog.techniques
-- Techniki przypisane do sub-pozycji (level 3).
-- Każda technika jest globalna — wszyscy userzy ją widzą.
-- ------------------------------------------------------------
CREATE TABLE catalog.techniques (
    id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    position_id           UUID        NOT NULL
                                      REFERENCES catalog.positions (id) ON DELETE CASCADE,
    name                  TEXT        NOT NULL,
    description           TEXT,
    gi_nogi               TEXT        NOT NULL DEFAULT 'both'
                                      CHECK (gi_nogi IN ('gi','nogi','both')),
    youtube_url           TEXT,
    youtube_timestamp_sec INT         CHECK (youtube_timestamp_sec >= 0),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_techniques_position_id ON catalog.techniques (position_id);
CREATE INDEX idx_techniques_gi_nogi     ON catalog.techniques (gi_nogi);
