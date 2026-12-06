package common

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const (
	MaxImageBytes    = 5 << 20
	UploadURLPrefix  = "/uploads/"
	defaultUploadDir = "uploads"
)

var ErrUnsupportedImageType = errors.New(
	"image must be a JPEG, PNG, WEBP or GIF file of at most 5 MB",
)

var extensionByContentType = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

var uploadDirectory string

func InitImageStorage() error {
	directory := strings.TrimSpace(os.Getenv("UPLOAD_DIRECTORY"))
	if directory == "" {
		directory = defaultUploadDir
	}

	absoluteDirectory, err := filepath.Abs(directory)
	if err != nil {
		return fmt.Errorf("resolve upload directory: %w", err)
	}

	if err := os.MkdirAll(absoluteDirectory, 0o755); err != nil {
		return fmt.Errorf("create upload directory: %w", err)
	}

	uploadDirectory = absoluteDirectory

	return nil
}

func SaveImage(
	_ context.Context,
	file multipart.File,
	header *multipart.FileHeader,
) (string, error) {
	if uploadDirectory == "" {
		return "", errors.New("image storage is not initialized")
	}

	if file == nil || header == nil || header.Size > MaxImageBytes {
		return "", ErrUnsupportedImageType
	}

	sniffBuffer := make([]byte, 512)
	read, err := io.ReadFull(file, sniffBuffer)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read uploaded image: %w", err)
	}

	contentType := http.DetectContentType(sniffBuffer[:read])
	extension, ok := extensionByContentType[contentType]
	if !ok {
		return "", ErrUnsupportedImageType
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("rewind uploaded image: %w", err)
	}

	fileName := uuid.NewString() + extension
	filePath := filepath.Join(uploadDirectory, fileName)

	destination, err := os.OpenFile(
		filePath,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0o644,
	)
	if err != nil {
		return "", fmt.Errorf("create uploaded image: %w", err)
	}

	written, copyErr := io.Copy(destination, io.LimitReader(file, MaxImageBytes+1))
	closeErr := destination.Close()

	if copyErr != nil {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("save uploaded image: %w", copyErr)
	}

	if closeErr != nil {
		_ = os.Remove(filePath)
		return "", fmt.Errorf("close uploaded image: %w", closeErr)
	}

	if written > MaxImageBytes {
		_ = os.Remove(filePath)
		return "", ErrUnsupportedImageType
	}

	return UploadURLPrefix + fileName, nil
}

func DeleteImage(_ context.Context, publicURL string) error {
	if uploadDirectory == "" || !strings.HasPrefix(publicURL, UploadURLPrefix) {
		return nil
	}

	fileName := strings.TrimPrefix(publicURL, UploadURLPrefix)

	if strings.ContainsAny(fileName, `/\`) {
		return nil
	}

	extension := strings.ToLower(filepath.Ext(fileName))
	supportedExtension := false

	for _, allowedExtension := range extensionByContentType {
		if extension == allowedExtension {
			supportedExtension = true
			break
		}
	}

	if !supportedExtension {
		return nil
	}

	if _, err := uuid.Parse(strings.TrimSuffix(fileName, extension)); err != nil {
		return nil
	}

	err := os.Remove(filepath.Join(uploadDirectory, fileName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete uploaded image: %w", err)
	}

	return nil
}

func ImageFileServer() http.Handler {
	if uploadDirectory == "" {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			WriteError(w, http.StatusInternalServerError, "image storage is not initialized")
		})
	}

	return http.StripPrefix(
		UploadURLPrefix,
		http.FileServer(http.Dir(uploadDirectory)),
	)
}
