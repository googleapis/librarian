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

package rust

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestResolveDependencies_Success(t *testing.T) {
	testhelper.RequireCommand(t, "protoc")
	googleapisDir, err := filepath.Abs("../../testdata/googleapis")
	if err != nil {
		t.Fatal(err)
	}
	sources := &sources.Sources{
		Googleapis: googleapisDir,
	}

	for _, test := range []struct {
		name string
		lib  *config.Library
		cfg  *config.Config
		want []*config.RustPackageDependency
	}{
		{
			name: "resolve from other libraries",
			lib: &config.Library{
				Name: "google-cloud-gkehub-v1",
				APIs: []*config.API{
					{Path: "google/cloud/gkehub/v1"},
				},
			},
			cfg: &config.Config{
				Sources: &config.Sources{
					Googleapis: &config.Source{Dir: googleapisDir},
				},
				Language: config.LanguageRust,
				Default: &config.Default{
					Rust: &config.RustDefault{
						PackageDependencies: []*config.RustPackageDependency{
							{Name: "google-cloud-rpc", Package: "google-cloud-rpc", Source: "google.rpc"},
						},
					},
				},
				Libraries: []*config.Library{
					{
						Name: "google-cloud-gkehub-configmanagement-v1",
						APIs: []*config.API{
							{Path: "google/cloud/gkehub/v1/configmanagement"},
						},
					},
					{
						Name: "no-apis-library",
					},
				},
			},
			want: []*config.RustPackageDependency{
				{Name: "google-cloud-gkehub-configmanagement-v1", Package: "google-cloud-gkehub-configmanagement-v1", Source: "google.cloud.gkehub.configmanagement.v1"},
			},
		},
		{
			name: "respect default dependencies",
			lib: &config.Library{
				Name: "google-cloud-secretmanager-v1",
				APIs: []*config.API{
					{Path: "google/cloud/secretmanager/v1"},
				},
			},
			cfg: &config.Config{
				Sources: &config.Sources{
					Googleapis: &config.Source{Dir: googleapisDir},
				},
				Language: config.LanguageRust,
				Default: &config.Default{
					Rust: &config.RustDefault{
						PackageDependencies: []*config.RustPackageDependency{
							{Name: "google-cloud-iam-v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
							{Name: "google-cloud-location", Package: "google-cloud-location", Source: "google.cloud.location"},
							{Name: "google-cloud-type", Package: "google-cloud-type", Source: "google.type"},
							{Name: "google-cloud-wkt", Package: "google-cloud-wkt", Source: "google.protobuf"},
						},
					},
				},
			},
			want: nil,
		},
		{
			name: "existing dependencies preserved",
			lib: &config.Library{
				Name: "google-cloud-secretmanager-v1",
				APIs: []*config.API{
					{Path: "google/cloud/secretmanager/v1"},
				},
				Rust: &config.RustCrate{
					PackageDependencies: []*config.RustPackageDependency{
						{Name: "custom", Package: "custom-crate", Source: "custom.proto"},
					},
				},
			},
			cfg: &config.Config{
				Sources: &config.Sources{
					Googleapis: &config.Source{Dir: googleapisDir},
				},
				Language: config.LanguageRust,
				Default: &config.Default{
					Rust: &config.RustDefault{
						PackageDependencies: []*config.RustPackageDependency{
							{Name: "google-cloud-iam-v1", Package: "google-cloud-iam-v1", Source: "google.iam.v1"},
							{Name: "google-cloud-location", Package: "google-cloud-location", Source: "google.cloud.location"},
							{Name: "google-cloud-type", Package: "google-cloud-type", Source: "google.type"},
						},
					},
				},
			},
			want: []*config.RustPackageDependency{
				{Name: "custom", Package: "custom-crate", Source: "custom.proto"},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			wasRustNil := test.lib.Rust == nil
			test.cfg.Libraries = append(test.cfg.Libraries, test.lib)
			_, err := ResolveDependencies(t.Context(), test.cfg, test.lib, sources)
			if err != nil {
				t.Fatalf("ResolveDependencies() error = %v", err)
			}
			gotLib := test.lib
			if wasRustNil && len(test.want) == 0 && gotLib.Rust != nil {
				t.Errorf("lib.Rust should remain nil, got: %+v", gotLib.Rust)
			}
			var got []*config.RustPackageDependency
			if gotLib.Rust != nil {
				got = gotLib.Rust.PackageDependencies
			}
			sort.Slice(got, func(i, j int) bool {
				return got[i].Source < got[j].Source
			})
			sort.Slice(test.want, func(i, j int) bool {
				return test.want[i].Source < test.want[j].Source
			})
			if diff := cmp.Diff(test.want, got, cmpopts.IgnoreUnexported(config.RustPackageDependency{})); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResolveExternalPackages_SkipsOffboarded(t *testing.T) {
	lib := &config.Library{
		Name: "google-cloud-consumer-v1",
		APIs: []*config.API{
			{Path: "google/cloud/consumer/v1"},
		},
	}
	cfg := &config.Config{
		Language: config.LanguageRust,
		Libraries: []*config.Library{
			lib,
			{
				Name:       "google-cloud-offboarded-byname-v1",
				Offboarded: true,
			},
			{
				Name:       "google-cloud-offboarded-byapi-v1",
				Offboarded: true,
				APIs: []*config.API{
					{Path: "google/cloud/offboarded/byapi/v1"},
				},
			},
			{
				Name: "google-cloud-active-v1",
				APIs: []*config.API{
					{Path: "google/cloud/active/v1"},
				},
			},
		},
	}
	externalPackages := map[string]bool{
		"google.cloud.offboarded.byname.v1": true,
		"google.cloud.offboarded.byapi.v1":  true,
		"google.cloud.active.v1":            true,
	}

	resolveExternalPackages(cfg, lib, externalPackages)

	want := []*config.RustPackageDependency{
		{
			Name:    "google-cloud-active-v1",
			Package: "google-cloud-active-v1",
			Source:  "google.cloud.active.v1",
		},
	}
	var got []*config.RustPackageDependency
	if lib.Rust != nil {
		got = lib.Rust.PackageDependencies
	}
	if diff := cmp.Diff(want, got, cmpopts.IgnoreUnexported(config.RustPackageDependency{})); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestResolveDependencies_OffboardedLibraryIsNoOp(t *testing.T) {
	lib := &config.Library{
		Name:       "google-cloud-offboarded-v1",
		Offboarded: true,
		APIs: []*config.API{
			{Path: "google/cloud/nonexistent/v1"},
		},
	}
	cfg := &config.Config{
		Language:  config.LanguageRust,
		Libraries: []*config.Library{lib},
	}
	got, err := ResolveDependencies(t.Context(), cfg, lib, &sources.Sources{Googleapis: "/nonexistent"})
	if err != nil {
		t.Fatal(err)
	}
	if got != cfg {
		t.Errorf("ResolveDependencies() returned different config pointer")
	}
	if lib.Rust != nil {
		t.Errorf("lib.Rust = %+v, want nil", lib.Rust)
	}
}
