package repository

import (
	"context"

	"server/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) InsertEvent(e models.Event) error {

	query := `
		INSERT INTO events (hostname, filepath, event_type)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.Exec(context.Background(), query,
		e.Hostname,
		e.Filepath,
		e.EventType,
	)

	return err
}
