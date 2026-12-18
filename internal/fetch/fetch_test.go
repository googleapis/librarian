// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package fetch

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/cache"
)

const (
	testGitHubDn       = "https://localhost:12345"
	archivePathTrailer = "/archive/5d5b1bf126485b0e2c972bac41b376438601e266.tar.gz"
	closedServerURL    = "https://127.0.0.1:54321"
)

const (
	testCommit = "abc123"
	testRepo   = "github.com/googleapis/googleapis"
	testSHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

	testExtractedDir = "github.com/googleapis/googleapis@abc123/"
	testTarball      = "download/github.com/googleapis/googleapis@abc123.tar.gz"
)

func TestTarballPath(t *testing.T) {
	const cachedir = "/tmp/cache"

	got := tarballPath(cachedir, testRepo, testCommit)
	want := filepath.Join(cachedir, testTarball)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestExtractedDir(t *testing.T) {
	cachedir := t.TempDir()
	want := filepath.Join(cachedir, testExtractedDir)
	if err := os.MkdirAll(want, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(want, "test.txt"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := extractedDir(cachedir, testRepo, testCommit)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestExtractDir_Empty(t *testing.T) {
	cachedir := t.TempDir()
	if _, err := extractedDir(cachedir, testRepo, testCommit); err == nil {
		t.Fatal("expected error for non-existent directory")
	}
}

func TestRepo_ExtractedDirExists(t *testing.T) {
	cachedir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cachedir)

	extractedDir := filepath.Join(cachedir, testExtractedDir)
	if err := os.MkdirAll(extractedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extractedDir, "test.txt"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Repo(t.Context(), testRepo, testCommit, testSHA256)
	if err != nil {
		t.Fatal(err)
	}

	if diff := cmp.Diff(extractedDir, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestRepo_TarballExists(t *testing.T) {
	cachedir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cachedir)

	tarballPath := filepath.Join(cachedir, testTarball)
	if err := os.MkdirAll(filepath.Dir(tarballPath), 0o755); err != nil {
		t.Fatal(err)
	}

	tarballData := createTestTarball(t, "test-repo-abc123", map[string]string{
		"README.md": "# Test Repo",
		"main.go":   "package main",
	})
	if err := os.WriteFile(tarballPath, tarballData, 0o644); err != nil {
		t.Fatal(err)
	}

	sha := fmt.Sprintf("%x", sha256.Sum256(tarballData))
	got, err := Repo(t.Context(), testRepo, testCommit, sha)
	if err != nil {
		t.Fatal(err)
	}

	extractedDir := filepath.Join(cachedir, testExtractedDir)
	if diff := cmp.Diff(extractedDir, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if _, err := os.Stat(filepath.Join(got, "README.md")); err != nil {
		t.Errorf("expected README.md to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(got, "main.go")); err != nil {
		t.Errorf("expected main.go to exist: %v", err)
	}
}

func TestRepo_MismatchTarball(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cacheDir)
	// Set up a mock web server to fetch a tarball.
	tarballData := createTestTarball(t, "googleapis-"+testCommit, map[string]string{
		"README.md":                    "# googleapis",
		"google/api/annotations.proto": "syntax = \"proto3\";",
	})
	expectedSHA := fmt.Sprintf("%x", sha256.Sum256(tarballData))

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/archive/"+testCommit+".tar.gz") {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(tarballData)
	}))
	defer server.Close()

	defer func(t http.RoundTripper) { http.DefaultTransport = t }(http.DefaultTransport)
	http.DefaultTransport = server.Client().Transport
	// Create an empty tarball file in the cache directory.
	repo := strings.TrimPrefix(server.URL, "https://")
	downloadDir := filepath.Join(cacheDir, "download")
	if err := os.MkdirAll(downloadDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tarballName := fmt.Sprintf("%s@%s.tar.gz", repo, testCommit)
	f, err := os.Create(filepath.Join(downloadDir, tarballName))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	got, err := Repo(t.Context(), repo, testCommit, expectedSHA)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(got, "README.md")); err != nil {
		t.Errorf("expected README.md to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(got, "google/api/annotations.proto")); err != nil {
		t.Errorf("expected google/api/annotations.proto to exist: %v", err)
	}

	tarballPath := tarballPath(cacheDir, repo, testCommit)
	if _, err := os.Stat(tarballPath); err != nil {
		t.Errorf("expected tarball to be cached at %q: %v", tarballPath, err)
	}
}

func TestRepo_Download(t *testing.T) {
	cachedir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cachedir)

	tarballData := createTestTarball(t, "googleapis-"+testCommit, map[string]string{
		"README.md":                    "# googleapis",
		"google/api/annotations.proto": "syntax = \"proto3\";",
	})

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/archive/"+testCommit+".tar.gz") {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(tarballData)
	}))
	defer server.Close()

	defer func(t http.RoundTripper) { http.DefaultTransport = t }(http.DefaultTransport)
	http.DefaultTransport = server.Client().Transport

	repo := strings.TrimPrefix(server.URL, "https://")
	expectedSHA := fmt.Sprintf("%x", sha256.Sum256(tarballData))
	got, err := Repo(t.Context(), repo, testCommit, expectedSHA)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(got, "README.md")); err != nil {
		t.Errorf("expected README.md to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(got, "google/api/annotations.proto")); err != nil {
		t.Errorf("expected google/api/annotations.proto to exist: %v", err)
	}

	tarballPath := tarballPath(cachedir, repo, testCommit)
	if _, err := os.Stat(tarballPath); err != nil {
		t.Errorf("expected tarball to be cached at %q: %v", tarballPath, err)
	}
}

func TestRepo_ContextDeadlineExceeded(t *testing.T) {
	cachedir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cachedir)

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	defer func(t http.RoundTripper) { http.DefaultTransport = t }(http.DefaultTransport)
	http.DefaultTransport = server.Client().Transport

	// very short timeout to trigger context deadline exceeded.
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	repo := strings.TrimPrefix(server.URL, "https://")
	_, err := Repo(ctx, repo, testCommit, "any-sha")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected context.DeadlineExceeded, got: %v", err)
	}
}

