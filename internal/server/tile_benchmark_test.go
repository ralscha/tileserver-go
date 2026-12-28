package server

import (
	"bytes"
	"hash/crc32"
	"math/rand"
	"testing"
)

func BenchmarkTileChecksum(b *testing.B) {
	payload := bytes.Repeat([]byte("vector tile feature with properties "), 1024)
	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	for b.Loop() {
		crc32.ChecksumIEEE(payload)
	}
}

func BenchmarkExpandGzip(b *testing.B) {
	random := make([]byte, 32<<10)
	_, _ = rand.New(rand.NewSource(1)).Read(random)
	for name, payload := range map[string][]byte{
		"repeated": bytes.Repeat([]byte("vector tile feature with properties "), 1024),
		"random":   random,
	} {
		b.Run(name, func(b *testing.B) {
			compressed, err := compressGzip(payload)
			if err != nil {
				b.Fatal(err)
			}
			decoded, err := expandGzip(compressed)
			if err != nil || !bytes.Equal(decoded, payload) {
				b.Fatalf("gzip round trip failed: %v", err)
			}
			b.SetBytes(int64(len(payload)))
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := expandGzip(compressed); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
