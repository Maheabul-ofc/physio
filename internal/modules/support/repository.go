package support

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SupportRepository interface {
	Create(ctx context.Context, grievance *Grievance) error
	ListByTherapist(ctx context.Context, therapistID string, status string) ([]*Grievance, error)
	UpdateStatus(ctx context.Context, id string, status GrievanceStatus, adminNotes *string) error
}

type supportRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewSupportRepository(db *pgxpool.Pool) SupportRepository {
	return &supportRepositoryImpl{db: db}
}

func (r *supportRepositoryImpl) Create(ctx context.Context, g *Grievance) error {
	query := `
		INSERT INTO grievances (therapist_id, category, subject, description, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at`
	
	return r.db.QueryRow(ctx, query, g.TherapistID, string(g.Category), g.Subject, g.Description, string(g.Status)).
		Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
}

func (r *supportRepositoryImpl) ListByTherapist(ctx context.Context, therapistID string, status string) ([]*Grievance, error) {
	query := `SELECT id, therapist_id, category, subject, description, status, admin_notes, created_at, updated_at FROM grievances WHERE therapist_id = $1`
	var args []interface{}
	args = append(args, therapistID)

	if status != "" {
		query += " AND status = $2"
		args = append(args, status)
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil { return nil, err }
	defer rows.Close()

	var grievances []*Grievance
	for rows.Next() {
		var g Grievance
		var cat, stat string
		err := rows.Scan(&g.ID, &g.TherapistID, &cat, &g.Subject, &g.Description, &stat, &g.AdminNotes, &g.CreatedAt, &g.UpdatedAt)
		if err != nil { return nil, err }
		g.Category = GrievanceCategory(cat)
		g.Status = GrievanceStatus(stat)
		grievances = append(grievances, &g)
	}
	return grievances, nil
}

func (r *supportRepositoryImpl) UpdateStatus(ctx context.Context, id string, status GrievanceStatus, adminNotes *string) error {
	query := `UPDATE grievances SET status = $2, admin_notes = $3, updated_at = NOW() WHERE id = $1`
	tag, err := r.db.Exec(ctx, query, id, string(status), adminNotes)
	if err != nil { return err }
	if tag.RowsAffected() == 0 { return errors.New("grievance not found") }
	return nil
}
