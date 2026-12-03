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

package golang

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/cache"
	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
)

var (
	fakeGoDir    string
	getFakeGoDir = sync.OnceValues(initFakeGoDir)
)

func TestMain(m *testing.M) {
	code := m.Run()
	if fakeGoDir != "" {
		_ = os.RemoveAll(fakeGoDir)
	}
	os.Exit(code)
}

func TestInstall_Error(t *testing.T) {
	stubDir := buildFakeGoBinary(t)
	basePath := stubDir + string(filepath.ListSeparator) + os.Getenv(envPath)
	for _, test := range []struct {
		name    string
		tools   *config.Tools
		wantErr error
	}{
		{
			name:    "nil tools",
			tools:   nil,
			wantErr: errNoToolsSpecified,
		},
		{
			name:    "empty tools",
			tools:   &config.Tools{},
			wantErr: errNoToolsSpecified,
		},
		{
			name: "nil go tool entry",
			tools: &config.Tools{
				Go: []*config.GoTool{nil},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "empty tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "missing tool version",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "golang.org/x/tools/cmd/goimports"},
				},
			},
			wantErr: errMissingToolVersion,
		},
		{
			name: "flag injection in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "-toolexec=/tmp/evil", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "at sign in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "example.com/tool@evil", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "whitespace in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "example.com/tool evil", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "local dot-slash path in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "./evil", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "parent traversal in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "../evil", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "absolute path in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "/abs/path", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "wildcard in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "example.com/mod/...", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "meta-pattern std in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "std", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "meta-pattern all in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "all", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "meta-pattern cmd in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "cmd", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "NUL byte in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "example.com/tool\x00", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "escape char in tool name",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "example.com/tool\x1b", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "flag injection in tool version",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "golang.org/x/tools/cmd/goimports", Version: "-v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "at sign in tool version",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "golang.org/x/tools/cmd/goimports", Version: "v1.0.0@evil"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "whitespace in tool version",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "golang.org/x/tools/cmd/goimports", Version: "v1.0.0 -x"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "NUL byte in tool version",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "golang.org/x/tools/cmd/goimports", Version: "v1.0.0\x00"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "escape char in tool version",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "golang.org/x/tools/cmd/goimports", Version: "v1.0.0\x1b"},
				},
			},
			wantErr: errInvalidGoTool,
		},
		{
			name: "valid tool followed by invalid tool installs nothing",
			tools: &config.Tools{
				Go: []*config.GoTool{
					{Name: "google.golang.org/protobuf/cmd/protoc-gen-go", Version: "v1.36.11"},
					{Name: "example.com/tool@evil", Version: "v1.0.0"},
				},
			},
			wantErr: errInvalidGoTool,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			binDir := t.TempDir()
			installLog := filepath.Join(t.TempDir(), "install.log")
			t.Setenv(cache.EnvLibrarianBin, binDir)
			// Fail go env GOVERSION to verify validation completes before spawning go.
			t.Setenv("FAKE_GOVERSION_FAIL", "1")
			t.Setenv("FAKE_INSTALL_LOG", installLog)
			t.Setenv(envPath, basePath)

			gotErr := Install(t.Context(), test.tools)
			if !errors.Is(gotErr, test.wantErr) {
				t.Fatalf("Install() error = %v, want %v", gotErr, test.wantErr)
			}
			if _, err := os.Stat(installLog); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("expected no go install invocations, got stat err = %v", err)
			}
			if _, err := os.Stat(filepath.Join(binDir, toolsDir)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("expected no tools directory created, got stat err = %v", err)
			}
		})
	}
}

