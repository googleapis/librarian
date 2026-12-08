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

// Package fetch provides utilities for fetching GitHub repository metadata and computing checksums.
package fetch

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/googleapis/librarian/internal/cache"
)

const (
	// DefaultBranchMaster represents the default git branch "master".
	DefaultBranchMaster = "master"
	maxDownloadRetries  = 3
	// latestReleaseTimeout bounds the GitHub Releases API metadata request.
	latestReleaseTimeout = 30 * time.Second
)

var (
	errAbsSymlinks         = errors.New("absolute symlinks are not allowed")
	errChecksumMismatch    = errors.New("checksum mismatch")
	errEmptyVersion        = errors.New("must provide version")
	errInvalidAssetPattern = errors.New("invalid release asset pattern")
	errInvalidVersion      = errors.New("invalid version")
	errMissingRelease      = errors.New("repository does not define a release configuration")
	errMissingSHA256       = errors.New("must provide expected SHA256")
	errPathEscape          = errors.New("archive entry escapes destination directory")
	errSymlinkEscape       = errors.New("symlinks are not allowed to escape destination")
	errUnsupportedFileType = errors.New("unsupported file type")
	defaultBackoff         = 10 * time.Second
)

// Release describes how to resolve and unpack a GitHub Release archive asset.
type Release struct {
	// AssetPattern formats the normalized version into the release asset
	// filename (for example, "gapic-showcase-%s-protos.tar.gz").
	AssetPattern string

	// DestSubdir extracts the archive under a subdirectory of the cached root
	// (for example, "schema"), while still returning the cached root path.
	DestSubdir string

	// StripTopDir controls whether the first path segment is stripped during
	// extraction (true for GitHub source tarballs, false for protos assets).
	StripTopDir bool
}

// Endpoints defines the endpoints used to access GitHub.
type Endpoints struct {
	// API defines the endpoint used to make API calls.
	API string

	// Download defines the endpoint to download tarballs.
	Download string
}

// RepoRef represents a GitHub repository name.
type RepoRef struct {
	// Branch is the name of the repository branch, such as `master` or `preview`.
	Branch string

	// Org defines the GitHub organization (or user), that owns the repository.
	Org string

	// Name is the name of the repository, such as `googleapis` or `google-cloud-rust`.
	Name string

	// Release describes GitHub release assets when the source resolves releases
	// instead of branch commits.
	Release *Release
}

