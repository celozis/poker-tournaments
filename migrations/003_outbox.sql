CREATE TABLE outbox (
    event_id text PRIMARY KEY,
    tournament_id integer NOT NULL UNIQUE REFERENCES tournaments(id),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at timestamptz
);