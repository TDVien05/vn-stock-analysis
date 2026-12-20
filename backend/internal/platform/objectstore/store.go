// Package objectstore keeps private files (journal images, insight charts) in one MinIO bucket per feature.
package objectstore

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"

	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Config says where the store is. Credentials come only from env.
type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
	Bucket    string
}

// Store is one bucket; it satisfies the Files ports of the features that use it.
type Store struct {
	c      *miniogo.Client
	bucket string

	mu    sync.Mutex
	ready bool
}

// New builds the client. It does not contact MinIO: the bucket is created on first use, so the API can
// start even while MinIO is still coming up.
func New(cfg Config) (*Store, error) {
	c, err := miniogo.New(cfg.Endpoint, &miniogo.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}
	return &Store{c: c, bucket: cfg.Bucket}, nil
}

// ensureBucket creates the bucket once.
func (s *Store) ensureBucket(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ready {
		return nil
	}
	exists, err := s.c.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("minio bucket check: %w", err)
	}
	if !exists {
		if err := s.c.MakeBucket(ctx, s.bucket, miniogo.MakeBucketOptions{}); err != nil {
			// Another process may have created it in the meantime.
			if ok, e2 := s.c.BucketExists(ctx, s.bucket); e2 != nil || !ok {
				return fmt.Errorf("minio make bucket: %w", err)
			}
		}
	}
	s.ready = true
	return nil
}

func (s *Store) Put(ctx context.Context, key string, data []byte, contentType string) error {
	if err := s.ensureBucket(ctx); err != nil {
		return err
	}
	_, err := s.c.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)), miniogo.PutObjectOptions{ContentType: contentType})
	return err
}

func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	o, err := s.c.GetObject(ctx, s.bucket, key, miniogo.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer o.Close()
	return io.ReadAll(o)
}

// Delete removes the object. MinIO answers success for a key that does not exist.
func (s *Store) Delete(ctx context.Context, key string) error {
	return s.c.RemoveObject(ctx, s.bucket, key, miniogo.RemoveObjectOptions{})
}