// Repo downloads a repository tarball and returns the path to the extracted
// directory.
//
// The cache directory is determined by LIBRARIAN_CACHE environment variable,
// or defaults to $HOME/.cache/librarian if not set.
//
// The diagrams below explains the structure of the librarian cache. For each
// path, $repo is a repository path (i.e. github.com/googleapis/googleapis),
// and $commit is a commit hash in that repository.
//
// Cache structure:
//
//	$LIBRARIAN_CACHE/
//	├── download/                    # Downloaded artifacts
//	│   └── $repo@$commit.tar.gz     # Source tarball (kept for re-extraction)
//	└── $repo@$commit/               # Extracted source files
//	    └── {files...}
//
// Example for github.com/googleapis/googleapis at commit abc123:
//
//	$HOME/.cache/librarian/
//	├── download/
//	│   └── github.com/googleapis/googleapis@abc123.tar.gz
//	└── github.com/googleapis/googleapis@abc123/
//	    └── google/
//	        └── api/
//	            └── annotations.proto
//
// Cache lookup order:
//  1. Check if extracted directory exists and contains files. If so, return it.
//  2. Check if tarball exists. Verify its SHA256 matches expectedSHA256. If yes,
//     extract tarball and return the directory. If the hash mismatches, fall
//     through to step 3.
//  3. Download tarball, compute SHA256, verify it matches expectedSHA256 from
//     librarian.yaml, extract, and return the path.
func Repo(ctx context.Context, repo, commit, expectedSHA256 string) (string, error) {
	cacheDir, err := cache.Directory()
	if err != nil {
		return "", err
	}

	tgz := tarballPath(cacheDir, repo, commit)
	outDir := filepath.Join(cacheDir, fmt.Sprintf("%s@%s", repo, commit))

	// Step 1: Check if extracted directory exists and contains files.
	if cached, err := extractedDir(cacheDir, repo, commit); err == nil {
		return cached, nil
	}

	// Step 2: Check if tarball exists. Verify its SHA256 matches expectedSHA256.
	// If hash doesn't match or any error happens during the extraction, delete
	// the tarball and fall through to re-download.
	if _, err := os.Stat(tgz); err == nil {
		sha, err := computeSHA256(tgz)
		if err == nil {
			if sha == expectedSHA256 {
				if err := os.MkdirAll(outDir, 0o755); err != nil {
					return "", fmt.Errorf("failed creating %q: %w", outDir, err)
				}
				if err := extractTarball(tgz, outDir); err == nil {
					return outDir, nil
				}
			}
			if err := os.Remove(tgz); err != nil {
				return "", fmt.Errorf("failed to remove %q: %w", tgz, err)
			}
		}
	}

	// Step 3: Download tarball, compute SHA256, verify against expected, extract.
	sourceURL := fmt.Sprintf("https://%s/archive/%s.tar.gz", repo, commit)
	if err := os.MkdirAll(filepath.Dir(tgz), 0o755); err != nil {
		return "", fmt.Errorf("failed creating %q: %w", filepath.Dir(tgz), err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", fmt.Errorf("failed creating %q: %w", outDir, err)
	}
	if err := Download(ctx, tgz, sourceURL, expectedSHA256); err != nil {
		return "", err
	}
	if err := extractTarball(tgz, outDir); err != nil {
		return "", fmt.Errorf("failed to extract tarball: %w", err)
	}
	return outDir, nil
}

// ReleaseArchive downloads a GitHub Release archive asset and returns the path
// to the extracted cache directory.
//
// Version may be passed with or without a leading "v" (e.g. "0.45.0" or
// "v0.45.0"); download URLs always request tag "v<ver>" and asset names formatted
// with the normalized bare semver. The cache key includes the asset name so
// release archives never collide with tag-based commit tarballs.
func ReleaseArchive(ctx context.Context, repo, version, expectedSHA256 string, rel Release) (string, error) {
	ver, tag, err := normalizeReleaseVersion(version)
	if err != nil {
		return "", err
	}
	if expectedSHA256 == "" {
		return "", errMissingSHA256
	}

	assetName, cacheKey, err := releaseAssetName(rel.AssetPattern, ver)
	if err != nil {
		return "", err
	}
	cacheDir, err := cache.Directory()
	if err != nil {
		return "", err
	}

	tgz := tarballPath(cacheDir, repo, cacheKey)
	outDir := filepath.Join(cacheDir, fmt.Sprintf("%s@%s", repo, cacheKey))

	// Step 1: Check if extracted directory exists and contains files.
	if cached, err := extractedDir(cacheDir, repo, cacheKey); err == nil {
		return cached, nil
	}

	// Step 2: Check if cached tarball exists and matches expectedSHA256.
	if _, err := os.Stat(tgz); err == nil {
		sha, err := computeSHA256(tgz)
		if err == nil && sha == expectedSHA256 {
			if err := extractReleaseToCache(tgz, outDir, rel); err == nil {
				return outDir, nil
			}
		}
		if err := os.Remove(tgz); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("failed to remove %q: %w", tgz, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("failed to stat %q: %w", tgz, err)
	}

	// Step 3: Download release asset, verify SHA256, and extract atomically.
	sourceURL := fmt.Sprintf("https://%s/releases/download/%s/%s", repo, tag, assetName)
	if err := Download(ctx, tgz, sourceURL, expectedSHA256); err != nil {
		return "", err
	}
	if err := extractReleaseToCache(tgz, outDir, rel); err != nil {
		return "", fmt.Errorf("failed to extract tarball: %w", err)
	}
	return outDir, nil
}

func normalizeReleaseVersion(version string) (ver, tag string, err error) {
	ver = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if ver == "" {
		return "", "", errEmptyVersion
	}
	if strings.ContainsAny(ver, "/\\") || strings.Contains(ver, "..") {
		return "", "", fmt.Errorf("%w: %q", errInvalidVersion, version)
	}
	return ver, "v" + ver, nil
}

func releaseAssetName(pattern, version string) (assetName, cacheKey string, err error) {
	trimmed := strings.TrimSpace(pattern)
	if trimmed == "" || !strings.HasSuffix(trimmed, ".tar.gz") || strings.ContainsAny(trimmed, "/\\") || strings.Contains(trimmed, "..") {
		return "", "", fmt.Errorf("%w: %q", errInvalidAssetPattern, pattern)
	}
	assetName = fmt.Sprintf(trimmed, version)
	if strings.Contains(assetName, "%!") || strings.ContainsAny(assetName, "/\\") || strings.Contains(assetName, "..") {
		return "", "", fmt.Errorf("%w: %q", errInvalidAssetPattern, pattern)
	}
	cacheKey, ok := strings.CutSuffix(assetName, ".tar.gz")
	if !ok || cacheKey == "" || cacheKey == "." {
		return "", "", fmt.Errorf("%w: %q", errInvalidAssetPattern, pattern)
	}
	return assetName, cacheKey, nil
}

func extractReleaseToCache(tgz, outDir string, rel Release) error {
	parentDir := filepath.Dir(outDir)
	if err := os.MkdirAll(parentDir, 0o755); err != nil {
		return fmt.Errorf("failed creating %q: %w", parentDir, err)
	}
	tmpDir, err := os.MkdirTemp(parentDir, ".tmp-extract-*")
	if err != nil {
		return fmt.Errorf("failed creating temp dir in %q: %w", parentDir, err)
	}
	defer os.RemoveAll(tmpDir)

	if err := extractTarballWithOptions(tgz, tmpDir, rel.DestSubdir, rel.StripTopDir); err != nil {
		return err
	}
	if err := os.Rename(tmpDir, outDir); err != nil {
		if entries, readErr := os.ReadDir(outDir); readErr == nil && len(entries) > 0 {
			return nil
		}
		return fmt.Errorf("failed renaming %q to %q: %w", tmpDir, outDir, err)
	}
	return nil
}

// tarballPath returns the path to a cached tarball for the given repo and
// commit.
//
// The returned path has the format
// $LIBRARIAN_CACHE/download/$repo@$commit.tar.gz.
func tarballPath(cacheDir, repo, commit string) string {
	downloadDir := filepath.Join(cacheDir, "download", filepath.Dir(repo))
	return filepath.Join(downloadDir, fmt.Sprintf("%s@%s.tar.gz", filepath.Base(repo), commit))
}

// extractedDir returns the directory containing the extracted files for the
// given repo and commit. It validates that the directory exists and contains
// files.
//
// The returned path has the format $LIBRARIAN_CACHE/$repo@$commit/.
func extractedDir(cacheDir, repo, commit string) (string, error) {
	dir := filepath.Join(cacheDir, fmt.Sprintf("%s@%s", repo, commit))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("directory %q does not exist or is empty: %w", dir, err)
	}
	if len(entries) == 0 {
		return "", fmt.Errorf("directory %q does not exist or is empty", dir)
	}
	return dir, nil
}

// computeSHA256 computes the SHA256 checksum of a file and returns it as a hex
// string.
func computeSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

// repoFromArchiveLink extracts the GitHub account and repository (such as
// `googleapis/googleapis`, or `googleapis/google-cloud-rust`) from an archive
// link.
// Note: This does **not** set [RepoRef.Branch] as it is not derivable from a
// commit-based archive URL.
func repoFromArchiveLink(githubDownload, archiveLink string) (*RepoRef, error) {
	urlPath := strings.TrimPrefix(archiveLink, githubDownload)
	urlPath = strings.TrimPrefix(urlPath, "/")
	components := strings.Split(urlPath, "/")
	if len(components) < 2 {
		return nil, fmt.Errorf("invalid archive URL %q", archiveLink)
	}
	repo := &RepoRef{
		Org:  components[0],
		Name: components[1],
	}
	return repo, nil
}

// urlSha256 downloads the content from the given URL and returns its SHA256
// checksum as a hex string.
func urlSha256(query string) (string, error) {
	response, err := http.Get(query)
	if err != nil {
		return "", err
	}
	if response.StatusCode >= 300 {
		return "", fmt.Errorf("http error in download %s", response.Status)
	}
	defer response.Body.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, response.Body); err != nil {
		return "", err
	}
	got := fmt.Sprintf("%x", hasher.Sum(nil))
	return got, nil
}