func TestRepoFromArchiveLink(t *testing.T) {
	got, err := repoFromArchiveLink(testGitHubDn, testGitHubDn+"/org-name/repo-name"+archivePathTrailer)
	if err != nil {
		t.Fatal(err)
	}
	want := &RepoRef{
		Org:  "org-name",
		Name: "repo-name",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestRepoFromArchiveLink_Error(t *testing.T) {
	for _, test := range []struct {
		name        string
		archiveLink string
	}{
		{
			name:        "URL path does not match prefix",
			archiveLink: "too-short",
		},
		{
			name:        "URL path has only one component after prefix removal",
			archiveLink: testGitHubDn + "/org",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got, err := repoFromArchiveLink(testGitHubDn, test.archiveLink); err == nil {
				t.Errorf("expected an error, got=%v", got)
			}
		})
	}
}

func TestSha256(t *testing.T) {
	const (
		tarballPath           = "/googleapis/googleapis/archive/5d5b1bf126485b0e2c972bac41b376438601e266.tar.gz"
		latestShaContents     = "The quick brown fox jumps over the lazy dog"
		latestShaContentsHash = "d7a8fbb307d7809469ca9abcb0082e4f8d5651e46d3cdb762d02d0bf37c9e592"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != tarballPath {
			t.Fatalf("unexpected request path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(latestShaContents))
	}))
	defer server.Close()

	got, err := urlSha256(server.URL + tarballPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != latestShaContentsHash {
		t.Errorf("Sha256() = %q, want %q", got, latestShaContentsHash)
	}
}

func TestSha256Error(t *testing.T) {
	for _, test := range []struct {
		name string
		url  string
	}{
		{
			name: "http status error",
			url: func() string {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte("ERROR - bad request"))
				}))
				t.Cleanup(server.Close)
				return server.URL + "/test"
			}(),
		},
		{
			name: "invalid url",
			url:  closedServerURL,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := urlSha256(test.url); err == nil {
				t.Error("expected an error from Sha256()")
			}
		})
	}
}

func TestLatestSha(t *testing.T) {
	const (
		getLatestShaPath  = "/repos/googleapis/googleapis/commits/master"
		expectedCommitSha = "5d5b1bf126485b0e2c972bac41b376438601e266"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != getLatestShaPath {
			t.Fatalf("unexpected request path %q", r.URL.Path)
		}
		got := r.Header.Get("Accept")
		want := "application/vnd.github.VERSION.sha"
		if got != want {
			t.Fatalf("mismatched Accept header for %q, got=%q, want=%s", r.URL.Path, got, want)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(expectedCommitSha))
	}))
	defer server.Close()

	got, err := latestSha(server.URL + getLatestShaPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != expectedCommitSha {
		t.Errorf("LatestSha() = %q, want %q", got, expectedCommitSha)
	}
}

func TestLatestShaError(t *testing.T) {
	for _, test := range []struct {
		name string
		url  string
	}{
		{
			name: "http status error",
			url: func() string {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte("ERROR - bad request"))
				}))
				t.Cleanup(server.Close)
				return server.URL + "/test"
			}(),
		},
		{
			name: "invalid url",
			url:  closedServerURL,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := latestSha(test.url); err == nil {
				t.Error("expected an error from LatestSha()")
			}
		})
	}
}

func TestTarballLink(t *testing.T) {
	for _, test := range []struct {
		githubDownload string
		repo           *RepoRef
		sha            string
		want           string
	}{
		{
			githubDownload: "https://github.com",
			repo:           &RepoRef{Org: "googleapis", Name: "googleapis"},
			sha:            "abc123",
			want:           "https://github.com/googleapis/googleapis/archive/abc123.tar.gz",
		},
		{
			githubDownload: "https://test.example.com",
			repo:           &RepoRef{Org: "my-org", Name: "my-repo"},
			sha:            "def456",
			want:           "https://test.example.com/my-org/my-repo/archive/def456.tar.gz",
		},
	} {
		got := tarballLink(test.githubDownload, test.repo, test.sha)
		if got != test.want {
			t.Errorf("tarballLink() = %q, want %q", got, test.want)
		}
	}
}

func TestDownload_TgzExists(t *testing.T) {
	testDir := t.TempDir()
	tarball := makeTestContents(t)
	target := path.Join(testDir, "existing-file")
	if err := os.WriteFile(target, tarball.Contents, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Download(t.Context(), target, "https://unused/placeholder.tar.gz", tarball.Sha256); err != nil {
		t.Fatal(err)
	}
}

func TestDownload_NeedsDownload(t *testing.T) {
	testDir := t.TempDir()
	tarball := makeTestContents(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/placeholder.tar.gz" {
			t.Errorf("Expected to request '/placeholder.tar.gz', got: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(tarball.Contents)
	}))
	defer server.Close()

	expected := path.Join(testDir, "new-file")
	if err := Download(t.Context(), expected, server.URL+"/placeholder.tar.gz", tarball.Sha256); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(expected)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(tarball.Contents, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestDownload_ChecksumMismatch(t *testing.T) {
	testDir := t.TempDir()
	tarball := makeTestContents(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(tarball.Contents)
	}))
	defer server.Close()

	target := path.Join(testDir, "target-file")
	wrongSha := "0000000000000000000000000000000000000000000000000000000000000000"

	err := Download(t.Context(), target, server.URL+"/test.tar.gz", wrongSha)
	if !errors.Is(err, errChecksumMismatch) {
		t.Fatalf("expected errChecksumMismatch, got: %v", err)
	}
	if _, err := os.Stat(target); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("target file should not exist after checksum failure: %v", err)
	}
}

func TestDownload_ContextCanceled(t *testing.T) {
	testDir := t.TempDir()
	// Set up a mock web server that sleeps to simulate a long download.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond) // Ensure this is longer than the explicit cancelation
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	target := path.Join(testDir, "target-file")
	// Create a context that will be canceled explicitly after a short delay.
	ctx, cancel := context.WithCancel(t.Context())
	// Start a goroutine to cancel the context after a brief period,
	// so that `download` is still in progress when the cancellation occurs.
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := Download(ctx, target, server.URL+"/test.tar.gz", "any-sha")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
}

type contents struct {
	Sha256   string
	Contents []byte
}

func makeTestContents(t *testing.T) *contents {
	t.Helper()

	hasher := sha256.New()
	var data []byte
	for i := range 10 {
		line := fmt.Appendf(nil, "%08d the quick brown fox jumps over the lazy dog\n", i)
		data = append(data, line...)
		hasher.Write(line)
	}

	return &contents{
		Sha256:   fmt.Sprintf("%x", hasher.Sum(nil)),
		Contents: data,
	}
}

