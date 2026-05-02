package cfg

import "os"

type Config struct {
	AwsEndpoint     string
	AwsMinPartSize  int64
	BucketName      string
	GzippedFileName string
	ServerPort      string
}

func NewConfig() *Config {
	os.Setenv("AWS_ACCESS_KEY_ID", "access_key")
	os.Setenv("AWS_SECRET_ACCESS_KEY", "secret_key")

	var fiveMb int64 = 5 * 1024 * 1024

	return &Config{
		AwsEndpoint:     "https://localhost:4566",
		AwsMinPartSize:  fiveMb,
		BucketName:      "bucket-name",
		GzippedFileName: "brazil_geo.json.gz",
		ServerPort:      ":8080",
	}
}
