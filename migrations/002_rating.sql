CREATE TABLE points (
    tournament_id integer NOT NULL,
    club_id integer NOT NULL,
    season integer NOT NULL,
    player_id integer NOT NULL,
    points integer NOT NULL CHECK (points > 0),
    PRIMARY KEY (tournament_id, player_id)
);