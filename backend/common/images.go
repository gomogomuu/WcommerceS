package common

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blockblob"
	"github.com/google/uuid"
)

const (
	MaxImageBytes   = 5 << 20
	UploadURLPrefix = "/uploads/"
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

var (
	blobClient    *azblob.Client
	containerName string
)

func InitImageStorage() error {
	connectionString := os.Getenv("AZURE_STORAGE_CONNECTION_STRING")
	containerName = os.Getenv("AZURE_STORAGE_CONTAINER_NAME")

	if connectionString == "" || containerName == "" {
		return fmt.Errorf("AZURE_STORAGE_CONNECTION_STRING and AZURE_STORAGE_CONTAINER_NAME are required")
	}

	client, err := azblob.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		return fmt.Errorf("create blob client: %w", err)
	}

	blobClient = client

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	containerClient := client.ServiceClient().NewContainerClient(containerName)

	if _, err := containerClient.Create(ctx, nil); err != nil {
		if !isContainerAlreadyExists(err) {
			return fmt.Errorf("create blob container %q: %w", containerName, err)
		}
	}

	return nil
}

func isContainerAlreadyExists(err error) bool {
	var responseError *azcore.ResponseError

	return errors.As(err, &responseError) && responseError.StatusCode == http.StatusConflict
}

func SaveImage(
	ctx context.Context,
	file multipart.File,
	header *multipart.FileHeader,
) (string, error) {
	if blobClient == nil {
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
	blockBlobClient := blobClient.ServiceClient().NewContainerClient(containerName).NewBlockBlobClient(fileName)

	_, err = blockBlobClient.UploadStream(ctx, file, &blockblob.UploadStreamOptions{
		HTTPHeaders: &blob.HTTPHeaders{BlobContentType: &contentType},
	})
	if err != nil {
		return "", fmt.Errorf("upload image to blob: %w", err)
	}

	return UploadURLPrefix + fileName, nil
}

func DeleteImage(ctx context.Context, publicURL string) error {
	if blobClient == nil || !strings.HasPrefix(publicURL, UploadURLPrefix) {
		return nil
	}

	fileName := strings.TrimPrefix(publicURL, UploadURLPrefix)
	_, err := blobClient.ServiceClient().NewContainerClient(containerName).NewBlobClient(fileName).Delete(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete image from blob: %w", err)
	}

	return nil
}

func ImageFileServer() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fileName := strings.TrimPrefix(r.URL.Path, UploadURLPrefix)
		if fileName == "" {
			WriteError(w, http.StatusNotFound, "not found")
			return
		}

		resp, err := blobClient.ServiceClient().NewContainerClient(containerName).NewBlobClient(fileName).DownloadStream(r.Context(), nil)
		if err != nil {
			WriteError(w, http.StatusNotFound, "image not found")
			return
		}
		defer resp.Body.Close()

		if resp.ContentType != nil {
			w.Header().Set("Content-Type", *resp.ContentType)
		}
		
		io.Copy(w, resp.Body)
	})
}

