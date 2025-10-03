package s3

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Service interface {
	UploadFile(bucket string, key string, file io.Reader) (string, error)

	GeneratePresignedUploadURL(key string, ttlSec int64) (string, error)

	GeneratePresignedDownloadURL(key string, ttlSec int64) (string, error)

	PublicURL(key string) string
}

type s3Service struct {
	client   *s3.Client
	bucket   string
	endpoint string
}

func NewS3Service(bucket, region, endpoint, accessKey, secretKey string) (Service, error) {
	ctx := context.TODO()

	var credsProvider aws.CredentialsProvider
	if accessKey != "" && secretKey != "" {
		credsProvider = credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")
	}

	var endpointResolver aws.EndpointResolverWithOptionsFunc
	if endpoint != "" {
		endpointResolver = aws.EndpointResolverWithOptionsFunc(func(service, regionStr string, opts ...interface{}) (aws.Endpoint, error) {
			return aws.Endpoint{
				URL:           endpoint,
				SigningRegion: region,
			}, nil
		})
	}

	loadOpts := []func(*awscfg.LoadOptions) error{
		awscfg.WithRegion(region),
	}
	if credsProvider != nil {
		loadOpts = append(loadOpts, awscfg.WithCredentialsProvider(credsProvider))
	}
	if endpointResolver != nil {
		loadOpts = append(loadOpts, awscfg.WithEndpointResolverWithOptions(endpointResolver))
	}

	cfg, err := awscfg.LoadDefaultConfig(ctx, loadOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load aws config: %w", err)
	}

	var client *s3.Client
	if endpoint != "" {
		client = s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.UsePathStyle = true
		})
	} else {
		client = s3.NewFromConfig(cfg)
	}

	return &s3Service{
		client:   client,
		bucket:   bucket,
		endpoint: endpoint,
	}, nil
}

func (s *s3Service) UploadFile(bucket string, key string, file io.Reader) (string, error) {
	_, err := s.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   file,
		ACL:    types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}
	return s.publicURLFor(bucket, key), nil
}

func (s *s3Service) GeneratePresignedUploadURL(key string, ttlSec int64) (string, error) {
	ps := s3.NewPresignClient(s.client)
	req, err := ps.PresignPutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = time.Duration(ttlSec) * time.Second
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned upload url: %w", err)
	}
	return req.URL, nil
}

func (s *s3Service) GeneratePresignedDownloadURL(key string, ttlSec int64) (string, error) {
	ps := s3.NewPresignClient(s.client)
	req, err := ps.PresignGetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = time.Duration(ttlSec) * time.Second
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned download url: %w", err)
	}
	return req.URL, nil
}

func (s *s3Service) PublicURL(key string) string {
	return s.publicURLFor(s.bucket, key)
}

func (s *s3Service) publicURLFor(bucket, key string) string {
	if s.endpoint != "" {
		e := strings.TrimRight(s.endpoint, "/")
		return fmt.Sprintf("%s/%s/%s", e, bucket, key)
	}
	return fmt.Sprintf("https://%s.s3.amazonaws.com/%s", bucket, key)
}
