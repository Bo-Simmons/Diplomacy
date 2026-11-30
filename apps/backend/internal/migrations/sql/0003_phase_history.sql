ALTER TABLE phases
    ADD CONSTRAINT phase_stage CHECK (stage IN ('open_for_input', 'input_locked', 'resolving', 'resolved_revealed', 'closed')),
    ADD COLUMN retreats_required BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE game_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_id BIGINT NOT NULL,
    phase_number INTEGER NOT NULL,
    kind TEXT NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (game_id, phase_number) REFERENCES phases
);
CREATE INDEX game_events_chronology ON game_events (game_id, id);

CREATE TABLE phase_snapshots (
    game_id BIGINT NOT NULL,
    phase_number INTEGER NOT NULL,
    position JSONB NOT NULL,
    PRIMARY KEY (game_id, phase_number),
    FOREIGN KEY (game_id, phase_number) REFERENCES phases
);

-- Phase 2 games have an opening position but no event log yet.
INSERT INTO game_events (game_id, phase_number, kind, recorded_at)
SELECT id, 1, 'phase.open_for_input', created_at FROM games;
