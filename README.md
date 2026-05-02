# Go Streams

A hands-on demonstration of **zero-copy, memory-efficient data pipelines** in Go. This project shows how to process large gzipped JSON files end-to-end — through HTTP, through S3, through the filesystem — without ever loading the full dataset into memory.

## The Core Idea

Most programs take the easy path: download the file, decompress it into a buffer, unmarshal the whole thing, then process it. That works until the file is 2 GB and your container has 512 MB of RAM.

This project takes the stream-first path:

```
[compressed bytes] → gunzip pipe → JSON parse pipe → process each record
```

Each stage reads from the previous one as a plain `io.Reader`. No intermediate allocations, no full-dataset buffers — just a small rolling window at any point in time.

---

## Scenarios

### 1. HTTP Server — Stream a gzip upload

Start the server:

```bash
make run-server
```

The server exposes `POST /files`. It accepts a multipart form upload of a `.gz` file, passes the raw bytes straight into the decompression pipe, feeds that into the JSON parsing pipe, and streams records out as a JSON response — never buffering the full file.

Send the included request:

```
# open cmd/server/requests.http in your editor / REST client
```

**Pipeline:**
```
multipart upload → ToGunzip(reader) → ToStruct(reader) → JSON response
```

---

### 2. S3 Upload — Stream a gzip file to LocalStack

Start LocalStack:

```bash
make up
```

This spins up a local S3-compatible service on port `4566` and creates the `bucket-name` bucket automatically.

Then upload:

```bash
make run-uploader
```

The uploader opens `brazil_geo.json.gz` and hands the `io.Reader` directly to the AWS TransferManager. The file travels to S3 as a stream — the uploader process never holds more than one transfer chunk in memory.

---

### 3. S3 Download — Stream, decompress, and parse from S3

First upload (step 2 above), then:

```bash
make run-downloader
```

The downloader fetches the object body as an `io.Reader` from S3, pipes it through `ToGunzip`, then through `ToStruct`, and prints each record as it arrives:

```
ID: 11  Name: Rondônia
ID: 12  Name: Acre
ID: 13  Name: Amazonas
...
```

At no point is the full file in memory.

**Pipeline:**
```
S3 object body → ToGunzip(reader) → ToStruct(reader) → print each record
```

---

## Quick Start

**Prerequisites:** Go 1.21+, Docker

```bash
# 1. Start LocalStack
make up

# 2. Upload the sample file to local S3
make run-uploader

# 3. Download, decompress, and parse it
make run-downloader

# 4. (Optional) Run the HTTP server
make run-server
# then send the request from cmd/server/requests.http
```

---

## How the Pipes Work

### `ToGunzip`

Wraps any `io.Reader` with a `gzip.Reader`. Callers just read bytes — decompression happens transparently as data flows through.

### `ToStruct`

A character-by-character scanner that tracks JSON bracket depth. When depth returns to zero, a complete top-level object has been found. It emits each object via a channel so the caller can range over records without caring about the underlying byte stream.

Both pipes compose naturally because they speak `io.Reader` — you can chain them in any order or swap one out without touching the rest of the pipeline.
