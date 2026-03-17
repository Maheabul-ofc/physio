package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepositoryImpl{
		db: db,
	}
}

func (r *userRepositoryImpl) GetByFirebaseUID(ctx context.Context, uid string) (*domain.User, error) {

	query := `SELECT id, firebase_uid, name, phone, email, gender, profile_pic_url, role, is_active, created_at
	          FROM users WHERE firebase_uid=$1`

	row := r.db.QueryRow(ctx, query, uid)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.ProfilePicURL,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepositoryImpl) GetByID(ctx context.Context, id string) (*domain.User, error) {

	query := `SELECT id, firebase_uid, name, phone, email, gender, profile_pic_url, role, is_active, created_at
	          FROM users WHERE id=$1`

	row := r.db.QueryRow(ctx, query, id)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.ProfilePicURL,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepositoryImpl) Create(ctx context.Context, user *domain.User) error {
	query := `INSERT INTO users (firebase_uid, phone, email, role)
	          VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(ctx, query, user.FirebaseUID, user.Phone, user.Email, user.Role)
	return err
}

func (r *userRepositoryImpl) findOrCreate(ctx context.Context, uid, phone string, role domain.Role) (*domain.User, error) {
	query := `
		INSERT INTO users (firebase_uid, phone, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (firebase_uid) DO UPDATE SET updated_at = NOW()
		RETURNING id, firebase_uid, name, phone, email, gender, profile_pic_url, role, is_active, created_at`

	row := r.db.QueryRow(ctx, query, uid, phone, role)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.ProfilePicURL,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepositoryImpl) FindOrCreatePatient(ctx context.Context, uid, phone string) (*domain.User, error) {
	return r.findOrCreate(ctx, uid, phone, domain.RolePatient)
}

func (r *userRepositoryImpl) FindOrCreateTherapist(ctx context.Context, uid, phone string) (*domain.User, error) {
	return r.findOrCreate(ctx, uid, phone, domain.RoleTherapist)
}

// UpdatePatientProfile updates name and/or gender for a patient.
// Fields set to nil are left unchanged (COALESCE keeps the existing DB value).
func (r *userRepositoryImpl) UpdatePatientProfile(ctx context.Context, id string, name, gender *string) (*domain.User, error) {
	query := `
		UPDATE users
		SET
			name       = COALESCE($2, name),
			gender     = COALESCE($3, gender),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, firebase_uid, name, phone, email, gender, profile_pic_url, role, is_active, created_at`

	row := r.db.QueryRow(ctx, query, id, name, gender)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.ProfilePicURL,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
