package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

var (
	allowedMimeTypes = map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
	}

	ErrInvaliedFileType = errors.New("invalid file type")
	ErrFileTooLarge     = errors.New("file too large")
)

type ReceiptService struct {
	storagePath   string
	maxUploadSize int64
}

func NewReceiptService(storagepath string, maxsize int64) *ReceiptService {
	return &ReceiptService{
		storagePath:   storagepath,
		maxUploadSize: maxsize,
	}
}

type ReceiptInfo struct {
	Path     string
	FileName string
}

func (s *ReceiptService) SaveReceipt(file *multipart.FileHeader) (*ReceiptInfo, error) {
	if file.Size > s.maxUploadSize {
		return nil, ErrFileTooLarge
	}

	mimeType := file.Header.Get("Content-Type")
	if !allowedMimeTypes[mimeType] {
		return nil, ErrInvaliedFileType
	}

	if err := os.Mkdir(s.storagePath, 0755); err != nil {
		return nil, err
	}

	ext := filepath.Ext(file.Filename)

	filename := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now(), ext)
	destpath := filepath.Join(s.storagePath, filename)

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	dst, err := os.Create(destpath)
	if err != nil {
		return nil, err
	}

	defer dst.Close()

	// Copy file
	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(destpath)
		return nil, err
	}

	return &ReceiptInfo{
		Path:     destpath,
		FileName: filename,
	}, nil

}

func (s *ReceiptService) DeleteReceipt(path string) error {
	if path == "" {
		return nil
	}
	return os.Remove(path)
}
