CREATE TABLE games (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ruleset_id TEXT NOT NULL,
    map_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    current_phase_number INTEGER NOT NULL
);

CREATE TABLE phases (
    game_id BIGINT NOT NULL REFERENCES games,
    number INTEGER NOT NULL,
    year INTEGER NOT NULL,
    kind TEXT NOT NULL,
    stage TEXT NOT NULL,
    PRIMARY KEY (game_id, number)
);

-- The game and its first phase are created together in one transaction.
ALTER TABLE games ADD FOREIGN KEY (id, current_phase_number)
    REFERENCES phases (game_id, number) DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE seats (
    game_id BIGINT NOT NULL REFERENCES games,
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    power_id TEXT NOT NULL,
    power_name TEXT NOT NULL,
    dev_token UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    PRIMARY KEY (game_id, id),
    UNIQUE (game_id, power_id)
);

CREATE TABLE units (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_id BIGINT NOT NULL,
    seat_id BIGINT NOT NULL,
    kind TEXT NOT NULL,
    location_id TEXT NOT NULL,
    province_id TEXT NOT NULL,
    UNIQUE (game_id, province_id),
    FOREIGN KEY (game_id, seat_id) REFERENCES seats
);

CREATE TABLE supply_centers (
    game_id BIGINT NOT NULL REFERENCES games,
    province_id TEXT NOT NULL,
    controlling_seat_id BIGINT,
    PRIMARY KEY (game_id, province_id),
    FOREIGN KEY (game_id, controlling_seat_id) REFERENCES seats
);
