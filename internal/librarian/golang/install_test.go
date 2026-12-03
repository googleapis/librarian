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
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/cache"
	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
)

func TestInstall_Error(t *testing.T) {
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
			t.Setenv(cache.EnvLibrarianBin, binDir)
			gotErr := Install(t.Context(), test.tools)
			if !errors.Is(gotErr, test.wantErr) {
				t.Fatalf("Install() error = %v, want %v", gotErr, test.wantErr)
			}
			if _, err := os.Stat(filepath.Join(binDir, toolsDir)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("expected no tools directory created, got stat err = %v", err)
			}
		})
	}
}

func TestInstallGoTools_RetrySucceeds(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script stub test on Windows")
	}
	t.Setenv(cache.EnvLibrarianBin, t.TempDir())
	stubDir := t.TempDir()
	attemptsFile := filepath.Join(t.TempDir(), "attempts.txt")
	createFlakyStubExecutable(t, filepath.Join(stubDir, command.Go), attemptsFile, 3)
	t.Setenv(envPath, stubDir+string(filepath.ListSeparator)+os.Getenv(envPath))

	goTools := []*config.GoTool{
		{Name: "golang.org/x/tools/cmd/goimports", Version: "v0.44.0"},
	}
	if err := installGoTools(t.Context(), goTools, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	got := countLines(t, attemptsFile)
	want := 3
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestInstallGoTools_RetryExhausted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script stub test on Windows")
	}
	t.Setenv(cache.EnvLibrarianBin, t.TempDir())
	stubDir := t.TempDir()
	attemptsFile := filepath.Join(t.TempDir(), "attempts.txt")
	createFlakyStubExecutable(t, filepath.Join(stubDir, command.Go), attemptsFile, 10)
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
			path := filepath.Join(installDir, toolsDir, tool+suffix)
			if _, err := os.Stat(path); err != nil {
				t.Error(err)
			}
		})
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