// latestSha fetches the latest commit SHA from the GitHub API for the given
// repository URL.
func latestSha(query string) (string, error) {
	client := &http.Client{}
	request, err := http.NewRequest(http.MethodGet, query, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/vnd.github.VERSION.sha")
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	if response.StatusCode >= 300 {
		return "", fmt.Errorf("http error in download %s", response.Status)
	}
	defer response.Body.Close()
	contents, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	return string(contents), nil
}

// LatestCommitAndChecksum fetches the latest commit SHA and the SHA256 of the tarball for that
// commit from the GitHub API for the given repository.
func LatestCommitAndChecksum(endpoints *Endpoints, repo *RepoRef) (commit, sha256 string, err error) {
	apiURL := fmt.Sprintf("%s/repos/%s/%s/commits/%s", endpoints.API, repo.Org, repo.Name, repo.Branch)
	commit, err = latestSha(apiURL)
	if err != nil {
		return "", "", err
	}

	tarballURL := tarballLink(endpoints.Download, repo, commit)
	sha256, err = urlSha256(tarballURL)
	if err != nil {
		return "", "", err
	}
	return commit, sha256, nil
}

// LatestReleaseAndChecksum fetches the latest release version (without leading
// "v") and the SHA256 checksum of the configured release asset for repo.
func LatestReleaseAndChecksum(endpoints *Endpoints, repo *RepoRef) (version, checksum string, err error) {
	if repo.Release == nil {
		return "", "", errMissingRelease
	}
	apiURL := fmt.Sprintf("%s/repos/%s/%s/releases/latest", endpoints.API, repo.Org, repo.Name)
	tag, err := latestReleaseTag(apiURL)
	if err != nil {
		return "", "", err
	}
	return ReleaseChecksum(endpoints, repo, tag)
}

// ReleaseChecksum normalizes version (stripping any leading "v") and computes
// the SHA256 checksum of the configured release asset for repo.
func ReleaseChecksum(endpoints *Endpoints, repo *RepoRef, version string) (normalizedVersion, checksum string, err error) {
	if repo.Release == nil {
		return "", "", errMissingRelease
	}
	ver, tag, err := normalizeReleaseVersion(version)
	if err != nil {
		return "", "", err
	}
	assetName, _, err := releaseAssetName(repo.Release.AssetPattern, ver)
	if err != nil {
		return "", "", err
	}
	assetURL := releaseAssetLink(endpoints.Download, repo, tag, assetName)
	checksum, err = urlSha256(assetURL)
	if err != nil {
		return "", "", err
	}
	return ver, checksum, nil
}

func latestReleaseTag(query string) (string, error) {
	client := &http.Client{Timeout: latestReleaseTimeout}
	request, err := http.NewRequest(http.MethodGet, query, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return "", fmt.Errorf("http error querying %s: %s", query, response.Status)
	}
	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return "", err
	}
	if strings.TrimSpace(payload.TagName) == "" {
		return "", fmt.Errorf("%w: empty tag_name in %s", errInvalidVersion, query)
	}
	return payload.TagName, nil
}

