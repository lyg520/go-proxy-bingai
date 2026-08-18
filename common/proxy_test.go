package common

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/andybalholm/brotli"
)

func TestModifyResBody(t *testing.T) {
	originalBody := "fetch('" + BING_URL.String() + "/turing/conversation/create')"
	wantBody := "fetch('http://localhost:8080/turing/conversation/create')"

	tests := []struct {
		name     string
		codec    bodyCodec
		compress func(body string) []byte
	}{
		{
			name:     "gzip",
			codec:    gzipBodyCodec,
			compress: gzipCompress,
		},
		{
			name:     "br",
			codec:    brBodyCodec,
			compress: brCompress,
		},
		{
			name:     "plain",
			codec:    plainBodyCodec,
			compress: func(body string) []byte { return []byte(body) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := &http.Response{
				Header: http.Header{},
				Body:   io.NopCloser(bytes.NewReader(tt.compress(originalBody))),
			}
			if err := modifyResBody(res, "http", "localhost:8080", tt.codec); err != nil {
				t.Fatalf("modifyResBody err : %v", err)
			}

			modifiedBody, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatalf("read modified body err : %v", err)
			}
			if got := strconv.Itoa(len(modifiedBody)); got != res.Header.Get("Content-Length") {
				t.Errorf("Content-Length = %s, want %s", res.Header.Get("Content-Length"), got)
			}

			reader, err := tt.codec.newReader(bytes.NewReader(modifiedBody))
			if err != nil {
				t.Fatalf("new reader err : %v", err)
			}
			decompressed, err := io.ReadAll(reader)
			if err != nil {
				t.Fatalf("decompress err : %v", err)
			}
			if string(decompressed) != wantBody {
				t.Errorf("body = %s, want %s", decompressed, wantBody)
			}
		})
	}
}

func TestSetResCookie(t *testing.T) {
	res := &http.Response{Header: http.Header{}}
	setResCookie(res, RAND_IP_COOKIE_NAME, "1.2.3.4")

	want := RAND_IP_COOKIE_NAME + "=1.2.3.4; Path=/"
	if got := res.Header.Get("Set-Cookie"); got != want {
		t.Errorf("Set-Cookie = %s, want %s", got, want)
	}
}

func gzipCompress(body string) []byte {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	writer.Write([]byte(body))
	writer.Close()
	return buf.Bytes()
}

func brCompress(body string) []byte {
	var buf bytes.Buffer
	writer := brotli.NewWriter(&buf)
	writer.Write([]byte(body))
	writer.Close()
	return buf.Bytes()
}
