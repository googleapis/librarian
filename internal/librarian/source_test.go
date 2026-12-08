// Copyright 2026 Google LLC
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

package librarian

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/cache"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sources"
)

func TestLoadSources(t *testing.T) {
	for _, test := range []struct {
		name    string
		src     *config.Sources
		want    *sources.Sources
		wantErr error
	}{
		{
			name: "success with pre-configured directories",
			src: &config.Sources{
				Googleapis:  &config.Source{Dir: "/path/to/googleapis"},
				Conformance: &config.Source{Dir: "/path/to/conformance"},
				Discovery:   &config.Source{Dir: "/path/to/discovery"},
				Showcase:    &config.Source{Dir: "/path/to/showcase"},
				ProtobufSrc: &config.Source{Dir: "/path/to/protobuf", Subpath: "src"},
			},
			want: &sources.Sources{
				Googleapis:  "/path/to/googleapis",
				Conformance: "/path/to/conformance",
				Discovery:   "/path/to/discovery",
				ProtobufSrc: "/path/to/protobuf/src",
				Showcase:    "/path/to/showcase",
			},
		},
		{
			name:    "nil sources",
			src:     nil,
			wantErr: ErrMissingGoogleapisSource,
		},
		{
			name:    "empty sources",
			src:     &config.Sources{},
			wantErr: ErrMissingGoogleapisSource,
		},
		{
			name: "googleapis dir set",
			src: &config.Sources{
				Googleapis: &config.Source{Dir: "/tmp/googleapis"},
			},
			want: &sources.Sources{
				Googleapis: "/tmp/googleapis",
			},
		},
		{
			name: "discovery dir set",
			src: &config.Sources{
				Googleapis: &config.Source{Dir: "/tmp/googleapis"},
				Discovery:  &config.Source{Dir: "/tmp/discovery"},
			},
			want: &sources.Sources{
				Googleapis: "/tmp/googleapis",
				Discovery:  "/tmp/discovery",
			},
		},
		{
			name: "relative paths are resolved to absolute",
			src: &config.Sources{
				Googleapis: &config.Source{Dir: "relative/path/to/googleapis"},
			},
			want: &sources.Sources{
				Googleapis: func() string {
					p, _ := filepath.Abs("relative/path/to/googleapis")
					return p
				}(),
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := LoadSources(t.Context(), test.src)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Errorf("LoadSources() got error = %v, wantErr %v", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Errorf("LoadSources() got unexpected error: %v", err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("LoadSources() mismatch (-want +got):%s", diff)
			}
		})
	}
}

func TestLoadSources_ReleaseVersion(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv(cache.EnvLibrarianCache, cacheDir)

	googleapisDir := t.TempDir()
	wantShowcase := filepath.Join(cacheDir, "github.com/googleapis/gapic-showcase@gapic-showcase-0.45.0-protos")
	schemaDir := filepath.Join(wantShowcase, "schema", "google", "showcase", "v1beta1")
	if err := os.MkdirAll(schemaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(schemaDir, "echo.proto"), []byte("syntax = \"proto3\";"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := LoadSources(t.Context(), &config.Sources{
		Googleapis: &config.Source{Dir: googleapisDir},
		Showcase: &config.Source{
			Version: "0.45.0",
			SHA256:  "14d83d8954acdcb9d9ae45e9ef50664f7272e9c4772507843c7d2b2ce06f5b78",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &sources.Sources{
		Googleapis: googleapisDir,
		Showcase:   wantShowcase,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("LoadSources() mismatch (-want +got):\n%s", diff)
	}
}

func TestLoadSources_ReleaseErrors(t *testing.T) {
	googleapisDir := t.TempDir()
	for _, test := range []struct {
		name    string
		src     *config.Sources
		wantErr error
	}{
		{
			name: "showcase commit and version both set",
			src: &config.Sources{
				Googleapis: &config.Source{Dir: googleapisDir},
				Showcase: &config.Source{
					Commit:  "abc123",
					Version: "0.45.0",
					SHA256:  "sha",
				},
			},
			wantErr: errConflictingSourceRef,
		},
		{
			name: "version set on non-release source",
			src: &config.Sources{
				Googleapis: &config.Source{
					Version: "1.0.0",
					SHA256:  "sha",
				},
			},
			wantErr: errUnsupportedSourceVersion,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := LoadSources(t.Context(), test.src)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("LoadSources() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}
