package adapters

import (
	"context"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioClientWrapper struct {
	Client *minio.Client
}

func NewMinioClient(endpoint, accessKey, secretKey string, secure bool) (*MinioClientWrapper, error) {
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: secure,
	})
	if err != nil {
		return nil, err
	}
	return &MinioClientWrapper{Client: minioClient}, nil
}

func (m *MinioClientWrapper) EnsureBucket(ctx context.Context, bucketName string) error {
	// Check if bucket exists
	exists, err := m.Client.BucketExists(ctx, bucketName)
	if err != nil {
		return err
	}
	if exists {
		// already exists
		return nil
	}

	// try create with a timeout context
	ctx2, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err = m.Client.MakeBucket(ctx2, bucketName, minio.MakeBucketOptions{})
	if err == nil {
		log.Printf("minio: created bucket %s\n", bucketName)
		return nil
	}

	// If bucket already exists (race), ignore error
	exists, err2 := m.Client.BucketExists(ctx, bucketName)
	if err2 == nil && exists {
		return nil
	}

	return err
}
