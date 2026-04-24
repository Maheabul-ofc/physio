package service

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/elvis902/physio-backend/internal/storage"
	"github.com/google/uuid"
)

// DocumentService defines the domain logic for therapist documents.
type DocumentService interface {
	UploadDocument(ctx context.Context, userID string, docType string, fileName string, content []byte) (*domain.TherapistDocument, error)
	ListDocuments(ctx context.Context, userID string) ([]*domain.TherapistDocument, error)
	DeleteDocument(ctx context.Context, id string) error
}

type documentServiceImpl struct {
	repo          repository.DocumentRepository
	therapistRepo repository.TherapistRepository
	storage       storage.FileStorage
}

// NewDocumentService creates a new instance of DocumentService.
func NewDocumentService(repo repository.DocumentRepository, therapistRepo repository.TherapistRepository, storage storage.FileStorage) DocumentService {
	return &documentServiceImpl{
		repo:          repo,
		therapistRepo: therapistRepo,
		storage:       storage,
	}
}

// UploadDocument handles the file upload to storage and metadata persistence in the database.
func (s *documentServiceImpl) UploadDocument(ctx context.Context, userID string, docType string, fileName string, content []byte) (*domain.TherapistDocument, error) {
	profile, err := s.therapistRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Call storage.Upload to save the file and get the URL.
	fileURL, err := s.storage.Upload(ctx, fileName, content)
	if err != nil {
		return nil, err
	}

	doc := &domain.TherapistDocument{
		ID:                 uuid.New().String(),
		TherapistProfileID: profile.ID, // We need pprofile ID now
		DocumentType:       docType,
		FileName:           fileName,
		FileURL:            fileURL,
		FileSize:           int64(len(content)),
		VerificationStatus: "PENDING",
	}

	// Call repo.Create to save the metadata to the database.
	if err := s.repo.Create(ctx, doc); err != nil {
		return nil, err
	}

	return doc, nil
}

func (s *documentServiceImpl) ListDocuments(ctx context.Context, userID string) ([]*domain.TherapistDocument, error) {
	profile, err := s.therapistRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListByProfileID(ctx, profile.ID)
}

func (s *documentServiceImpl) DeleteDocument(ctx context.Context, id string) error {
	return s.repo.DeleteById(ctx, id)
}
