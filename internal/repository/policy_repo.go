package repository

import (
	"context"

	"server/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PolicyRepository struct {
	db *pgxpool.Pool
}

func NewPolicyRepository(db *pgxpool.Pool) *PolicyRepository {
	return &PolicyRepository{db: db}
}

func (r *PolicyRepository) Create(p models.Policy) error {
	query := `
		INSERT INTO policies (path, extension, action)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.Exec(context.Background(), query,
		p.Path,
		p.Extension,
		p.Action,
	)

	return err
}

func (r *PolicyRepository) GetAll() ([]models.Policy, error) {
	rows, err := r.db.Query(context.Background(),
		"SELECT id, path, extension, action FROM policies",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []models.Policy

	for rows.Next() {
		var p models.Policy
		rows.Scan(&p.ID, &p.Path, &p.Extension, &p.Action)
		policies = append(policies, p)
	}

	return policies, nil
}
