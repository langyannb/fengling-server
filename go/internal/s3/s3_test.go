package s3

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const emptySHA = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// AWS Signature Version 4 test suite, get-vanilla (service "service").
// authz:
// AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/20150830/us-east-1/service/aws4_request,
// SignedHeaders=host;x-amz-date, Signature=5fa00fa31553b73ebf1942676e86291e8372ff2a2260956d9b8aae1d763fbf31
func TestSignV4GetVanilla(t *testing.T) {
	got := SignV4("GET", "/", "", "example.amazonaws.com", "us-east-1", "service",
		"AKIDEXAMPLE", "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
		"20150830T123600Z", emptySHA,
		[]string{"host", "x-amz-date"},
		map[string]string{"host": "example.amazonaws.com", "x-amz-date": "20150830T123600Z"})
	want := "AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/20150830/us-east-1/service/aws4_request, " +
		"SignedHeaders=host;x-amz-date, " +
		"Signature=5fa00fa31553b73ebf1942676e86291e8372ff2a2260956d9b8aae1d763fbf31"
	if got != want {
		t.Fatalf("authorization:\n got %s\nwant %s", got, want)
	}
}

// AWS documentation signing-key vector: secret, date 20150830, region
// us-east-1, service iam => c4afb1cc...
func TestDeriveSigningKey(t *testing.T) {
	got := DeriveSigningKey("wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY", "20150830", "us-east-1", "iam")
	const want = "c4afb1cc5771d871763a393e44b703571b55cc28424d1a5e86da6ed3c154a4b9"
	if hex.EncodeToString(got) != want {
		t.Fatalf("signing key = %s, want %s", hex.EncodeToString(got), want)
	}
}

func TestPutFakeS3(t *testing.T) {
	var (
		gotMethod, gotPath, gotAuth, gotCT, gotHash string
		gotBody                                     []byte
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotCT = r.Header.Get("Content-Type")
		gotHash = r.Header.Get("X-Amz-Content-Sha256")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := New(Config{
		Endpoint: srv.URL, Bucket: "bucket", Region: "us-east-1",
		AccessKey: "AKIDEXAMPLE", SecretKey: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
		PublicURL: "https://cdn.example",
	})
	body := []byte("fake image bytes")
	url, err := client.Put(context.Background(), "chat/a.png", body, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if url != "https://cdn.example/chat/a.png" {
		t.Fatalf("url = %q", url)
	}
	if gotMethod != http.MethodPut || gotPath != "/bucket/chat/a.png" {
		t.Fatalf("request = %s %s", gotMethod, gotPath)
	}
	if gotCT != "image/png" {
		t.Fatalf("content-type = %q", gotCT)
	}
	sum := sha256.Sum256(body)
	if gotHash != hex.EncodeToString(sum[:]) {
		t.Fatalf("payload hash = %q", gotHash)
	}
	if !strings.Contains(gotAuth, "Credential=AKIDEXAMPLE/") ||
		!strings.Contains(gotAuth, "/us-east-1/s3/aws4_request") ||
		!strings.Contains(gotAuth, "SignedHeaders=host;x-amz-content-sha256;x-amz-date") ||
		!strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 ") {
		t.Fatalf("authorization = %q", gotAuth)
	}
	if string(gotBody) != string(body) {
		t.Fatalf("body = %q", gotBody)
	}
}

func TestPutMissingConfig(t *testing.T) {
	client := New(Config{})
	if _, err := client.Put(context.Background(), "a", []byte("x"), "text/plain"); err == nil {
		t.Fatal("expected ErrNotConfigured")
	}
}

func TestDeleteFakeS3(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotHash string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.RequestURI
		gotAuth = r.Header.Get("Authorization")
		gotHash = r.Header.Get("X-Amz-Content-Sha256")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := New(Config{
		Endpoint: srv.URL, Bucket: "bucket", Region: "us-east-1",
		AccessKey: "AK", SecretKey: "SK", PublicURL: "https://cdn.example",
	})
	if err := client.Delete(context.Background(), "chat/a b.mp4"); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodDelete {
		t.Fatalf("method = %s", gotMethod)
	}
	if gotPath != "/bucket/chat/a%20b.mp4" {
		t.Fatalf("path = %s", gotPath)
	}
	if !strings.Contains(gotAuth, "AWS4-HMAC-SHA256") || gotHash != emptySHA {
		t.Fatalf("auth=%q hash=%q", gotAuth, gotHash)
	}

	notFound := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer notFound.Close()
	c2 := New(Config{
		Endpoint: notFound.URL, Bucket: "bucket", Region: "us-east-1",
		AccessKey: "AK", SecretKey: "SK", PublicURL: "https://cdn.example",
	})
	if err := c2.Delete(context.Background(), "gone.mp4"); err != nil {
		t.Fatalf("404 should be success: %v", err)
	}
}