func TestExtractTarball(t *testing.T) {
	tarballData := createTestTarball(t, "repo-abc123", map[string]string{
		"README.md":     "# Test Repo",
		"src/main.go":   "package main",
		"docs/guide.md": "# Guide",
	})

	tarballPath := path.Join(t.TempDir(), "test.tar.gz")
	if err := os.WriteFile(tarballPath, tarballData, 0o644); err != nil {
		t.Fatal(err)
	}

	destDir := t.TempDir()
	if err := extractTarball(tarballPath, destDir); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		path string
		want string
	}{
		{"README", "README.md", "# Test Repo"},
		{"main.go", "src/main.go", "package main"},
		{"guide", "docs/guide.md", "# Guide"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := os.ReadFile(path.Join(destDir, test.path))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}

	// Verify that the top-level directory itself was not created.
	if _, err := os.Stat(path.Join(destDir, "repo-abc123")); err == nil {
		t.Error("top-level directory should not be created")
	}
}

func createTestTarball(t *testing.T, topLevelDir string, files map[string]string) []byte {
	t.Helper()

	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	for filePath, content := range files {
		fullPath := filePath
		if topLevelDir != "" {
			fullPath = topLevelDir + "/" + filePath
		}
		hdr := &tar.Header{
			Name: fullPath,
			Mode: 0o644,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}

	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractTarball_Error(t *testing.T) {
	for _, test := range []struct {
		name        string
		tarballPath func(t *testing.T) string // Function to create the test file
		dest        func(t *testing.T) string
		wantErr     error
	}{
		{
			name: "not a gzip file",
			tarballPath: func(t *testing.T) string {
				p := path.Join(t.TempDir(), "file.txt")
				if err := os.WriteFile(p, []byte("not a tarball"), 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			},
			dest: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: gzip.ErrHeader,
		},
		{
			name: "gzipped but not a tar file",
			tarballPath: func(t *testing.T) string {
				var buf bytes.Buffer
				gw := gzip.NewWriter(&buf)
				if _, err := gw.Write([]byte("not a tar file")); err != nil {
					t.Fatal(err)
				}
				if err := gw.Close(); err != nil {
					t.Fatal(err)
				}
				p := path.Join(t.TempDir(), "file.gz")
				if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			},
			dest: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: io.ErrUnexpectedEOF,
		},
		{
			name: "unsupported file type",
			tarballPath: func(t *testing.T) string {
				var buf bytes.Buffer
				gw := gzip.NewWriter(&buf)
				tw := tar.NewWriter(gw)
				hdr := &tar.Header{
					Typeflag: tar.TypeBlock,
					Name:     "repo-abc123/src/block.dev",
					Mode:     0o644,
				}
				if err := tw.WriteHeader(hdr); err != nil {
					t.Fatal(err)
				}
				if err := tw.Close(); err != nil {
					t.Fatal(err)
				}
				if err := gw.Close(); err != nil {
					t.Fatal(err)
				}
				p := path.Join(t.TempDir(), "unsupported.tar.gz")
				if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			},
			dest: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: errUnsupportedFileType,
		},
		{
			name: "absolute symlink",
			tarballPath: func(t *testing.T) string {
				var buf bytes.Buffer
				gw := gzip.NewWriter(&buf)
				tw := tar.NewWriter(gw)

				hdr := &tar.Header{
					Typeflag: tar.TypeSymlink,
					Name:     "repo-abc123/src/link.txt",
					Linkname: "/etc/passwd",
					Mode:     0o777,
				}
				if err := tw.WriteHeader(hdr); err != nil {
					t.Fatal(err)
				}
				if err := tw.Close(); err != nil {
					t.Fatal(err)
				}
				if err := gw.Close(); err != nil {
					t.Fatal(err)
				}
				p := path.Join(t.TempDir(), "abs-symlink.tar.gz")
				if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			},
			dest: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: errAbsSymlinks,
		},
		{
			name: "escaping symlink",
			tarballPath: func(t *testing.T) string {
				var buf bytes.Buffer
				gw := gzip.NewWriter(&buf)
				tw := tar.NewWriter(gw)

				hdr := &tar.Header{
					Typeflag: tar.TypeSymlink,
					Name:     "repo-abc123/src/link.txt",
					Linkname: "../../../escape.txt",
					Mode:     0o777,
				}
				if err := tw.WriteHeader(hdr); err != nil {
					t.Fatal(err)
				}
				if err := tw.Close(); err != nil {
					t.Fatal(err)
				}
				if err := gw.Close(); err != nil {
					t.Fatal(err)
				}
				p := path.Join(t.TempDir(), "escaping-symlink.tar.gz")
				if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			},
			dest: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: errSymlinkEscape,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := extractTarball(test.tarballPath(t), test.dest(t))
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("got error %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestExtractTarball_PathError(t *testing.T) {
	for _, test := range []struct {
		name        string
		tarballPath func(t *testing.T) string // Function to create the test file
		dest        func(t *testing.T) string
	}{
		{
			name: "tarball does not exist",
			tarballPath: func(t *testing.T) string {
				return "non-existent-file.tar.gz"
			},
			dest: func(t *testing.T) string {
				return t.TempDir()
			},
		},
		{
			name: "destination is a file",
			tarballPath: func(t *testing.T) string {
				tarballData := createTestTarball(t, "repo-abc123", map[string]string{"file.txt": "content"})
				p := path.Join(t.TempDir(), "test.tar.gz")
				if err := os.WriteFile(p, tarballData, 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			},
			dest: func(t *testing.T) string {
				p := path.Join(t.TempDir(), "destfile")
				if err := os.WriteFile(p, []byte("i am a file"), 0o644); err != nil {
					t.Fatal(err)
				}
				return p
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := extractTarball(test.tarballPath(t), test.dest(t))
			if _, ok := errors.AsType[*fs.PathError](err); !ok {
				t.Fatalf("got error %v, want *fs.PathError", err)
			}
		})
	}
}

func TestDownload_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		target  func(t *testing.T) string
		url     func(t *testing.T) string
		sha     string
		wantErr bool
	}{
		{
			name: "http fails after 3 retries",
			target: func(t *testing.T) string {
				return path.Join(t.TempDir(), "target")
			},
			url: func(t *testing.T) string {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
				}))
				t.Cleanup(server.Close)
				return server.URL
			},
			sha:     "any-sha",
			wantErr: true,
		},
		{
			name: "cannot create parent directory",
			target: func(t *testing.T) string {
				// Create a read-only directory to trigger a permission error.
				readOnlyDir := path.Join(t.TempDir(), "read-only")
				if err := os.Mkdir(readOnlyDir, 0o555); err != nil { // Read and execute only
					t.Fatal(err)
				}
				t.Cleanup(func() {
					// Restore permissions so the temp dir can be cleaned up.
					os.Chmod(readOnlyDir, 0o755)
				})
				return path.Join(readOnlyDir, "subdir", "target")
			},
			url: func(t *testing.T) string {
				return "https://any-url"
			},
			sha:     "any-sha",
			wantErr: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			defaultBackoff = time.Millisecond
			t.Cleanup(func() {
				defaultBackoff = 10 * time.Second
			})
			err := Download(context.Background(), test.target(t), test.url(t), test.sha)
			if (err != nil) != test.wantErr {
				t.Errorf("Download() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestDownload_EmptySha(t *testing.T) {
	target := path.Join(t.TempDir(), "target")
	err := Download(t.Context(), target, "https://any-url", "")
	if !errors.Is(err, errMissingSHA256) {
		t.Errorf("expected errMissingSHA256, got: %v", err)
	}
}

func TestLatestCommitAndChecksum(t *testing.T) {
	const (
		expectedMasterCommit          = "testcommit123"
		expectedMasterTarballContents = "mock tarball content for master commit checksum"
		expectedBranchCommit          = "testothercommit123"
		expectedBranchTarballContents = "mock tarball content for other branch commit checksum"
		testOrg                       = "testorg"
		testRepo                      = "testrepo"
		testBranch                    = "testbranch"
	)
	// Calculate the expected SHA256 for the tarball contents.
	hasher := sha256.New()
	hasher.Write([]byte(expectedMasterTarballContents))
	expectedTarballSHA256 := fmt.Sprintf("%x", hasher.Sum(nil))

	hasher.Reset()
	hasher.Write([]byte(expectedBranchTarballContents))
	expectedBranchTarballSHA256 := fmt.Sprintf("%x", hasher.Sum(nil))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var responseBody string
		switch r.URL.Path {
		case fmt.Sprintf("/repos/%s/%s/commits/%s", testOrg, testRepo, DefaultBranchMaster):
			// Mock response for LatestSha call
			w.Header().Set("Accept", "application/vnd.github.VERSION.sha")
			responseBody = expectedMasterCommit
		case fmt.Sprintf("/%s/%s/archive/%s.tar.gz", testOrg, testRepo, expectedMasterCommit):
			// Mock response for Sha256 call (tarball download)
			responseBody = expectedMasterTarballContents
		case fmt.Sprintf("/repos/%s/%s/commits/%s", testOrg, testRepo, testBranch):
			// Mock response for LatestSha call
			w.Header().Set("Accept", "application/vnd.github.VERSION.sha")
			responseBody = expectedBranchCommit
		case fmt.Sprintf("/%s/%s/archive/%s.tar.gz", testOrg, testRepo, expectedBranchCommit):
			// Mock response for Sha256 call (tarball download)
			responseBody = expectedBranchTarballContents
		default:
			t.Errorf("unexpected request path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	}))
	defer server.Close()

	endpoints := &Endpoints{
		API:      server.URL,
		Download: server.URL,
	}

	for _, test := range []struct {
		name              string
		repo              *RepoRef
		wantCommit        string
		wantTarballSHA256 string
	}{
		{
			name: "default branch master",
			repo: &RepoRef{
				Org:    testOrg,
				Name:   testRepo,
				Branch: DefaultBranchMaster,
			},
			wantCommit:        expectedMasterCommit,
			wantTarballSHA256: expectedTarballSHA256,
		},
		{
			name: "specific repo branch",
			repo: &RepoRef{
				Org:    testOrg,
				Name:   testRepo,
				Branch: testBranch,
			},
			wantCommit:        expectedBranchCommit,
			wantTarballSHA256: expectedBranchTarballSHA256,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotCommit, gotSha256, err := LatestCommitAndChecksum(endpoints, test.repo)
			if err != nil {
				t.Fatalf("LatestCommitAndChecksum() error = %v, wantErr %v", err, nil)
			}
			if gotCommit != test.wantCommit {
				t.Errorf("LatestCommitAndChecksum() gotCommit = %q, want %q", gotCommit, test.wantCommit)
			}
			if gotSha256 != test.wantTarballSHA256 {
				t.Errorf("LatestCommitAndChecksum() gotSha256 = %q, want %q", gotSha256, test.wantTarballSHA256)
			}
		})
	}
}

func TestDownload_RetryErrorIncludesLastFailure(t *testing.T) {
	defaultBackoff = time.Millisecond
	t.Cleanup(func() {
		defaultBackoff = 10 * time.Second
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	target := path.Join(t.TempDir(), "target-file")
	err := Download(t.Context(), target, server.URL+"/test.tar.gz", "any-sha")
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "<nil>") {
		t.Errorf("error should contain the last failure, not <nil>: %v", err)
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error should mention the HTTP status code: %v", err)
	}
}

func TestDownload_RetrySucceeds(t *testing.T) {
	defaultBackoff = time.Millisecond
	t.Cleanup(func() {
		defaultBackoff = 10 * time.Second
	})
	tarball := makeTestContents(t)
	var requestCount int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(tarball.Contents)
	}))
	defer server.Close()

	target := path.Join(t.TempDir(), "target-file")
	if err := Download(t.Context(), target, server.URL+"/test.tar.gz", tarball.Sha256); err != nil {
		t.Fatal(err)
	}

	if requestCount != 3 {
		t.Errorf("expected 3 requests, got %d", requestCount)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(tarball.Contents, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestLatestCommitAndChecksumFailure(t *testing.T) {
	const (
		commit   = "test-commit-sha"
		testOrg  = "test-org"
		testRepo = "test-repo"
	)

	t.Run("LatestSha fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Fail the first call, which is to get the latest SHA
			http.Error(w, "failed to get latest sha", http.StatusInternalServerError)
		}))
		defer server.Close()

		endpoints := &Endpoints{API: server.URL, Download: server.URL}
		repo := &RepoRef{Org: testOrg, Name: testRepo}

		_, _, err := LatestCommitAndChecksum(endpoints, repo)
		if err == nil {
			t.Error("expected an error when LatestSha fails, but got nil")
		}
	})

	t.Run("Sha256 fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The first call is for the latest SHA, which should succeed.
			if strings.HasSuffix(r.URL.Path, "/commits/master") {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(commit))
				return
			}
			// The second call is for the tarball, which should fail.
			http.Error(w, "failed to download tarball", http.StatusInternalServerError)
		}))
		defer server.Close()

		endpoints := &Endpoints{API: server.URL, Download: server.URL}
		repo := &RepoRef{Org: testOrg, Name: testRepo}

		_, _, err := LatestCommitAndChecksum(endpoints, repo)
		if err == nil {
			t.Error("expected an error when Sha256 fails, but got nil")
		}
	})
}

