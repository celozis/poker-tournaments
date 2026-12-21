package storage

import (
	"context"
	"errors"

	"encoding/json"

	service "example.com/tournaments/internal/tournament/services"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) SaveTournament(ctx context.Context, tr *service.Tournament) (int, error) {
	query := `INSERT INTO tournaments (club_id, starts_at, capacity, status)
              VALUES ($1, $2, $3, $4) RETURNING id`

	err := p.pool.QueryRow(ctx, query, tr.ClubID, tr.StartsAt, tr.Capacity, tr.Status).Scan(&tr.ID)
	if err != nil {
		return 0, err
	}

	return tr.ID, nil
}

type tournamentReader interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (p *Postgres) Get(ctx context.Context, id int) (*service.Tournament, error) {
	return readTournament(ctx, p.pool, id, false)
}

func readTournament(ctx context.Context, db tournamentReader, id int, lock bool) (*service.Tournament, error) {
	var tr service.Tournament

	query := "SELECT id, club_id, starts_at, capacity, status FROM tournaments WHERE id = $1"

	if lock {
		query += " FOR UPDATE"
	}

	err := db.QueryRow(ctx, query, id).Scan(&tr.ID, &tr.ClubID, &tr.StartsAt, &tr.Capacity, &tr.Status)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, service.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	tr.Scores = make(map[int]int)
	tr.Places = make(map[int]int)

	rows, err := db.Query(ctx, "SELECT player_id, place FROM registrations WHERE tournament_id = $1", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var playerID int
		var place *int

		if err := rows.Scan(&playerID, &place); err != nil {
			return nil, err
		}

		tr.Scores[playerID] = 0

		if place != nil {
			tr.Places[playerID] = *place
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &tr, nil
}

func (p *Postgres) List(ctx context.Context, clubID int) ([]service.Tournament, error) {
	query := "SELECT id FROM tournaments WHERE club_id = $1 ORDER BY id"

	rows, err := p.pool.Query(ctx, query, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int

	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	list := []service.Tournament{}

	for _, id := range ids {
		tr, err := p.Get(ctx, id)
		if err != nil {
			return nil, err
		}

		list = append(list, *tr)
	}

	return list, nil
}

func (p *Postgres) Update(ctx context.Context, id int, change func(*service.Tournament) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tr, err := readTournament(ctx, tx, id, true)
	if err != nil {
		return err
	}

	oldStatus := tr.Status
	if err := change(tr); err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE tournaments SET status = $1 WHERE id = $2", tr.Status, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "DELETE FROM registrations WHERE tournament_id = $1", id)
	if err != nil {
		return err
	}

	query := "INSERT INTO registrations (tournament_id, player_id, place) VALUES ($1, $2, $3)"

	for playerID := range tr.Scores {
		var place *int

		if n, ok := tr.Places[playerID]; ok {
			place = &n
		}

		if _, err := tx.Exec(ctx, query, id, playerID, place); err != nil {
			return err
		}
	}

	if oldStatus != service.Finished && tr.Status == service.Finished {
		event, err := tr.BuildFinishedEvent()
		if err != nil {
			return err
		}

		payload, err := json.Marshal(event)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, "INSERT INTO outbox (event_id, tournament_id, payload) VALUES ($1, $2, $3)", event.EventID, id, payload)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// посмотртеть самое старое сообщение в базе
func (p *Postgres) NextEvent(ctx context.Context) (int, []byte, error) {
	var id int
	var payload []byte

	query := "SELECT tournament_id, payload FROM outbox WHERE sent_at IS NULL ORDER BY created_at, tournament_id LIMIT 1"

	err := p.pool.QueryRow(ctx, query).Scan(&id, &payload)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, nil
	}

	return id, payload, err
}

func (p *Postgres) MarkSent(ctx context.Context, id int) error {
	_, err := p.pool.Exec(ctx, "UPDATE outbox SET sent_at = now() WHERE tournament_id = $1", id)
	return err
}