func releaseAssetLink(githubDownload string, repo *RepoRef, tag, assetName string) string {
	return fmt.Sprintf("%s/%s/%s/releases/download/%s/%s", githubDownload, repo.Org, repo.Name, tag, assetName)
}

// tarballLink constructs a GitHub tarball download URL for the given
// repository and commit SHA.
// Note: This does **not** incorporate the [RepoRef.Branch] as this produces a
// commit-based archive URL.
func tarballLink(githubDownload string, repo *RepoRef, sha string) string {
	return fmt.Sprintf("%s/%s/%s/archive/%s.tar.gz", githubDownload, repo.Org, repo.Name, sha)
}

// Download downloads a file from the given url to the target path, verifying
// its SHA256 checksum matches expectedSHA256. It retries up to
// maxDownloadRetries times with exponential backoff on failure.
func Download(ctx context.Context, target, url, expectedSHA256 string) error {
	if fileExists(target) {
		return nil
	}
	if expectedSHA256 == "" {
		return errMissingSHA256
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	tempFile, err := os.CreateTemp(filepath.Dir(target), "temp-")
	if err != nil {
		return err
	}
	tempPath := tempFile.Name()
	_ = tempFile.Close()
	defer func() {
		cerr := os.Remove(tempPath)
		if err == nil && cerr != nil && !errors.Is(cerr, fs.ErrNotExist) {
			err = cerr
		}
	}()

	if err := downloadFile(ctx, tempPath, url); err != nil {
		return err
	}
	sha, err := computeSHA256(tempPath)
	if err != nil {
		return err
	}
	if sha != expectedSHA256 {
		return fmt.Errorf("%w: expected=%s, got=%s", errChecksumMismatch, expectedSHA256, sha)
	}
	return os.Rename(tempPath, target)
}

// downloadFile downloads a file from the given source URL to the target path.
// It retries up to maxDownloadRetries times with exponential backoff on failure.
func downloadFile(ctx context.Context, target, source string) error {
	var err error
	for i := range maxDownloadRetries {
		if i > 0 {
			select {
			case <-time.After(defaultBackoff):
				defaultBackoff *= 2
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		if err = downloadAttempt(ctx, target, source); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			continue
		}
		return nil
	}
	return fmt.Errorf("download failed after %d attempts, last error=%w", maxDownloadRetries, err)
}

func downloadAttempt(ctx context.Context, target, source string) (err error) {
	file, err := os.Create(target)
	if err != nil {
		return err
	}
	defer func() {
		cerr := file.Close()
		if err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(target)
		}
	}()

	client := http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("http error in download %s", response.Status)
	}
	if _, err := io.Copy(file, response.Body); err != nil {
		return err
	}
	return nil
}