func TestInstall_GoEnvError(t *testing.T) {
	stubDir := buildFakeGoBinary(t)
	installLog := filepath.Join(t.TempDir(), "install.log")
	t.Setenv(cache.EnvLibrarianBin, t.TempDir())
	t.Setenv("FAKE_GOVERSION_FAIL", "1")
	t.Setenv("FAKE_INSTALL_LOG", installLog)
	t.Setenv(envPath, stubDir+string(filepath.ListSeparator)+os.Getenv(envPath))

	tools := &config.Tools{
		Go: []*config.GoTool{
			{Name: "google.golang.org/protobuf/cmd/protoc-gen-go", Version: "v1.36.11"},
		},
	}
	gotErr := Install(t.Context(), tools)
	if _, ok := errors.AsType[*exec.ExitError](gotErr); !ok {
		t.Fatalf("Install() error = %v, want *exec.ExitError", gotErr)
	}
	if _, err := os.Stat(installLog); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected no go install invocations, got stat err = %v", err)
	}
}

func TestInstall_ContextCanceled(t *testing.T) {
	stubDir := buildFakeGoBinary(t)
	installLog := filepath.Join(t.TempDir(), "install.log")
	t.Setenv(cache.EnvLibrarianBin, t.TempDir())
	t.Setenv("FAKE_GOVERSION", "go1.26.1")
	t.Setenv("FAKE_INSTALL_LOG", installLog)
	t.Setenv(envPath, stubDir+string(filepath.ListSeparator)+os.Getenv(envPath))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	tools := &config.Tools{
		Go: []*config.GoTool{
			{Name: "google.golang.org/protobuf/cmd/protoc-gen-go", Version: "v1.36.11"},
		},
	}
	gotErr := Install(ctx, tools)
	if !errors.Is(gotErr, context.Canceled) {
		t.Fatalf("Install() error = %v, want %v", gotErr, context.Canceled)
	}
	if _, err := os.Stat(installLog); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected no go install invocations, got stat err = %v", err)
	}
}

