package main

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/italoservio/stream/cfg"
	"github.com/italoservio/stream/internal/clients"
	"github.com/italoservio/stream/internal/pipes"
)

func main() {
	c := cfg.NewConfig()

	reader, err := download(c)
	if err != nil {
		log.Fatalf("unable to download file: %s", err)
	}

	gunzipReader, err := pipes.ToGunzip(reader)
	if err != nil {
		log.Fatalf("unable to gunzip file stream: %s", err)
	}

	states, err := pipes.ToStruct(gunzipReader)
	if err != nil {
		log.Fatalf("unable to deserialize file stream: %s", err)
	}

	print(states)
}

func download(c *cfg.Config) (io.Reader, error) {
	client, err := clients.NewS3Client(c)
	if err != nil {
		log.Fatalf("unable to start s3 client: %s", err)
	}

	tm := client.TransferManager()

	input := transfermanager.GetObjectInput{
		Bucket: aws.String(c.BucketName),
		Key:    aws.String(c.GzippedFileName),
	}

	resp, err := tm.GetObject(context.Background(), &input)
	if err != nil {
		return nil, fmt.Errorf("unable to download file: %w", err)
	}

	return resp.Body, err
}

func print(states []pipes.State) {
	for _, state := range states {
		fmt.Printf("ID=%s Name=%s\n", state.Id, state.Properties.Name)
	}
}
