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

	query := `SELECT id, firebase_uid, name, phone, COALESCE(email, ''), gender, date_of_birth, profile_pic_url, role, status, is_profile_completed, profile_completion_percent, is_active, created_at, updated_at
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
		&user.DateOfBirth,
		&user.ProfilePicURL,
		&user.Role,
		&user.Status,
		&user.IsProfileCompleted,
		&user.ProfileCompletionPercent,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepositoryImpl) GetByID(ctx context.Context, id string) (*domain.User, error) {

	query := `SELECT id, firebase_uid, name, phone, COALESCE(email, ''), gender, date_of_birth, profile_pic_url, role, status, is_profile_completed, profile_completion_percent, is_active, created_at, updated_at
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
		&user.DateOfBirth,
		&user.ProfilePicURL,
		&user.Role,
		&user.Status,
		&user.IsProfileCompleted,
		&user.ProfileCompletionPercent,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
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
		RETURNING id, firebase_uid, name, phone, email, gender, date_of_birth, profile_pic_url, role, status, is_profile_completed, profile_completion_percent, is_active, created_at, updated_at`

	row := r.db.QueryRow(ctx, query, uid, phone, role)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.DateOfBirth,
		&user.ProfilePicURL,
		&user.Role,
		&user.Status,
		&user.IsProfileCompleted,
		&user.ProfileCompletionPercent,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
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

func (r *userRepositoryImpl) UpdatePatientProfile(ctx context.Context, id string, name, gender *string) (*domain.User, error) {
	query := `
		UPDATE users
		SET
			name       = COALESCE($2, name),
			gender     = COALESCE($3, gender),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, firebase_uid, name, phone, email, gender, date_of_birth, profile_pic_url, role, status, is_profile_completed, profile_completion_percent, is_active, created_at, updated_at`

	row := r.db.QueryRow(ctx, query, id, name, gender)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.DateOfBirth,
		&user.ProfilePicURL,
		&user.Role,
		&user.Status,
		&user.IsProfileCompleted,
		&user.ProfileCompletionPercent,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepositoryImpl) UpdateSharedProfile(ctx context.Context, id string, req *domain.UpdateUserProfileRequest) (*domain.User, error) {
	query := `
		UPDATE users
		SET
			name            = COALESCE($2, name),
			email           = COALESCE($3, email),
			gender          = COALESCE($4, gender),
			date_of_birth   = COALESCE($5::date, date_of_birth),
			profile_pic_url = COALESCE($6, profile_pic_url),
			updated_at      = NOW()
		WHERE id = $1
		RETURNING id, firebase_uid, name, phone, email, gender, date_of_birth, profile_pic_url, role, status, is_profile_completed, profile_completion_percent, is_active, created_at, updated_at`

	row := r.db.QueryRow(ctx, query, id, req.FullName, req.Email, req.Gender, req.DateOfBirth, req.ProfilePhotoURL)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.DateOfBirth,
		&user.ProfilePicURL,
		&user.Role,
		&user.Status,
		&user.IsProfileCompleted,
		&user.ProfileCompletionPercent,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepositoryImpl) AdminUpdate(ctx context.Context, id string, req *domain.AdminUpdateUserRequest) (*domain.User, error) {
	query := `
		UPDATE users
		SET
			name                 = COALESCE($2, name),
			email                = COALESCE($3, email),
			role                 = COALESCE($4, role),
			status               = COALESCE($5, status),
			is_profile_completed = COALESCE($6, is_profile_completed),
			updated_at           = NOW()
		WHERE id = $1
		RETURNING id, firebase_uid, name, phone, email, gender, date_of_birth, profile_pic_url, role, status, is_profile_completed, profile_completion_percent, is_active, created_at, updated_at`

	row := r.db.QueryRow(ctx, query, id, req.FullName, req.Email, req.Role, req.Status, req.IsProfileCompleted)

	var user domain.User
	err := row.Scan(
		&user.ID,
		&user.FirebaseUID,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.Gender,
		&user.DateOfBirth,
		&user.ProfilePicURL,
		&user.Role,
		&user.Status,
		&user.IsProfileCompleted,
		&user.ProfileCompletionPercent,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
