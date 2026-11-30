CREATE TABLE order_drafts (
    game_id BIGINT NOT NULL,
    phase_number INTEGER NOT NULL,
    seat_id BIGINT NOT NULL,
    orders JSONB NOT NULL,
    PRIMARY KEY (game_id, phase_number, seat_id),
    FOREIGN KEY (game_id, phase_number) REFERENCES phases,
    FOREIGN KEY (game_id, seat_id) REFERENCES seats
);

CREATE TABLE order_submissions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_id BIGINT NOT NULL,
    phase_number INTEGER NOT NULL,
    seat_id BIGINT NOT NULL,
    orders JSONB NOT NULL,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (game_id, phase_number) REFERENCES phases,
    FOREIGN KEY (game_id, seat_id) REFERENCES seats
);
CREATE INDEX order_submissions_effective ON order_submissions (game_id, phase_number, seat_id, id DESC);

-- A displaced unit awaits a retreat and does not occupy the attacker's province.
ALTER TABLE units DROP CONSTRAINT units_game_id_province_id_key,
    ADD COLUMN retreat_options TEXT[];
CREATE UNIQUE INDEX occupying_unit ON units (game_id, province_id) WHERE retreat_options IS NULL;
CREATE UNIQUE INDEX displaced_unit ON units (game_id, province_id) WHERE retreat_options IS NOT NULL;

CREATE TABLE phase_results (
    game_id BIGINT NOT NULL,
    phase_number INTEGER NOT NULL,
    report JSONB NOT NULL,
    PRIMARY KEY (game_id, phase_number),
    FOREIGN KEY (game_id, phase_number) REFERENCES phases
);