func TestExtractTarball_Symlink(t *testing.T) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	fileHdr := &tar.Header{
		Typeflag: tar.TypeReg,
		Name:     "repo-abc123/src/file.txt",
		Mode:     0o644,
		Size:     4,
	}
	if err := tw.WriteHeader(fileHdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("data")); err != nil {
		t.Fatal(err)
	}

	linkHdr := &tar.Header{
		Typeflag: tar.TypeSymlink,
		Name:     "repo-abc123/src/link.txt",
		Linkname: "file.txt",
		Mode:     0o777,
	}
	if err := tw.WriteHeader(linkHdr); err != nil {
		t.Fatal(err)
	}

	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}

	tarballPath := filepath.Join(t.TempDir(), "test-symlink.tar.gz")
	if err := os.WriteFile(tarballPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	destDir := t.TempDir()
	if err := extractTarball(tarballPath, destDir); err != nil {
		t.Fatal(err)
	}

	linkPath := filepath.Join(destDir, "src/link.txt")
	gotTarget, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("failed to read symlink: %v", err)
	}
	if gotTarget != "file.txt" {
		t.Errorf("symlink target = %q, want %q", gotTarget, "file.txt")
	}
}

func TestReleaseArchive_Download(t *testing.T) {
	cachedir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cachedir)

	tarballData := createTestTarball(t, "", map[string]string{
		"README.txt":                         "showcase protos",
		"./dot-prefixed.txt":                 "normalized",
		"google/showcase/v1beta1/echo.proto": "syntax = \"proto3\";",
		"google/api/annotations.proto":       "syntax = \"proto3\";",
	})
	expectedSHA := fmt.Sprintf("%x", sha256.Sum256(tarballData))

	var requests int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/releases/download/v0.45.0/gapic-showcase-0.45.0-protos.tar.gz" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(tarballData)
	}))
	defer server.Close()

	defer func(tr http.RoundTripper) { http.DefaultTransport = tr }(http.DefaultTransport)
	http.DefaultTransport = server.Client().Transport

	repo := strings.TrimPrefix(server.URL, "https://")
	rel := Release{
		AssetPattern: "gapic-showcase-%s-protos.tar.gz",
		DestSubdir:   "schema",
		StripTopDir:  false,
	}

	got, err := ReleaseArchive(t.Context(), repo, "0.45.0", expectedSHA, rel)
	if err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}

	for _, relPath := range []string{
		"schema/README.txt",
		"schema/dot-prefixed.txt",
		"schema/google/showcase/v1beta1/echo.proto",
		"schema/google/api/annotations.proto",
	} {
		if _, err := os.Stat(filepath.Join(got, relPath)); err != nil {
			t.Errorf("expected %s to exist: %v", relPath, err)
		}
	}
	if _, err := os.Stat(filepath.Join(got, "google/api/annotations.proto")); err == nil {
		t.Error("expected google/api/annotations.proto not to exist at cache root")
	}

	cachedTgz := tarballPath(cachedir, repo, "gapic-showcase-0.45.0-protos")
	if _, err := os.Stat(cachedTgz); err != nil {
		t.Errorf("expected tarball to be cached at %q: %v", cachedTgz, err)
	}

	// Verify v-prefixed version hits the same extracted cache without re-downloading.
	gotCached, err := ReleaseArchive(t.Context(), repo, "v0.45.0", expectedSHA, rel)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(got, gotCached); diff != "" {
		t.Errorf("cached path mismatch (-want +got):\n%s", diff)
	}
	if requests != 1 {
		t.Errorf("requests after cache hit = %d, want 1", requests)
	}
}

