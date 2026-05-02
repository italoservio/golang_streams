package clients

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/italoservio/stream/cfg"
)

type S3Client struct {
	client   *s3.Client
	transfer *transfermanager.Client
}

func NewS3Client(c *cfg.Config) (*S3Client, error) {
	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithRegion("us-east-1"),
		config.WithBaseEndpoint("http://localhost:4566"),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	transfer := transfermanager.New(client, func(o *transfermanager.Options) {
		o.PartSizeBytes = c.AwsMinPartSize
	})

	return &S3Client{
		client:   client,
		transfer: transfer,
	}, nil
}

func (s3 *S3Client) Client() *s3.Client {
	return s3.client
}

func (s3 *S3Client) TransferManager() *transfermanager.Client {
	return s3.transfer
}
