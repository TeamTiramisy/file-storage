package storage

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
)

type FileStorage struct {
	client   *minio.Client
	bucket   string
	endpoint string
}

func NewFileStorage(client *minio.Client, bucket, endpoint string) *FileStorage {
	return &FileStorage{
		client:   client,
		bucket:   bucket,
		endpoint: endpoint,
	}
}

func (fs *FileStorage) Upload(ctx context.Context, input UploadInput) (string, string, error) {
	opts := minio.PutObjectOptions{
		ContentType:  input.ContentType,
		UserMetadata: map[string]string{"x-amz-acl": "public-read"},
	}

	_, err := fs.client.PutObject(ctx, fs.bucket, input.Name, input.File, input.Size, opts)
	if err != nil {
		return "", "", err
	}

	return input.Name, fs.generateFileURL(input.Name), nil
}

func (fs *FileStorage) Delete(ctx context.Context, filename string) error {
	err := fs.client.RemoveObject(ctx, fs.bucket, filename, minio.RemoveObjectOptions{})
	if err != nil {
		return err
	}
	return nil
}

func (fs *FileStorage) generateFileURL(filename string) string {
	return fmt.Sprintf("http://%s/%s/%s", fs.endpoint, fs.bucket, filename)
}
