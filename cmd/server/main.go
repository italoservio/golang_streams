package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/italoservio/stream/cfg"
	"github.com/italoservio/stream/internal/pipes"
)

func main() {
	c := cfg.NewConfig()
	ctx := context.Background()

	server := http.Server{Addr: c.ServerPort}
	http.HandleFunc("POST /files", FileUploadHandler)

	go func() {
		slog.Info("starting http server", "port", c.ServerPort)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			slog.Error("unable to start and serve", "error", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)

	<-ch

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Warn("server failed to terminate gracefully", "error", err)
	}
}

func FileUploadHandler(w http.ResponseWriter, r *http.Request) {
	// 1. retrieve the file reader
	fileReader, _, err := r.FormFile("file")
	if err != nil {
		internal(w, fmt.Errorf("unable to receive file stream: %w", err))
		return
	}

	// 2. gunzip the chunk
	gunzipReader, err := pipes.ToGunzip(fileReader)
	if err != nil {
		internal(w, fmt.Errorf("unable to gunzip file stream: %w", err))
		return
	}

	// 3. identify objects in the chunk and parse to pipes.State
	states, err := pipes.ToStruct(gunzipReader)
	if err != nil {
		internal(w, fmt.Errorf("unable to deserialize file stream: %w", err))
		return
	}

	ok(w, states)
}

func ok[T any](w http.ResponseWriter, content T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(content)
}

func internal(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	json.NewEncoder(w).Encode(struct {
		Error string `json:"error"`
	}{
		Error: err.Error(),
	})
}