func TestReleaseArchive_TarballExists(t *testing.T) {
	cachedir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cachedir)

	repo := "github.com/googleapis/gapic-showcase"
	tgz := tarballPath(cachedir, repo, "gapic-showcase-0.44.0-protos")
	if err := os.MkdirAll(filepath.Dir(tgz), 0o755); err != nil {
		t.Fatal(err)
	}
	tarballData := createTestTarball(t, "", map[string]string{
		"google/showcase/v1beta1/echo.proto": "syntax = \"proto3\";",
	})
	if err := os.WriteFile(tgz, tarballData, 0o644); err != nil {
		t.Fatal(err)
	}
	sha := fmt.Sprintf("%x", sha256.Sum256(tarballData))
	rel := Release{
		AssetPattern: "gapic-showcase-%s-protos.tar.gz",
		DestSubdir:   "schema",
		StripTopDir:  false,
	}

	got, err := ReleaseArchive(t.Context(), repo, "0.44.0", sha, rel)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(got, "schema/google/showcase/v1beta1/echo.proto")); err != nil {
		t.Errorf("expected extracted showcase proto: %v", err)
	}
}

func TestReleaseArchive_UnreadableCachedTarball(t *testing.T) {
	cachedir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cachedir)

	tarballData := createTestTarball(t, "", map[string]string{
		"google/showcase/v1beta1/echo.proto": "syntax = \"proto3\";",
	})
	expectedSHA := fmt.Sprintf("%x", sha256.Sum256(tarballData))

	var requests int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
		w.Write(tarballData)
	}))
	defer server.Close()

	defer func(tr http.RoundTripper) { http.DefaultTransport = tr }(http.DefaultTransport)
	http.DefaultTransport = server.Client().Transport

	repo := strings.TrimPrefix(server.URL, "https://")
	tgz := tarballPath(cachedir, repo, "gapic-showcase-0.45.0-protos")
	if err := os.MkdirAll(filepath.Dir(tgz), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tgz, []byte("unreadable"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.Chmod(tgz, 0o644)
	})
	if f, err := os.Open(tgz); err == nil {
		f.Close()
		t.Skip("file remains readable (running as root)")
	}

	rel := Release{
		AssetPattern: "gapic-showcase-%s-protos.tar.gz",
		DestSubdir:   "schema",
		StripTopDir:  false,
	}
	got, err := ReleaseArchive(t.Context(), repo, "0.45.0", expectedSHA, rel)
	if err != nil {
		t.Fatalf("ReleaseArchive() error = %v, want nil", err)
	}
	if requests != 1 {
		t.Errorf("requests = %d, want 1", requests)
	}
	if _, err := os.Stat(filepath.Join(got, "schema/google/showcase/v1beta1/echo.proto")); err != nil {
		t.Errorf("expected extracted showcase proto: %v", err)
	}
}

