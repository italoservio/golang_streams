package main

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/italoservio/stream/cfg"
	"github.com/italoservio/stream/internal/clients"
)

func main() {
	c := cfg.NewConfig()

	// 1. retrieves file reader
	fileReader, err := os.Open(c.GzippedFileName)
	if err != nil {
		log.Fatalf("unable to read file %s: %v", c.GzippedFileName, err)
	}
	defer fileReader.Close()

	// 2. send file reader to uploader
	if err := upload(c, fileReader); err != nil {
		log.Fatalf("upload failed: %v", err)
	}

	slog.Info("file uploaded successfully", "name", c.GzippedFileName)
}

func upload(c *cfg.Config, reader io.Reader) error {
	client, err := clients.NewS3Client(c)
	if err != nil {
		log.Fatalf("unable to start s3 client: %s", err)
	}

	tm := client.TransferManager()

	// 3. attaches file reader to s3 uploader sending using stream
	input := transfermanager.UploadObjectInput{
		Bucket: aws.String(c.BucketName),
		Key:    aws.String(c.GzippedFileName),
		Body:   reader,
	}

	_, err = tm.UploadObject(context.Background(), &input)
	return err
}
