package storage

import (
	"context"
	"errors"
	"math"

	"example.com/tournaments/internal/rating/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}


// сохранить начисленные очки в бд
func (p *Postgres) Save(ctx context.Context, game models.Finished, rows []models.Row) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	
	tag, err := tx.Exec(ctx, "INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING", game.EventID)
if err != nil {
	return err
}

if tag.RowsAffected() == 0 {
	return tx.Commit(ctx)
}

	query := `INSERT INTO points (tournament_id, club_id, season, player_id, points)
	          VALUES ($1, $2, $3, $4, $5)
	          ON CONFLICT (tournament_id, player_id) DO NOTHING`

	for _, row := range rows {
		_, err := tx.Exec(ctx, query, game.TournamentID, game.ClubID, game.Season, row.PlayerID, row.Points)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// запросить топ из бд, получить строки id: очки
func (p *Postgres) Top(ctx context.Context, clubID, season int) ([]models.Row, error) {
	query := `SELECT player_id, SUM(points) AS total
	          FROM points
	          WHERE season = $1 AND ($2::integer = 0 OR club_id = $2)
	          GROUP BY player_id
	          ORDER BY total DESC, player_id`

	rows, err := p.pool.Query(ctx, query, season, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.Row{}

	for rows.Next() {
		var row models.Row
		var total int64

		if err := rows.Scan(&row.PlayerID, &total); err != nil {
			return nil, err
		}

		if total > math.MaxInt32 {
			return nil, errors.New("слишком много очков для ответа gRPC")
		}

		row.Points = int(total)
		result = append(result, row)
	}

	return result, rows.Err()
}