func TestInstallGoTools_RetrySucceeds(t *testing.T) {
	binDir := t.TempDir()
	t.Setenv(cache.EnvLibrarianBin, binDir)
	stubDir := buildFakeGoBinary(t)
	attemptsFile := filepath.Join(t.TempDir(), "attempts.txt")
	goVersionLog := filepath.Join(t.TempDir(), "goversion.log")
	t.Setenv("FAKE_GOVERSION", "go1.26.1")
	t.Setenv("FAKE_GOVERSION_LOG", goVersionLog)
	t.Setenv("FAKE_ATTEMPTS_FILE", attemptsFile)
	t.Setenv("FAKE_SUCCEED_ATTEMPT", "3")
	t.Setenv(envPath, stubDir+string(filepath.ListSeparator)+os.Getenv(envPath))

	goTools := []*config.GoTool{
		{Name: "golang.org/x/tools/cmd/goimports", Version: "v0.44.0"},
	}
	if err := installGoTools(t.Context(), goTools, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(3, countLines(t, attemptsFile)); diff != "" {
		t.Errorf("attempts mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(1, countLines(t, goVersionLog)); diff != "" {
		t.Errorf("go env GOVERSION count mismatch (-want +got):\n%s", diff)
	}
	binName := "goimports"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	wantBin := filepath.Join(binDir, toolsDir, "go1.26.1", binName)
	if _, err := os.Stat(wantBin); err != nil {
		t.Errorf("expected installed binary at %s: %v", wantBin, err)
	}
}

func TestInstallGoTools_RetryExhausted(t *testing.T) {
	t.Setenv(cache.EnvLibrarianBin, t.TempDir())
	stubDir := buildFakeGoBinary(t)
	attemptsFile := filepath.Join(t.TempDir(), "attempts.txt")
	t.Setenv("FAKE_GOVERSION", "go1.26.1")
	t.Setenv("FAKE_ATTEMPTS_FILE", attemptsFile)
	t.Setenv("FAKE_SUCCEED_ATTEMPT", "10")
	t.Setenv(envPath, stubDir+string(filepath.ListSeparator)+os.Getenv(envPath))

	goTools := []*config.GoTool{
		{Name: "golang.org/x/tools/cmd/goimports", Version: "v0.44.0"},
	}
	if err := installGoTools(t.Context(), goTools, time.Millisecond); err == nil {
		t.Fatal("installGoTools() error = nil, want error")
	}
	got := countLines(t, attemptsFile)
	want := maxRetryAttempts
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestInstall_Success(t *testing.T) {
	installDir := t.TempDir()
	t.Setenv(cache.EnvLibrarianBin, installDir)
	goVersionOut, err := command.Output(t.Context(), command.Go, "env", "GOVERSION")
	if err != nil {
		t.Fatal(err)
	}
	goVersion := strings.TrimSpace(goVersionOut)
	tools := &config.Tools{
		Go: []*config.GoTool{
			{Name: "github.com/googleapis/gapic-generator-go/cmd/protoc-gen-go_gapic", Version: "v0.58.0"},
			{Name: "golang.org/x/tools/cmd/goimports", Version: "v0.44.0"},
			{Name: "google.golang.org/grpc/cmd/protoc-gen-go-grpc", Version: "v1.3.0"},
			{Name: "google.golang.org/protobuf/cmd/protoc-gen-go", Version: "v1.36.11"},
		},
	}
	if err := Install(t.Context(), tools); err != nil {
		t.Fatal(err)
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	for _, tool := range []string{
		"protoc-gen-go_gapic",
		"goimports",
		"protoc-gen-go-grpc",
		"protoc-gen-go",
	} {
		t.Run(tool, func(t *testing.T) {
			path := filepath.Join(installDir, toolsDir, goVersion, tool+suffix)
			if _, err := os.Stat(path); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestInstall_ToolchainKeyed(t *testing.T) {
	stubDir := buildFakeGoBinary(t)
	binDir := t.TempDir()
	t.Setenv(cache.EnvLibrarianBin, binDir)
	// Ambient GOTOOLCHAIN and GOBIN must be overridden by installGoTools.
	t.Setenv(envGoToolchain, "auto")
	t.Setenv(envGoBin, filepath.Join(t.TempDir(), "ambient-gobin"))
	tmpDir := t.TempDir()
	goVersionLog := filepath.Join(tmpDir, "goversion.log")
	installLog := filepath.Join(tmpDir, "install.log")
	pathLog := filepath.Join(tmpDir, "path.log")
	t.Setenv("FAKE_GOVERSION_LOG", goVersionLog)
	t.Setenv("FAKE_INSTALL_LOG", installLog)
	t.Setenv("FAKE_INSTALL_PATH_LOG", pathLog)
	t.Setenv(envPath, stubDir+string(filepath.ListSeparator)+os.Getenv(envPath))

	tools := &config.Tools{
		Go: []*config.GoTool{
			{Name: "google.golang.org/protobuf/cmd/protoc-gen-go", Version: "v1.36.11"},
			{Name: "golang.org/x/tools/cmd/goimports", Version: "v0.44.0"},
		},
	}

	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}

	cases := []struct {
		goVersion string
		cacheKey  string
		toolchain string
	}{
		{
			goVersion: "go1.26.1",
			cacheKey:  "go1.26.1",
			toolchain: "go1.26.1",
		},
		{
			goVersion: "go1.27.3",
			cacheKey:  "go1.27.3",
			toolchain: "go1.27.3",
		},
		{
			goVersion: "go1.26.1-X:boringcrypto",
			cacheKey:  "go1.26.1-X_boringcrypto",
			toolchain: "local",
		},
		{
			goVersion: "go1.26.1 X:boringcrypto",
			cacheKey:  "go1.26.1-X_boringcrypto",
			toolchain: "local",
		},
		{
			goVersion: "devel go1.27-abc123 Thu Dec 3 12:00:00 2026 +0000",
			cacheKey:  "devel-b72d12ce9f213162",
			toolchain: "local",
		},
	}

	var wantLines []string
	for _, c := range cases {
		t.Setenv("FAKE_GOVERSION", c.goVersion)
		if err := Install(t.Context(), tools); err != nil {
			t.Fatal(err)
		}
		targetDir := filepath.Join(binDir, toolsDir, c.cacheKey)
		for _, binName := range []string{"protoc-gen-go", "goimports"} {
			wantBin := filepath.Join(targetDir, binName+suffix)
			if _, err := os.Stat(wantBin); err != nil {
				t.Errorf("expected installed binary for %s at %s: %v", c.goVersion, wantBin, err)
			}
		}
		wantLines = append(wantLines,
			targetDir+"|"+c.toolchain+"|google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11",
			targetDir+"|"+c.toolchain+"|golang.org/x/tools/cmd/goimports@v0.44.0",
		)
	}

	// Verify the earlier toolchain's binary was not overwritten or removed.
	prevBin := filepath.Join(binDir, toolsDir, "go1.26.1", "protoc-gen-go"+suffix)
	if _, err := os.Stat(prevBin); err != nil {
		t.Errorf("expected previous toolchain binary to remain at %s: %v", prevBin, err)
	}

	if diff := cmp.Diff(len(cases), countLines(t, goVersionLog)); diff != "" {
		t.Errorf("go env GOVERSION call count mismatch (-want +got):\n%s", diff)
	}

	rawLog, err := os.ReadFile(installLog)
	if err != nil {
		t.Fatal(err)
	}
	gotLines := strings.Split(strings.TrimSpace(string(rawLog)), "\n")
	if diff := cmp.Diff(wantLines, gotLines); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	rawPaths, err := os.ReadFile(pathLog)
	if err != nil {
		t.Fatal(err)
	}
	toolsRoot := filepath.Join(binDir, toolsDir)
	for loggedPath := range strings.SplitSeq(strings.TrimSpace(string(rawPaths)), "\n") {
		if slices.ContainsFunc(filepath.SplitList(loggedPath), func(entry string) bool {
			return strings.HasPrefix(entry, toolsRoot)
		}) {
			t.Errorf("go install PATH unexpectedly contains tools dir %s: %s", toolsRoot, loggedPath)
		}
	}
}

func TestGetInstallDir(t *testing.T) {
	for _, test := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "LIBRARIAN_BIN set",
			env:  map[string]string{cache.EnvLibrarianBin: "/custom/install/dir"},
			want: "/custom/install/dir/go_tools",
		},
		{
			name: "LIBRARIAN_BIN empty",
			env:  map[string]string{cache.EnvLibrarianCache: "/my/home/cache"},
			want: "/my/home/cache/bin/go_tools",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			for k, v := range test.env {
				t.Setenv(k, v)
			}
			got, err := InstallDir()
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestToolchainInstallDir(t *testing.T) {
	stubDir := buildFakeGoBinary(t)
	basePath := stubDir + string(filepath.ListSeparator) + os.Getenv(envPath)
	for _, test := range []struct {
		name      string
		goVersion string
		wantDir   string
	}{
		{
			name:      "standard release",
			goVersion: "go1.26.1",
			wantDir:   "go1.26.1",
		},
		{
			name:      "release candidate",
			goVersion: "go1.27rc1",
			wantDir:   "go1.27rc1",
		},
		{
			name:      "GOEXPERIMENT with hyphen",
			goVersion: "go1.26.1-X:boringcrypto",
			wantDir:   "go1.26.1-X_boringcrypto",
		},
		{
			name:      "GOEXPERIMENT with space",
			goVersion: "go1.26.1 X:boringcrypto",
			wantDir:   "go1.26.1-X_boringcrypto",
		},
		{
			name:      "devel build",
			goVersion: "devel go1.27-abc123 Thu Dec 3 12:00:00 2026 +0000",
			wantDir:   "devel-b72d12ce9f213162",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			binDir := t.TempDir()
			t.Setenv(cache.EnvLibrarianBin, binDir)
			t.Setenv("FAKE_GOVERSION", test.goVersion)
			t.Setenv(envPath, basePath)

			got, err := ToolchainInstallDir(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			want := filepath.Join(binDir, toolsDir, test.wantDir)
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestToolchainInstallDir_Error(t *testing.T) {
	stubDir := buildFakeGoBinary(t)
	basePath := stubDir + string(filepath.ListSeparator) + os.Getenv(envPath)
	for _, test := range []struct {
		name      string
		goVersion string
		wantErr   error
	}{
		{
			name:      "empty GOVERSION",
			goVersion: "",
			wantErr:   errEmptyGoVersion,
		},
		{
			name:      "dot segment",
			goVersion: ".",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "parent traversal",
			goVersion: "..",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "three dots",
			goVersion: "...",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "relative traversal",
			goVersion: "../outside",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "forward slash subpath",
			goVersion: "go1.26/sub",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "backslash subpath",
			goVersion: `go1.26\sub`,
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "absolute path",
			goVersion: "/tmp/evil",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "drive or colon",
			goVersion: "C:evil",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "embedded whitespace",
			goVersion: "go1.26 1",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "GOTOOLCHAIN auto directive",
			goVersion: "auto",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "GOTOOLCHAIN path directive",
			goVersion: "path",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "GOTOOLCHAIN local directive",
			goVersion: "local",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "GOTOOLCHAIN plus auto suffix",
			goVersion: "go1.26.1+auto",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "GOTOOLCHAIN plus path suffix",
			goVersion: "go1.26.1+path",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "trailing dot",
			goVersion: "go1.26.1.",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "semicolon path separator",
			goVersion: "go1.26.1;evil",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "escape char in version",
			goVersion: "go1.26.1\x1b",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "slash in GOEXPERIMENT",
			goVersion: "go1.26.1-X:bad/exp",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "bare devel",
			goVersion: "devel",
			wantErr:   errInvalidGoVersion,
		},
		{
			name:      "escape char in devel",
			goVersion: "devel go1.27\x1b",
			wantErr:   errInvalidGoVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(cache.EnvLibrarianBin, t.TempDir())
			t.Setenv("FAKE_GOVERSION", test.goVersion)
			t.Setenv(envPath, basePath)

			_, gotErr := ToolchainInstallDir(t.Context())
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("ToolchainInstallDir() error = %v, want %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestParseToolchainVersion_Error(t *testing.T) {
	for _, test := range []struct {
		name      string
		goVersion string
	}{
		{
			name:      "NUL byte in version",
			goVersion: "go1.26.1\x00",
		},
		{
			name:      "NUL byte in devel",
			goVersion: "devel go1.27\x00",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, _, gotErr := parseToolchainVersion(test.goVersion)
			if !errors.Is(gotErr, errInvalidGoVersion) {
				t.Errorf("parseToolchainVersion(%q) error = %v, want %v", test.goVersion, gotErr, errInvalidGoVersion)
			}
		})
	}
}

func TestToolchainInstallDir_GoEnvError(t *testing.T) {
	stubDir := buildFakeGoBinary(t)
	t.Setenv(cache.EnvLibrarianBin, t.TempDir())
	t.Setenv("FAKE_GOVERSION_FAIL", "1")
	t.Setenv(envPath, stubDir+string(filepath.ListSeparator)+os.Getenv(envPath))

	_, gotErr := ToolchainInstallDir(t.Context())
	if _, ok := errors.AsType[*exec.ExitError](gotErr); !ok {
		t.Errorf("ToolchainInstallDir() error = %v, want *exec.ExitError", gotErr)
	}
}

func buildFakeGoBinary(t *testing.T) string {
	t.Helper()
	dir, err := getFakeGoDir()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func initFakeGoDir() (string, error) {
	dir, err := os.MkdirTemp("", "librarian-fakego-*")
	if err != nil {
		return "", err
	}
	fakeGoDir = dir
	outName := command.Go
	if runtime.GOOS == "windows" {
		outName += ".exe"
	}
	outPath := filepath.Join(dir, outName)
	srcPath := filepath.Join("testdata", "fakego", "main.go")
	if err := command.Run(context.Background(), command.Go, "build", "-o", outPath, srcPath); err != nil {
		return "", err
	}
	return dir, nil
}
