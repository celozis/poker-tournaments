CREATE TABLE tournaments (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    club_id integer NOT NULL CHECK (club_id > 0),
    starts_at timestamptz NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    status text NOT NULL CHECK (status IN ('open', 'running', 'finished'))
);

CREATE TABLE registrations (
    tournament_id integer REFERENCES tournaments(id),
    player_id integer CHECK (player_id > 0),
    place integer CHECK (place > 0),

    PRIMARY KEY (tournament_id, player_id),
    UNIQUE (tournament_id, place)
);

CREATE INDEX tournaments_club_id_idx ON tournaments (club_id, id);