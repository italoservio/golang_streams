up:
	docker compose -f docker/docker-compose.yaml up -d

run-uploader:
	go run cmd/uploader/main.go
	
run-downloader:
	go run cmd/downloader/main.go
	
run-server:
	go run cmd/server/main.go