func TestReleaseArchive_Errors(t *testing.T) {
	tarballData := createTestTarball(t, "", map[string]string{"a.txt": "ok"})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(tarballData)
	}))
	defer server.Close()

	defer func(tr http.RoundTripper) { http.DefaultTransport = tr }(http.DefaultTransport)
	http.DefaultTransport = server.Client().Transport

	repo := strings.TrimPrefix(server.URL, "https://")
	const defaultPattern = "gapic-showcase-%s-protos.tar.gz"

	for _, test := range []struct {
		name         string
		version      string
		sha256       string
		assetPattern string
		wantErr      error
	}{
		{
			name:         "empty version",
			version:      "   ",
			sha256:       "abc",
			assetPattern: defaultPattern,
			wantErr:      errEmptyVersion,
		},
		{
			name:         "path traversal version",
			version:      "../0.45.0",
			sha256:       "abc",
			assetPattern: defaultPattern,
			wantErr:      errInvalidVersion,
		},
		{
			name:         "slash in version",
			version:      "0.45.0/bad",
			sha256:       "abc",
			assetPattern: defaultPattern,
			wantErr:      errInvalidVersion,
		},
		{
			name:         "empty asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "whitespace asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "   ",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "path traversal in asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "../escape-%s.tar.gz",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "slash in asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "dir/asset-%s.tar.gz",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "backslash in asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: `dir\asset-%s.tar.gz`,
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "dot asset name",
			version:      ".",
			sha256:       "abc",
			assetPattern: "%s.tar.gz",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "non-tar.gz asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "gapic-showcase-%s-protos.zip",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "missing format verb in asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "gapic-showcase-protos.tar.gz",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "extra format verb in asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "gapic-showcase-%s-%s.tar.gz",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "wrong format verb in asset pattern",
			version:      "0.45.0",
			sha256:       "abc",
			assetPattern: "gapic-showcase-%d-protos.tar.gz",
			wantErr:      errInvalidAssetPattern,
		},
		{
			name:         "missing sha256",
			version:      "0.45.0",
			sha256:       "",
			assetPattern: defaultPattern,
			wantErr:      errMissingSHA256,
		},
		{
			name:         "checksum mismatch",
			version:      "0.45.0",
			sha256:       "deadbeef",
			assetPattern: defaultPattern,
			wantErr:      errChecksumMismatch,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(cache.EnvLibrarianCache, t.TempDir())
			rel := Release{AssetPattern: test.assetPattern, DestSubdir: "schema"}
			_, err := ReleaseArchive(t.Context(), repo, test.version, test.sha256, rel)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("ReleaseArchive() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestReleaseAssetName_TrimWhitespace(t *testing.T) {
	gotAsset, gotKey, err := releaseAssetName("  gapic-showcase-%s-protos.tar.gz  ", "0.45.0")
	if err != nil {
		t.Fatalf("releaseAssetName() error = %v, want nil", err)
	}
	if gotAsset != "gapic-showcase-0.45.0-protos.tar.gz" {
		t.Errorf("assetName = %q, want %q", gotAsset, "gapic-showcase-0.45.0-protos.tar.gz")
	}
	if gotKey != "gapic-showcase-0.45.0-protos" {
		t.Errorf("cacheKey = %q, want %q", gotKey, "gapic-showcase-0.45.0-protos")
	}
}

func TestExtractTarballWithOptions_FlatAndSecurity(t *testing.T) {
	t.Run("flat tarball skips dot dir and keeps root files", func(t *testing.T) {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gw)
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: "./", Mode: 0o755}); err != nil {
			t.Fatal(err)
		}
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "root.txt", Mode: 0o644, Size: 4}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte("root")); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gw.Close(); err != nil {
			t.Fatal(err)
		}

		tgz := filepath.Join(t.TempDir(), "flat.tar.gz")
		if err := os.WriteFile(tgz, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		dest := t.TempDir()
		if err := extractTarballWithOptions(tgz, dest, "", false); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dest, "root.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "root" {
			t.Errorf("root.txt = %q, want %q", got, "root")
		}
	})

	t.Run("showcase relative symlink within cache root succeeds under schema subdir", func(t *testing.T) {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gw)
		if err := tw.WriteHeader(&tar.Header{
			Typeflag: tar.TypeSymlink,
			Name:     "google/showcase/v1beta1/compliance_suite.json",
			Linkname: "../../../../server/services/compliance_suite.json",
			Mode:     0o777,
		}); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gw.Close(); err != nil {
			t.Fatal(err)
		}

		tgz := filepath.Join(t.TempDir(), "showcase-symlink.tar.gz")
		if err := os.WriteFile(tgz, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		rootDir := t.TempDir()
		if err := extractTarballWithOptions(tgz, rootDir, "schema", false); err != nil {
			t.Fatalf("extractTarballWithOptions() error = %v, want nil", err)
		}
		gotLink, err := os.Readlink(filepath.Join(rootDir, "schema/google/showcase/v1beta1/compliance_suite.json"))
		if err != nil {
			t.Fatal(err)
		}
		if gotLink != "../../../../server/services/compliance_suite.json" {
			t.Errorf("symlink target = %q, want ../../../../server/services/compliance_suite.json", gotLink)
		}
	})

	t.Run("deeper symlink escaping cache root fails", func(t *testing.T) {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gw)
		if err := tw.WriteHeader(&tar.Header{
			Typeflag: tar.TypeSymlink,
			Name:     "google/showcase/v1beta1/bad.json",
			Linkname: "../../../../../escape.json",
			Mode:     0o777,
		}); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gw.Close(); err != nil {
			t.Fatal(err)
		}

		tgz := filepath.Join(t.TempDir(), "escape-symlink.tar.gz")
		if err := os.WriteFile(tgz, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		err := extractTarballWithOptions(tgz, t.TempDir(), "schema", false)
		if !errors.Is(err, errSymlinkEscape) {
			t.Errorf("extractTarballWithOptions() error = %v, want %v", err, errSymlinkEscape)
		}
	})

	t.Run("escaping destSubdir rejected", func(t *testing.T) {
		tgz := filepath.Join(t.TempDir(), "unused.tar.gz")
		err := extractTarballWithOptions(tgz, t.TempDir(), "../escape", false)
		if !errors.Is(err, errPathEscape) {
			t.Errorf("extractTarballWithOptions() error = %v, want %v", err, errPathEscape)
		}
	})

	for _, test := range []struct {
		name        string
		entryName   string
		stripTopDir bool
	}{
		{
			name:        "parent traversal in flat archive",
			entryName:   "../escape.txt",
			stripTopDir: false,
		},
		{
			name:        "nested parent traversal in flat archive",
			entryName:   "a/../../escape.txt",
			stripTopDir: false,
		},
		{
			name:        "absolute path in flat archive",
			entryName:   "/etc/passwd",
			stripTopDir: false,
		},
		{
			name:        "parent traversal after top-dir strip",
			entryName:   "repo-abc/../escape.txt",
			stripTopDir: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer
			gw := gzip.NewWriter(&buf)
			tw := tar.NewWriter(gw)
			if err := tw.WriteHeader(&tar.Header{
				Typeflag: tar.TypeReg,
				Name:     test.entryName,
				Mode:     0o644,
				Size:     4,
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := tw.Write([]byte("bad!")); err != nil {
				t.Fatal(err)
			}
			if err := tw.Close(); err != nil {
				t.Fatal(err)
			}
			if err := gw.Close(); err != nil {
				t.Fatal(err)
			}

			tgz := filepath.Join(t.TempDir(), "bad.tar.gz")
			if err := os.WriteFile(tgz, buf.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			err := extractTarballWithOptions(tgz, t.TempDir(), "", test.stripTopDir)
			if !errors.Is(err, errPathEscape) {
				t.Errorf("extractTarballWithOptions() error = %v, want %v", err, errPathEscape)
			}
		})
	}
}

type tarTestEntry struct {
	header tar.Header
	body   string
}

func writeTarGzEntries(t *testing.T, entries ...tarTestEntry) string {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for _, entry := range entries {
		hdr := entry.header
		if hdr.Typeflag == tar.TypeReg {
			hdr.Size = int64(len(entry.body))
		}
		if err := tw.WriteHeader(&hdr); err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte(entry.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	tgz := filepath.Join(t.TempDir(), "test.tar.gz")
	if err := os.WriteFile(tgz, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return tgz
}

func TestExtractTarballWithOptions_SymlinkConfinement(t *testing.T) {
	t.Run("file write through symlink pointing outside extractDir is blocked", func(t *testing.T) {
		rootDir := t.TempDir()
		tgz := writeTarGzEntries(t,
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeSymlink, Name: "link", Linkname: "../outside", Mode: 0o777}},
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeReg, Name: "link/pwned.txt", Mode: 0o644}, body: "bad"},
		)
		if err := extractTarballWithOptions(tgz, rootDir, "schema", false); err == nil {
			t.Fatal("extractTarballWithOptions() error = nil, want error")
		}
		if _, err := os.Stat(filepath.Join(rootDir, "outside", "pwned.txt")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("outside/pwned.txt stat error = %v, want fs.ErrNotExist", err)
		}
	})

	t.Run("direct file overwrite through symlink pointing outside extractDir is blocked", func(t *testing.T) {
		rootDir := t.TempDir()
		outsideFile := filepath.Join(rootDir, "outside.txt")
		if err := os.WriteFile(outsideFile, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}
		tgz := writeTarGzEntries(t,
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeSymlink, Name: "link.txt", Linkname: "../outside.txt", Mode: 0o777}},
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeReg, Name: "link.txt", Mode: 0o644}, body: "pwned"},
		)
		if err := extractTarballWithOptions(tgz, rootDir, "schema", false); err == nil {
			t.Fatal("extractTarballWithOptions() error = nil, want error")
		}
		got, err := os.ReadFile(outsideFile)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "original" {
			t.Errorf("outside.txt = %q, want %q", got, "original")
		}
	})

	t.Run("directory creation through symlink pointing outside extractDir is blocked", func(t *testing.T) {
		rootDir := t.TempDir()
		outsideDir := filepath.Join(rootDir, "outside")
		if err := os.MkdirAll(outsideDir, 0o755); err != nil {
			t.Fatal(err)
		}
		tgz := writeTarGzEntries(t,
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeSymlink, Name: "link", Linkname: "../outside", Mode: 0o777}},
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeDir, Name: "link/created", Mode: 0o755}},
		)
		if err := extractTarballWithOptions(tgz, rootDir, "schema", false); err == nil {
			t.Fatal("extractTarballWithOptions() error = nil, want error")
		}
		if _, err := os.Stat(filepath.Join(outsideDir, "created")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("outside/created stat error = %v, want fs.ErrNotExist", err)
		}
	})

	t.Run("symlink via symlinked parent escaping rootDir is blocked", func(t *testing.T) {
		rootDir := t.TempDir()
		tgz := writeTarGzEntries(t,
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeDir, Name: "a/b", Mode: 0o755}},
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeSymlink, Name: "a/b/up", Linkname: "../..", Mode: 0o777}},
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeSymlink, Name: "a/b/up/escape", Linkname: "../../outside.txt", Mode: 0o777}},
		)
		err := extractTarballWithOptions(tgz, rootDir, "schema", false)
		if !errors.Is(err, errSymlinkEscape) {
			t.Errorf("extractTarballWithOptions() error = %v, want %v", err, errSymlinkEscape)
		}
		if _, err := os.Lstat(filepath.Join(rootDir, "schema", "escape")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("schema/escape lstat error = %v, want fs.ErrNotExist", err)
		}
	})

	t.Run("regular file with special mode bits extracts cleanly", func(t *testing.T) {
		rootDir := t.TempDir()
		tgz := writeTarGzEntries(t,
			tarTestEntry{header: tar.Header{Typeflag: tar.TypeReg, Name: "mode.txt", Mode: 0o4755}, body: "ok"},
		)
		if err := extractTarballWithOptions(tgz, rootDir, "", false); err != nil {
			t.Fatalf("extractTarballWithOptions() error = %v, want nil", err)
		}
		extracted := filepath.Join(rootDir, "mode.txt")
		got, err := os.ReadFile(extracted)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "ok" {
			t.Errorf("mode.txt = %q, want %q", got, "ok")
		}
		info, err := os.Stat(extracted)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&fs.ModeSetuid != 0 {
			t.Errorf("mode.txt mode = %v, want setuid bit cleared", info.Mode())
		}
	})

	t.Run("symlinked rootDir works with showcase relative symlink", func(t *testing.T) {
		baseDir := t.TempDir()
		realRoot := filepath.Join(baseDir, "real")
		if err := os.MkdirAll(realRoot, 0o755); err != nil {
			t.Fatal(err)
		}
		linkRoot := filepath.Join(baseDir, "link")
		if err := os.Symlink(realRoot, linkRoot); err != nil {
			t.Fatal(err)
		}
		const wantTarget = "../../../../server/services/compliance_suite.json"
		tgz := writeTarGzEntries(t,
			tarTestEntry{header: tar.Header{
				Typeflag: tar.TypeSymlink,
				Name:     "google/showcase/v1beta1/compliance_suite.json",
				Linkname: wantTarget,
				Mode:     0o777,
			}},
		)
		if err := extractTarballWithOptions(tgz, linkRoot, "schema", false); err != nil {
			t.Fatalf("extractTarballWithOptions() error = %v, want nil", err)
		}
		gotLink, err := os.Readlink(filepath.Join(realRoot, "schema", "google", "showcase", "v1beta1", "compliance_suite.json"))
		if err != nil {
			t.Fatal(err)
		}
		if gotLink != wantTarget {
			t.Errorf("symlink target = %q, want %q", gotLink, wantTarget)
		}
	})
}