func fileExists(name string) bool {
	stat, err := os.Stat(name)
	if err != nil {
		return false
	}
	return stat.Mode().IsRegular()
}

// extractTarball extracts a gzipped tarball to the specified directory,
// stripping the top-level directory prefix that GitHub adds to tarballs.
func extractTarball(tarballPath, destDir string) error {
	return extractTarballWithOptions(tarballPath, destDir, "", true)
}

func openExtractRoot(rootDir, destSubdir string) (*os.Root, string, string, error) {
	var cleanSubdir string
	if destSubdir != "" {
		if strings.HasPrefix(destSubdir, "/") || filepath.IsAbs(destSubdir) {
			return nil, "", "", fmt.Errorf("%w: %s", errPathEscape, destSubdir)
		}
		cleanSubdir = path.Clean(destSubdir)
		if cleanSubdir == ".." || strings.HasPrefix(cleanSubdir, "../") {
			return nil, "", "", fmt.Errorf("%w: %s", errPathEscape, destSubdir)
		}
		extractDir := filepath.Join(rootDir, filepath.FromSlash(cleanSubdir))
		rel, err := filepath.Rel(rootDir, extractDir)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, "", "", fmt.Errorf("%w: %s", errPathEscape, destSubdir)
		}
	}
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, "", "", err
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, "", "", err
	}
	resolvedRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return nil, "", "", err
	}
	root, err := os.OpenRoot(resolvedRoot)
	if err != nil {
		return nil, "", "", err
	}
	if cleanSubdir == "" || cleanSubdir == "." {
		return root, resolvedRoot, resolvedRoot, nil
	}
	defer root.Close()

	subdir := filepath.FromSlash(cleanSubdir)
	if err := root.MkdirAll(subdir, 0o755); err != nil {
		return nil, "", "", err
	}
	extractRoot, err := root.OpenRoot(subdir)
	if err != nil {
		return nil, "", "", err
	}
	resolvedExtractDir, err := filepath.EvalSymlinks(filepath.Join(resolvedRoot, subdir))
	if err != nil {
		extractRoot.Close()
		return nil, "", "", err
	}
	return extractRoot, resolvedRoot, resolvedExtractDir, nil
}

