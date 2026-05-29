package fileupload

import (
	"context"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/modules/therapist"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type DocumentService interface {
	UploadDocument(ctx context.Context, userID string, docType string, fileName string, content []byte) (*Document, error)
	ListDocuments(ctx context.Context, userID string) ([]*Document, error)
	DeleteDocument(ctx context.Context, id string) error
}

type documentServiceImpl struct {
	repo          DocumentRepository
	therapistRepo therapist.TherapistRepository
}

func NewDocumentService(repo DocumentRepository, therapistRepo therapist.TherapistRepository) DocumentService {
	return &documentServiceImpl{
		repo:          repo,
		therapistRepo: therapistRepo,
	}
}

func (s *documentServiceImpl) UploadDocument(ctx context.Context, userID string, docType string, fileName string, content []byte) (*Document, error) {
	logger.Info("Uploading document", zap.String("userID", userID), zap.String("fileName", fileName))
	
	profile, err := s.therapistRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		logger.Error("Failed to get therapist profile", zap.Error(err), zap.String("userID", userID))
		return nil, err
	}

	fileURL, err := s.repo.SaveFile(ctx, fileName, content)
	if err != nil {
		logger.Error("Failed to save file", zap.Error(err), zap.String("fileName", fileName))
		return nil, err
	}

	doc := &Document{
		ID:                 uuid.New().String(),
		TherapistProfileID: profile.ID,
		DocumentType:       docType,
		FileName:           fileName,
		FileURL:            fileURL,
		FileSize:           int64(len(content)),
		VerificationStatus: "PENDING",
	}

	if err := s.repo.Create(ctx, doc); err != nil {
		logger.Error("Failed to create document record", zap.Error(err), zap.String("docID", doc.ID))
		return nil, err
	}

	logger.Info("Document uploaded successfully", zap.String("docID", doc.ID), zap.String("url", fileURL))
	return doc, nil
}

func (s *documentServiceImpl) ListDocuments(ctx context.Context, userID string) ([]*Document, error) {
	profile, err := s.therapistRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListByProfileID(ctx, profile.ID)
}

func (s *documentServiceImpl) DeleteDocument(ctx context.Context, id string) error {
	logger.Info("Deleting document", zap.String("docID", id))
	return s.repo.DeleteByID(ctx, id)
}