func TestLatestReleaseAndChecksum(t *testing.T) {
	const (
		testOrg       = "googleapis"
		testRepo      = "gapic-showcase"
		assetContents = "mock showcase protos tarball"
	)
	wantSHA := fmt.Sprintf("%x", sha256.Sum256([]byte(assetContents)))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/googleapis/gapic-showcase/releases/latest":
			if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
				t.Errorf("Accept header = %q, want %q", got, "application/vnd.github+json")
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"tag_name":"v0.45.0"}`))
		case "/googleapis/gapic-showcase/releases/download/v0.45.0/gapic-showcase-0.45.0-protos.tar.gz":
			w.Write([]byte(assetContents))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	endpoints := &Endpoints{API: server.URL, Download: server.URL}
	repo := &RepoRef{
		Org:     testOrg,
		Name:    testRepo,
		Release: &Release{AssetPattern: "gapic-showcase-%s-protos.tar.gz"},
	}

	gotVersion, gotSHA, err := LatestReleaseAndChecksum(endpoints, repo)
	if err != nil {
		t.Fatal(err)
	}
	if gotVersion != "0.45.0" {
		t.Errorf("LatestReleaseAndChecksum() version = %q, want %q", gotVersion, "0.45.0")
	}
	if gotSHA != wantSHA {
		t.Errorf("LatestReleaseAndChecksum() checksum = %q, want %q", gotSHA, wantSHA)
	}
}

func TestReleaseChecksum(t *testing.T) {
	const (
		testOrg       = "googleapis"
		testRepo      = "gapic-showcase"
		assetContents = "mock showcase protos tarball"
	)
	wantSHA := fmt.Sprintf("%x", sha256.Sum256([]byte(assetContents)))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/googleapis/gapic-showcase/releases/download/v0.45.0/gapic-showcase-0.45.0-protos.tar.gz" {
			w.Write([]byte(assetContents))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	endpoints := &Endpoints{API: server.URL, Download: server.URL}
	repo := &RepoRef{
		Org:     testOrg,
		Name:    testRepo,
		Release: &Release{AssetPattern: "gapic-showcase-%s-protos.tar.gz"},
	}

	for _, test := range []struct {
		name    string
		version string
	}{
		{name: "without v prefix", version: "0.45.0"},
		{name: "with v prefix", version: "v0.45.0"},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotVersion, gotSHA, err := ReleaseChecksum(endpoints, repo, test.version)
			if err != nil {
				t.Fatal(err)
			}
			if gotVersion != "0.45.0" {
				t.Errorf("ReleaseChecksum(%q) version = %q, want %q", test.version, gotVersion, "0.45.0")
			}
			if gotSHA != wantSHA {
				t.Errorf("ReleaseChecksum(%q) checksum = %q, want %q", test.version, gotSHA, wantSHA)
			}
		})
	}
}

func TestLatestReleaseAndChecksum_MissingRelease(t *testing.T) {
	repo := &RepoRef{Org: "googleapis", Name: "googleapis"}
	_, _, gotErr := LatestReleaseAndChecksum(&Endpoints{}, repo)
	if !errors.Is(gotErr, errMissingRelease) {
		t.Errorf("LatestReleaseAndChecksum() error = %v, want %v", gotErr, errMissingRelease)
	}
}

func TestLatestReleaseAndChecksum_Error(t *testing.T) {
	repo := &RepoRef{
		Org:     "googleapis",
		Name:    "gapic-showcase",
		Release: &Release{AssetPattern: "gapic-showcase-%s-protos.tar.gz"},
	}

	for _, test := range []struct {
		name    string
		status  int
		body    string
		wantErr error
	}{
		{
			name:   "api error",
			status: http.StatusInternalServerError,
			body:   "boom",
		},
		{
			name:   "malformed json",
			status: http.StatusOK,
			body:   "not json",
		},
		{
			name:    "empty tag_name",
			status:  http.StatusOK,
			body:    `{"tag_name":""}`,
			wantErr: errInvalidVersion,
		},
		{
			name:    "whitespace tag_name",
			status:  http.StatusOK,
			body:    `{"tag_name":"   "}`,
			wantErr: errInvalidVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.status)
				w.Write([]byte(test.body))
			}))
			defer server.Close()

			_, _, gotErr := LatestReleaseAndChecksum(&Endpoints{API: server.URL, Download: server.URL}, repo)
			if test.wantErr != nil {
				if !errors.Is(gotErr, test.wantErr) {
					t.Errorf("LatestReleaseAndChecksum() error = %v, want %v", gotErr, test.wantErr)
				}
				return
			}
			if gotErr == nil {
				t.Errorf("LatestReleaseAndChecksum() error = nil, want error")
			}
		})
	}
}

func TestReleaseChecksum_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		release *Release
		version string
		wantErr error
	}{
		{
			name:    "missing release config",
			release: nil,
			version: "0.45.0",
			wantErr: errMissingRelease,
		},
		{
			name:    "path escape asset pattern",
			release: &Release{AssetPattern: "../escape-%s.tar.gz"},
			version: "0.45.0",
			wantErr: errInvalidAssetPattern,
		},
		{
			name:    "non-tarball asset pattern",
			release: &Release{AssetPattern: "gapic-showcase-%s.zip"},
			version: "0.45.0",
			wantErr: errInvalidAssetPattern,
		},
		{
			name:    "empty version",
			release: &Release{AssetPattern: "gapic-showcase-%s-protos.tar.gz"},
			version: "",
			wantErr: errEmptyVersion,
		},
		{
			name:    "path escape version",
			release: &Release{AssetPattern: "gapic-showcase-%s-protos.tar.gz"},
			version: "../0.45.0",
			wantErr: errInvalidVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &RepoRef{
				Org:     "googleapis",
				Name:    "gapic-showcase",
				Release: test.release,
			}
			_, _, gotErr := ReleaseChecksum(&Endpoints{}, repo, test.version)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("ReleaseChecksum(%q) error = %v, want %v", test.version, gotErr, test.wantErr)
			}
		})
	}
}

func TestReleaseChecksum_AssetNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer server.Close()

	repo := &RepoRef{
		Org:     "googleapis",
		Name:    "gapic-showcase",
		Release: &Release{AssetPattern: "gapic-showcase-%s-protos.tar.gz"},
	}
	_, _, gotErr := ReleaseChecksum(&Endpoints{API: server.URL, Download: server.URL}, repo, "0.45.0")
	if gotErr == nil {
		t.Errorf("ReleaseChecksum(%q) error = nil, want error", "0.45.0")
	}
}
