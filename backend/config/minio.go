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
	b := getEnv("S3_BUCKET", "internal-gms")
	if b == "" {
		return "internal-gms"
	}
	return b
}

// GetMinIORoot returns the configured application root folder inside the bucket.
func GetMinIORoot() string {
	return strings.Trim(getEnv("S3_ROOT", ""), "/")
}

// BuildMinIOObjectKey prefixes subpath with S3_ROOT when configured.
func BuildMinIOObjectKey(subpath string) string {
	clean := strings.TrimLeft(subpath, "/")
	if root := GetMinIORoot(); root != "" {
		if clean == "" {
			return root
		}
		return root + "/" + clean
	}
	return clean
}

// InitMinIO initializes the MinIO client singleton and ensures the target bucket exists.
func InitMinIO() *minio.Client {
	minioOnce.Do(func() {
		endpoint := getEnv("S3_ENDPOINT", "")
		accessKey := getEnv("S3_ACCESS_KEY_ID", "")
		if accessKey == "" {
			accessKey = getEnv("S3_ACCESS_KEY", "")
		}
		secretKey := getEnv("S3_SECRET_ACCESS_KEY", "")
		if secretKey == "" {
			secretKey = getEnv("S3_SECRET_KEY", "")
		}
		region := getEnv("S3_DEFAULT_REGION", "")
		useSSL := strings.EqualFold(getEnv("S3_USE_SSL", "false"), "true")
		usePathStyle := strings.EqualFold(getEnv("S3_USE_PATH_STYLE_ENDPOINT", "false"), "true")

		if endpoint == "" || accessKey == "" || secretKey == "" {
			log.Println("[MinIO] Konfigurasi S3_ENDPOINT/S3_ACCESS_KEY_ID/S3_SECRET_ACCESS_KEY belum lengkap, fallback ke penyimpanan lokal")
			return
		}

		// Strip http:// or https:// if accidentally provided in S3_ENDPOINT
		if strings.HasPrefix(endpoint, "https://") {
			useSSL = true
			endpoint = strings.TrimPrefix(endpoint, "https://")
		} else if strings.HasPrefix(endpoint, "http://") {
			useSSL = false
			endpoint = strings.TrimPrefix(endpoint, "http://")
		}
		endpoint = strings.TrimRight(endpoint, "/")

		bucketLookup := minio.BucketLookupAuto
		if usePathStyle {
			bucketLookup = minio.BucketLookupPath
		}

		client, err := minio.New(endpoint, &minio.Options{
			Creds:        credentials.NewStaticV4(accessKey, secretKey, ""),
			Secure:       useSSL,
			Region:       region,
			BucketLookup: bucketLookup,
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
		log.Printf("[MinIO] Terhubung ke %s (bucket: %s, root: %s)", endpoint, bucket, GetMinIORoot())
	})

	return MinioClient
}

// UploadObjectToMinIO uploads a stream to MinIO under the given objectKey (e.g. "selada/avatars/user_123.jpg")
func UploadObjectToMinIO(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	client := InitMinIO()
	if client == nil {
		return os.ErrNotExist
	}
	_, err := client.PutObject(ctx, GetMinIOBucket(), objectKey, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		log.Printf("[MinIO] Gagal upload %s ke bucket %s: %v", objectKey, GetMinIOBucket(), err)
	}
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
