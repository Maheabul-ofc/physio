// Package fileupload — module-scoped sentinel errors.
package fileupload

import "errors"

var (
	// ErrFileNotFound is returned when the requested file record does not exist.
	ErrFileNotFound = errors.New("file not found")

	// ErrFileTooLarge is returned when the uploaded file exceeds the category limit.
	ErrFileTooLarge = errors.New("file too large")

	// ErrInvalidFileType is returned when the MIME type is not allowed for the category.
	ErrInvalidFileType = errors.New("invalid file type")

	// ErrInvalidCategory is returned when an unrecognised file category is provided.
	ErrInvalidCategory = errors.New("invalid file category")

	// ErrInvalidEntityType is returned when an unrecognised entity type is provided.
	ErrInvalidEntityType = errors.New("invalid entity type")

	// ErrPermissionDenied is returned when the user lacks access to the requested file.
	ErrPermissionDenied = errors.New("permission denied")

	// ErrUploadFailed is returned when the S3 upload operation fails.
	ErrUploadFailed = errors.New("upload failed")
)
