package storage

import (
	"fmt"
	"io"

	"github.com/syumai/workers/cloudflare/r2"

	"citizen_archive/internal/config"
)

type Photos struct {
	binding string
}

func NewPhotos(binding string) *Photos {
	if binding == "" {
		binding = config.R2Binding
	}
	return &Photos{binding: binding}
}

func (s *Photos) bucket() (*r2.Bucket, error) {
	return r2.NewBucket(s.binding)
}

func (s *Photos) Put(key string, body io.Reader, contentType string) error {
	bucket, err := s.bucket()
	if err != nil {
		return err
	}
	_, err = bucket.Put(key, body, &r2.PutOptions{
		HTTPMetadata: r2.HTTPMetadata{ContentType: contentType},
	})
	return err
}

func (s *Photos) Get(key string) (io.ReadCloser, string, error) {
	bucket, err := s.bucket()
	if err != nil {
		return nil, "", err
	}
	obj, err := bucket.Get(key)
	if err != nil {
		return nil, "", err
	}
	if obj == nil {
		return nil, "", fmt.Errorf("object not found: %s", key)
	}
	ct := obj.HTTPMetadata.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	return obj.Body, ct, nil
}

func (s *Photos) MakeKey(prefix, filename string) string {
	return fmt.Sprintf("%s/%s", prefix, filename)
}
