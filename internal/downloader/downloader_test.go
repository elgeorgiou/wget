package downloader

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDownloadFileStatus200(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("Hello World"))
			},
		),
	)
	defer server.Close()

	dir := t.TempDir()
	var output bytes.Buffer

	cfg := DownloadConfig{
		URL:       server.URL,
		OutputDir: dir,
		FileName:  "test",
		Out:       &output,
	}

	_, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	log := output.String()
	expected := []string{
		"start at ",
		"sending request, awaiting response... status 200 OK",
		"content size: 11 [~0.00MB]",
		"saving file to: ",
	}

	position := 0
	for _, line := range expected {
		index := strings.Index(log[position:], line)
		if index == -1 {
			t.Fatalf("Expected %q in order, got log:\n%s", line, log)
		}
		position += index + len(line)
	}
}
func TestDownloadFileStatus404(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
		),
	)
	defer server.Close()

	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL + "/missing.txt",
		OutputDir: dir,
	}

	_, err := DownloadFile(cfg)
	if err == nil {
		t.Fatalf("Expected error, got %v", err)
	}
	if contains404 := strings.Contains(err.Error(), "404"); !contains404 {
		t.Errorf("Error message should contain status code 404, got %q", err.Error())
	}

	expectedPath := filepath.Join(dir, "missing.txt")
	if _, err := os.Stat(expectedPath); !os.IsNotExist(err) {
		t.Fatalf("Expected file %s not to exist, got %v", expectedPath, err)
	}
}
func TestDownloadFileCustomName(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
		),
	)
	defer server.Close()
	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL,
		FileName:  "test",
		OutputDir: dir,
	}
	savedPath, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expectedPath := filepath.Join(dir, cfg.FileName)
	if savedPath != expectedPath {
		t.Errorf("Expected %v, got %v", expectedPath, savedPath)
	}
}
func TestDownloadFileCustomDir(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
		),
	)
	defer server.Close()
	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL + "/test.jpg",
		OutputDir: dir,
	}
	savedPath, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expected := filepath.Join(dir, "test.jpg")
	if savedPath != expected {
		t.Errorf("Expected %v, got %v", expected, savedPath)
	}
}
func TestDownloadFileTrailingSlash(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("Hello World"))
			},
		),
	)
	defer server.Close()

	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL + "/about/",
		OutputDir: dir,
	}

	savedPath, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := filepath.Join(dir, "index.html")
	if savedPath != expected {
		t.Errorf("Expected %v, got %v", expected, savedPath)
	}

	content, err := os.ReadFile(expected)
	if err != nil {
		t.Fatalf("Expected index.html to exist, got %v", err)
	}

	if string(content) != "Hello World" {
		t.Errorf("Expected Hello World, got %q", string(content))
	}
}
func TestDownloadFileCombinedFlags(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
		),
	)
	defer server.Close()
	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL + "/test.jpg",
		FileName:  "test",
		OutputDir: dir,
	}
	savedPath, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expected := filepath.Join(dir, "test")
	if savedPath != expected {
		t.Errorf("Expected %v, got %v", expected, savedPath)
	}
}
func TestDownloadFileSavesContent(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("Hello World"))
			},
		),
	)
	defer server.Close()
	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL,
		OutputDir: dir,
		FileName:  "test.txt",
	}
	savedPath, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expected := filepath.Join(dir, "test.txt")
	if savedPath != expected {
		t.Errorf("Expected %v, got %v", expected, savedPath)
	}
	content, err := os.ReadFile(savedPath)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if string(content) != "Hello World" {
		t.Errorf("Expected %v, got %v", "Hello World", string(content))

	}
}
func TestDownloadFileProgressLogged(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("Hello World"))
			},
		),
	)
	defer server.Close()
	buffer := bytes.Buffer{}
	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL,
		OutputDir: dir,
		FileName:  "test",
		Out:       &buffer,
	}
	_, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if buffer.String() == "" {
		t.Errorf("Expected progress output, got empty string")
	}
	if !strings.Contains(buffer.String(), "\r") {
		t.Errorf("Expected progress output to contain carriage return")
	}
}
func TestDownloadFileTimestamps(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("Hello World"))
			},
		),
	)
	defer server.Close()
	buffer := bytes.Buffer{}
	dir := t.TempDir()
	cfg := DownloadConfig{
		URL:       server.URL,
		OutputDir: dir,
		FileName:  "test",
		Out:       &buffer,
	}
	_, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expected := "\n\nDownloaded [" + server.URL + "]\n"
	if !strings.Contains(buffer.String(), expected) {
		t.Errorf("Expected %v, got %v", expected, buffer.String())
	}
	timestampPattern := regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}`)
	matches := timestampPattern.FindAllString(buffer.String(), -1)
	if len(matches) != 2 {
		t.Errorf("Expected 2 timestamps, found %d in output %q", len(matches), buffer.String())

	}
}
func TestDownloadFileNoProgress(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("Hello World"))
			},
		),
	)
	defer server.Close()

	var output bytes.Buffer
	dir := t.TempDir()

	cfg := DownloadConfig{
		URL:        server.URL,
		OutputDir:  dir,
		FileName:   "test",
		Out:        &output,
		NoProgress: true,
	}

	_, err := DownloadFile(cfg)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if strings.Contains(output.String(), "\r") {
		t.Errorf("Expected no progress bar, got %q", output.String())
	}

	if !strings.Contains(output.String(), "Downloaded [") {
		t.Errorf("Expected download summary, got %q", output.String())
	}
}
func TestDownloadFileProgressNoLeftover(t *testing.T) {
	const chunk = 64 * 1024
	const chunks = 4

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(chunk*chunks))
		for i := 0; i < chunks; i++ {
			w.Write(bytes.Repeat([]byte("a"), chunk))
			w.(http.Flusher).Flush()
			time.Sleep(20 * time.Millisecond)
		}
	}))
	defer srv.Close()

	var out bytes.Buffer
	_, err := DownloadFile(DownloadConfig{
		URL:       srv.URL + "/file.bin",
		OutputDir: t.TempDir(),
		Out:       &out,
	})
	if err != nil {
		t.Fatal(err)
	}

	segments := strings.Split(out.String(), "\r")
	if len(segments) < 2 {
		t.Fatal("expected progress output")
	}

	// Simulate a terminal: each \r rewrites from column 0 without erasing.
	var screen []byte
	lastLine := ""
	for _, seg := range segments[1:] {
		bar := seg
		if i := strings.Index(seg, "\n"); i >= 0 {
			bar = seg[:i]
		}
		if len(bar) >= len(screen) {
			screen = []byte(bar)
		} else {
			copy(screen, bar)
		}
		lastLine = strings.TrimRight(bar, " ")
	}

	if got := strings.TrimRight(string(screen), " "); got != lastLine {
		t.Fatalf("leftover characters on screen:\n got %q\nwant %q", got, lastLine)
	}
}

func TestDownloadFileNilOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	}))
	defer srv.Close()

	_, err := DownloadFile(DownloadConfig{
		URL:       srv.URL + "/file.txt",
		OutputDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
}
