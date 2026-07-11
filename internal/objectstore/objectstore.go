// Package objectstore abstracts the S3-compatible object backend (spec §16).
// The launcher never talks to object storage directly: the backend returns
// short-lived presigned GET URLs (§21) that the download manager fetches over
// plain HTTP with Range support. R2 (Cloudflare) is the reference
// implementation, accessed via aws-sdk-go-v2 with an endpoint override.
package objectstore

import (
	"context"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ObjectStore is the minimal surface the backend needs.
type ObjectStore interface {
	Bucket() string
	// PresignGetURL returns a temporary, publicly-fetchable GET URL for key.
	PresignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error)
	// PutObject uploads an object (used by the publisher pipeline, §22).
	PutObject(ctx context.Context, key string, r io.Reader, size int64) error
}

// R2Store is an ObjectStore backed by Cloudflare R2 (S3-compatible).
type R2Store struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
}

// NewR2 builds an R2-backed store. endpoint defaults to the account's R2
// subdomain when empty. Use Region "auto" as R2 requires.
func NewR2(accountID, accessKeyID, secretAccessKey, bucket, endpoint string) (*R2Store, error) {
	if endpoint == "" {
		endpoint = "https://" + accountID + ".r2.cloudflarestorage.com"
	}
	cfg := aws.Config{
		Region:      "auto",
		Credentials: credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})
	return &R2Store{
		client:  client,
		presign: s3.NewPresignClient(client),
		bucket:  bucket,
	}, nil
}

// Bucket returns the configured bucket name.
func (s *R2Store) Bucket() string { return s.bucket }

// PresignGetURL returns a presigned GET URL valid for ttl (§21).
func (s *R2Store) PresignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	out, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", err
	}
	return out.URL, nil
}

// PutObject uploads an object (§22 publisher pipeline).
func (s *R2Store) PutObject(ctx context.Context, key string, r io.Reader, size int64) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          r,
		ContentLength: aws.Int64(size),
	})
	return err
}

// ObjectKey builds the storage key for a channel file (spec §16 layout):
// builds/<channel>/<path>.
func ObjectKey(channel, path string) string {
	return "builds/" + channel + "/" + path
}