func extractTarballWithOptions(tarballPath, rootDir, destSubdir string, stripTopDir bool) error {
	extractRoot, resolvedRoot, resolvedExtractDir, err := openExtractRoot(rootDir, destSubdir)
	if err != nil {
		return err
	}
	defer extractRoot.Close()

	f, err := os.Open(tarballPath)
	if err != nil {
		return err
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := hdr.Name
		if strings.HasPrefix(name, "/") || filepath.IsAbs(name) {
			return fmt.Errorf("%w: %s", errPathEscape, hdr.Name)
		}
		if stripTopDir {
			// When GitHub creates a tarball archive of a repository, it wraps all
			// the files in a top-level directory named in the format
			// "{repo}-{commit}/". Remove the GitHub top-level "repo-<commit>/"
			// prefix.
			parts := strings.SplitN(name, "/", 2)
			if len(parts) < 2 || parts[1] == "" {
				continue
			}
			name = parts[1]
		}
		clean := path.Clean(name)
		if clean == "." || clean == "" {
			continue
		}
		if clean == ".." || strings.HasPrefix(clean, "../") {
			return fmt.Errorf("%w: %s", errPathEscape, hdr.Name)
		}

		relTarget := filepath.FromSlash(clean)
		target := filepath.Join(resolvedExtractDir, relTarget)
		rel, err := filepath.Rel(resolvedExtractDir, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("%w: %s", errPathEscape, hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := extractRoot.MkdirAll(relTarget, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if parent := filepath.Dir(relTarget); parent != "." {
				if err := extractRoot.MkdirAll(parent, 0o755); err != nil {
					return err
				}
			}

			out, err := extractRoot.OpenFile(relTarget, os.O_CREATE|os.O_RDWR|os.O_TRUNC, os.FileMode(hdr.Mode).Perm())
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
		case tar.TypeSymlink:
			// Ensure the symlink target does not escape the cache root directory.
			linkTarget := hdr.Linkname
			if strings.HasPrefix(linkTarget, "/") || filepath.IsAbs(linkTarget) {
				return fmt.Errorf("%w: %s", errAbsSymlinks, linkTarget)
			}
			parent := filepath.Dir(relTarget)
			resolvedParent := resolvedExtractDir
			if parent != "." {
				if err := extractRoot.MkdirAll(parent, 0o755); err != nil {
					return err
				}
				resolvedParent, err = filepath.EvalSymlinks(filepath.Join(resolvedExtractDir, parent))
				if err != nil {
					return err
				}
			}
			resolvedTarget := filepath.Join(resolvedParent, filepath.FromSlash(linkTarget))
			relLink, err := filepath.Rel(resolvedRoot, resolvedTarget)
			if err != nil || relLink == ".." || strings.HasPrefix(relLink, ".."+string(filepath.Separator)) {
				return fmt.Errorf("%w: symlink target %q escapes destination directory %q", errSymlinkEscape, linkTarget, rootDir)
			}
			if err := extractRoot.Symlink(linkTarget, relTarget); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%w: %v", errUnsupportedFileType, hdr.Typeflag)
		}
	}
}
