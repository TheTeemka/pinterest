package repo

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3storage struct {
	Client     *s3.Client
	BucketName string
}

func NewS3storage(client *s3.Client, bucketName string) *S3storage {
	return &S3storage{
		Client:     client,
		BucketName: bucketName,
	}
}

func (r *S3storage) UploadImage(ctx context.Context, data []byte, contentType string, fileName string, folder string) (string, error) {
	key := fmt.Sprintf("%s/%d_%s", folder, time.Now().UnixNano(), filepath.Base(fileName))

	_, err := r.Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(r.BucketName),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ACL:         "public-read",
		ContentType: aws.String(contentType),
	})

	if err != nil {
		return "", fmt.Errorf("failed to upload file to S3: %w", err)
	}

	return key, nil
}

func (r *S3storage) DeleteImage(ctx context.Context, key string) error {
	_, err := r.Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(r.BucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete file from S3: %w", err)
	}
	return nil
}

func (r *S3storage) ConstructURL(key string) string {
	return fmt.Sprintf("https://%s.s3.amazonaws.com/%s", r.BucketName, key)
}
