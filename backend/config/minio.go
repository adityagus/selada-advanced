package config

import (
	"context"
	"io"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var (
	MinioClient *minio.Client
	minioOnce   sync.Once
)

// GetMinIOBucket returns the configured MinIO bucket name
func GetMinIOBucket() string {
	b := getEnv("MINIO_BUCKET", "selada-bucket")
	if b == "" {
		return "selada-bucket"
	}
	return b
}

// InitMinIO initializes the MinIO client singleton and ensures the target bucket exists.
func InitMinIO() *minio.Client {
	minioOnce.Do(func() {
		endpoint := getEnv("MINIO_ENDPOINT", "")
		accessKey := getEnv("MINIO_ACCESS_KEY", "")
		secretKey := getEnv("MINIO_SECRET_KEY", "")
		useSSL := strings.EqualFold(getEnv("MINIO_USE_SSL", "false"), "true")

		if endpoint == "" || accessKey == "" || secretKey == "" {
			log.Println("[MinIO] Konfigurasi MINIO_ENDPOINT/ACCESS_KEY/SECRET_KEY belum lengkap, fallback ke penyimpanan lokal")
			return
		}

		// Strip http:// or https:// if accidentally provided in MINIO_ENDPOINT
		if strings.HasPrefix(endpoint, "https://") {
			useSSL = true
			endpoint = strings.TrimPrefix(endpoint, "https://")
		} else if strings.HasPrefix(endpoint, "http://") {
			useSSL = false
			endpoint = strings.TrimPrefix(endpoint, "http://")
		}
		endpoint = strings.TrimRight(endpoint, "/")

		client, err := minio.New(endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
			Secure: useSSL,
		})
		if err != nil {
			log.Printf("[MinIO] Gagal inisialisasi client (%s): %v", endpoint, err)
			return
		}

		ctx := context.Background()
		bucket := GetMinIOBucket()
		exists, err := client.BucketExists(ctx, bucket)
		if err != nil {
			log.Printf("[MinIO] Gagal cek bucket %s di %s: %v", bucket, endpoint, err)
			return
		}
		if !exists {
			if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
				log.Printf("[MinIO] Gagal membuat bucket %s: %v", bucket, err)
				return
			}
			log.Printf("[MinIO] Bucket %s berhasil dibuat", bucket)
		}

		MinioClient = client
		log.Printf("[MinIO] Terhubung ke %s (bucket: %s)", endpoint, bucket)
	})

	return MinioClient
}

// UploadObjectToMinIO uploads a stream to MinIO under the given objectKey (e.g. "avatars/user_123.jpg")
func UploadObjectToMinIO(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	client := InitMinIO()
	if client == nil {
		return os.ErrNotExist
	}
	_, err := client.PutObject(ctx, GetMinIOBucket(), objectKey, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

// GetObjectFromMinIO retrieves an object stream and its info from MinIO
func GetObjectFromMinIO(ctx context.Context, objectKey string) (*minio.Object, minio.ObjectInfo, error) {
	client := InitMinIO()
	if client == nil {
		return nil, minio.ObjectInfo{}, os.ErrNotExist
	}
	obj, err := client.GetObject(ctx, GetMinIOBucket(), objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, minio.ObjectInfo{}, err
	}
	info, err := obj.Stat()
	if err != nil {
		obj.Close()
		return nil, minio.ObjectInfo{}, err
	}
	return obj, info, nil
}

// DeleteObjectFromMinIO removes an object from MinIO
func DeleteObjectFromMinIO(ctx context.Context, objectKey string) error {
	client := InitMinIO()
	if client == nil {
		return nil
	}
	return client.RemoveObject(ctx, GetMinIOBucket(), objectKey, minio.RemoveObjectOptions{})
}
