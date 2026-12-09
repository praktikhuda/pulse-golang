package s3

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var MinioClient *minio.Client

func InitMinio() {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	if endpoint == "" {
		log.Println("Peringatan: MINIO_ENDPOINT belum disetel di .env")
		return
	}

	useSSL, _ := strconv.ParseBool(os.Getenv("MINIO_USE_SSL"))
	accessKey := os.Getenv("MINIO_ACCESS_KEY")
	secretKey := os.Getenv("MINIO_SECRET_KEY")

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Printf("Gagal inisialisasi MinIO client: %v", err)
		return
	}

	MinioClient = client
	log.Println("MinIO Client berhasil diinisialisasi")

	// Pastikan default bucket dibuat
	defaultBucket := os.Getenv("MINIO_BUCKET")
	if defaultBucket == "" {
		defaultBucket = "drive"
	}

	ctx := context.Background()
	_ = EnsureBucketExists(ctx, defaultBucket)
}

// EnsureBucketExists memeriksa dan membuat bucket jika belum ada, serta mengatur policy hybrid
func EnsureBucketExists(ctx context.Context, bucketName string) error {
	if MinioClient == nil {
		return fmt.Errorf("minio client belum diinisialisasi")
	}

	exists, err := MinioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return err
	}

	if !exists {
		err = MinioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return err
		}
		log.Printf("Bucket MinIO '%s' berhasil dibuat otomatis", bucketName)

		// Set policy hybrid: Public Read HANYA untuk thumbnail & preview
		policy := fmt.Sprintf(`{
			"Version": "2012-10-17",
			"Statement": [
				{
					"Sid": "AllowPublicReadForUIThumbnailsAndPreviews",
					"Effect": "Allow",
					"Principal": {"AWS": ["*"]},
					"Action": ["s3:GetObject"],
					"Resource": [
						"arn:aws:s3:::%s/*/thumbnail/*",
						"arn:aws:s3:::%s/*/preview/*"
					]
				}
			]
		}`, bucketName, bucketName)

		_ = MinioClient.SetBucketPolicy(ctx, bucketName, policy)
	}

	return nil
}

// UploadBytes mengunggah data byte ke path tertentu di bucket MinIO
func UploadBytes(ctx context.Context, bucket, objectPath string, data []byte, contentType string) error {
	if MinioClient == nil {
		return fmt.Errorf("minio client belum diinisialisasi")
	}

	reader := bytes.NewReader(data)
	_, err := MinioClient.PutObject(ctx, bucket, objectPath, reader, int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

// RemoveObject menghapus objek dari bucket MinIO
func RemoveObject(ctx context.Context, bucket, objectPath string) error {
	if MinioClient == nil {
		return fmt.Errorf("minio client belum diinisialisasi")
	}

	return MinioClient.RemoveObject(ctx, bucket, objectPath, minio.RemoveObjectOptions{})
}

// GetPublicURL menghasilkan URL statis untuk mengakses aset publik (Thumbnail / Preview)
func GetPublicURL(bucket, objectPath string) string {
	cdnURL := os.Getenv("CDN_BASE_URL")
	if cdnURL != "" {
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(cdnURL, "/"), bucket, strings.TrimLeft(objectPath, "/"))
	}

	endpoint := os.Getenv("MINIO_ENDPOINT")
	if endpoint == "" {
		endpoint = "localhost:9000"
	}

	useSSL, _ := strconv.ParseBool(os.Getenv("MINIO_USE_SSL"))
	scheme := "http"
	if useSSL {
		scheme = "https"
	}

	return fmt.Sprintf("%s://%s/%s/%s", scheme, endpoint, bucket, strings.TrimLeft(objectPath, "/"))
}

// GeneratePresignedURL menghasilkan Presigned URL sementara bertanda-tangan kriptografi untuk berkas privat
func GeneratePresignedURL(ctx context.Context, bucket, objectPath string, expiry time.Duration) (string, error) {
	if MinioClient == nil {
		return "", fmt.Errorf("minio client belum diinisialisasi")
	}

	if expiry <= 0 {
		expiry = 15 * time.Minute // default 15 menit
	}

	reqParams := make(url.Values)
	presignedURL, err := MinioClient.PresignedGetObject(ctx, bucket, objectPath, expiry, reqParams)
	if err != nil {
		return "", err
	}

	return presignedURL.String(), nil
}

// ====================================================================
// S3 MULTIPART CHUNKED UPLOAD API (MINIO CORE)
// ====================================================================

// NewMultipartUpload menginisialisasi sesi multipart upload di MinIO
func NewMultipartUpload(ctx context.Context, bucket, objectPath, contentType string) (string, error) {
	if MinioClient == nil {
		return "", fmt.Errorf("minio client belum diinisialisasi")
	}

	core := minio.Core{Client: MinioClient}
	uploadID, err := core.NewMultipartUpload(ctx, bucket, objectPath, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("gagal membuat multipart upload: %w", err)
	}

	return uploadID, nil
}

// PutObjectPart mengunggah satu bagian/chunk ke MinIO dan mengembalikan ETag
func PutObjectPart(ctx context.Context, bucket, objectPath, uploadID string, partNumber int, data io.Reader, size int64) (string, error) {
	if MinioClient == nil {
		return "", fmt.Errorf("minio client belum diinisialisasi")
	}

	core := minio.Core{Client: MinioClient}
	part, err := core.PutObjectPart(ctx, bucket, objectPath, uploadID, partNumber, data, size, minio.PutObjectPartOptions{})
	if err != nil {
		return "", fmt.Errorf("gagal upload part %d: %w", partNumber, err)
	}

	return part.ETag, nil
}

// CompleteMultipartUpload menyatukan seluruh part di MinIO menjadi berkas utuh
func CompleteMultipartUpload(ctx context.Context, bucket, objectPath, uploadID string, parts []minio.CompletePart) error {
	if MinioClient == nil {
		return fmt.Errorf("minio client belum diinisialisasi")
	}

	core := minio.Core{Client: MinioClient}
	_, err := core.CompleteMultipartUpload(ctx, bucket, objectPath, uploadID, parts, minio.PutObjectOptions{})
	if err != nil {
		return fmt.Errorf("gagal menyatukan multipart upload: %w", err)
	}

	return nil
}

// AbortMultipartUpload membatalkan sesi multipart upload dan membersihkan part yang sempat tersimpan
func AbortMultipartUpload(ctx context.Context, bucket, objectPath, uploadID string) error {
	if MinioClient == nil {
		return fmt.Errorf("minio client belum diinisialisasi")
	}

	core := minio.Core{Client: MinioClient}
	return core.AbortMultipartUpload(ctx, bucket, objectPath, uploadID)
}

// GetObjectBytes mengunduh berkas utuh dari MinIO dan mengembalikannya dalam bentuk []byte
func GetObjectBytes(ctx context.Context, bucket, objectPath string) ([]byte, error) {
	if MinioClient == nil {
		return nil, fmt.Errorf("minio client belum diinisialisasi")
	}

	obj, err := MinioClient.GetObject(ctx, bucket, objectPath, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()

	return io.ReadAll(obj)
}
