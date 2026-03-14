package aws

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Adapter struct {
	Client *s3.Client
	Bucket string
}

func NewS3Adapter(cfg aws.Config, bucket string) *S3Adapter {
	return &S3Adapter{
		Client: s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.UsePathStyle = true
		}),
		Bucket: bucket,
	}
}
func (s *S3Adapter) DownloadVideo(s3Key, localPath string) error {
	file, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	output, err := s.Client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(s3Key),
	})
	if err != nil {
		return err
	}
	defer output.Body.Close()

	_, err = io.Copy(file, output.Body)
	return err
}

func (s *S3Adapter) UploadZip(localZipPath, fileName string) (string, error) {
	file, err := os.Open(localZipPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	key := "outputs/" + fileName
	log.Printf("Subindo arquivo para o S3: %s", key)
	_, err = s.Client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
		Body:   file,
	})

	if err != nil {
		log.Printf("Erro no PutObject: %v", err)
		return "", err
	}

	return key, err
}

func (s *S3Adapter) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	output, err := s.Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return output.Body, nil
}
