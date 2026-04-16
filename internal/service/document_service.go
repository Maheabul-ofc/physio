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
	UploadDocument(ctx context.Context, therapistID string, docType string, fileName string, content []byte) (*domain.TherapistDocument, error)
}

type documentServiceImpl struct {
	repo    repository.DocumentRepository
	storage storage.FileStorage
}

// NewDocumentService creates a new instance of DocumentService.
func NewDocumentService(repo repository.DocumentRepository, storage storage.FileStorage) DocumentService {
	return &documentServiceImpl{
		repo:    repo,
		storage: storage,
	}
}

// UploadDocument handles the file upload to storage and metadata persistence in the database.
func (s *documentServiceImpl) UploadDocument(ctx context.Context, therapistID string, docType string, fileName string, content []byte) (*domain.TherapistDocument, error) {
	// Call storage.Upload to save the file and get the URL.
	fileURL, err := s.storage.Upload(ctx, fileName, content)
	if err != nil {
		return nil, err
	}

	// Create a new domain.TherapistDocument object.
	// Generate a new UUID for the ID.
	// Set the FileSize (use int64(len(content))).
	doc := &domain.TherapistDocument{
		ID:           uuid.New().String(),
		TherapistID:  therapistID,
		DocumentType: docType,
		FileName:     fileName,
		FileURL:      fileURL,
		FileSize:     int64(len(content)),
		Verified:     false,
	}

	// Call repo.Create to save the metadata to the database.
	if err := s.repo.Create(ctx, doc); err != nil {
		return nil, err
	}

	// Return the document object.
	return doc, nil
}
