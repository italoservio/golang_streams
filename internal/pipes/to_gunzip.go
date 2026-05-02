package pipes

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
)

func ToGunzip(readable io.Reader) (io.Reader, error) {
	gzReader, err := gzip.NewReader(readable)
	if err != nil {
		return nil, fmt.Errorf("unable to gunzip stream: %s", err)
	}

	sizedReader := bufio.NewReaderSize(gzReader, defaultBufferSizeBytes)

	return sizedReader, err
}
