-- ============================================================
-- 006_create_gameplan.up.sql
-- Schema: gameplan
-- Plany walki per pozycja — łańcuchy A → jeśli B → to C.
-- ============================================================

CREATE TABLE gameplan.plans (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    position_id UUID        NOT NULL REFERENCES catalog.positions (id) ON DELETE CASCADE,
    title       TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- User może mieć wiele planów na tę samą pozycję
    -- ale każdy musi mieć unikalny tytuł
    CONSTRAINT uq_plan_user_position_title UNIQUE (user_id, position_id, title)
);

CREATE TRIGGER trg_plans_updated_at
    BEFORE UPDATE ON gameplan.plans
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE INDEX idx_plans_user_id     ON gameplan.plans (user_id);
CREATE INDEX idx_plans_position_id ON gameplan.plans (position_id);

-- ------------------------------------------------------------
-- gameplan.nodes
-- Jeden node = jeden łańcuch decyzyjny:
--
--   technique_a  →  "Hip Bump Sweep"          (primary intent)
--   condition_b  →  "jeśli opponent postawił rękę"  (trigger)
--   technique_c  →  "Kimura"                  (chain action)
-- ------------------------------------------------------------
CREATE TABLE gameplan.nodes (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id        UUID NOT NULL REFERENCES gameplan.plans (id) ON DELETE CASCADE,

    -- Kolejność węzłów w ramach planu (1, 2, 3...)
    node_order     INT  NOT NULL DEFAULT 1,

    -- Node A: technika którą atakujesz jako pierwsza
    technique_a_id UUID NOT NULL REFERENCES catalog.techniques (id) ON DELETE CASCADE,

    -- Node B: warunek tekstowy — co robi opponent
    condition_b    TEXT NOT NULL,

    -- Node C: technika którą przechodzisz gdy warunek zachodzi
    technique_c_id UUID NOT NULL REFERENCES catalog.techniques (id) ON DELETE CASCADE,

    CONSTRAINT uq_node_plan_order UNIQUE (plan_id, node_order)
);

CREATE INDEX idx_nodes_plan_id ON gameplan.nodes (plan_id);
