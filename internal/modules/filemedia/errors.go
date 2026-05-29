package fileupload

import "errors"

var (
	ErrFileNotFound    = errors.New("file not found")
	ErrFileTooLarge    = errors.New("file size exceeds maximum limit")
	ErrInvalidFileType = errors.New("invalid file type")
	ErrUploadFailed    = errors.New("failed to upload file")
)
