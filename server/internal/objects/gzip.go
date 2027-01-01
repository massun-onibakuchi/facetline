package objects

import (
	"bytes"
	"compress/gzip"
	"io"
)

// Compress encodes JSON for both the publication spool and the bucket.
func Compress(text []byte) []byte {
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	z.Write(text)
	z.Close()
	return b.Bytes()
}

// Decompress reads a complete stored object, including the gzip checksum.
func Decompress(data []byte) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	return io.ReadAll(z)
}
