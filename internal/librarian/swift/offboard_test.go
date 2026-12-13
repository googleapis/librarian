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

package swift

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestOffboard(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want *config.SwiftPackage
	}{
		{
			name: "nil library",
			lib:  nil,
			want: nil,
		},
		{
			name: "standard library without swift config",
			lib: &config.Library{
				Name: "google-cloud-tpu-v2",
			},
			want: nil,
		},
		{
			name: "empty swift config",
			lib: &config.Library{
				Name:  "google-cloud-tpu-v2",
				Swift: &config.SwiftPackage{},
			},
			want: nil,
		},
		{
			name: "redundant library name override stripped",
			lib: &config.Library{
				Name: "google-showcase-v1beta1",
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleShowcaseV1Beta1",
				},
			},
			want: nil,
		},
		{
			name: "redundant library name override with swift prefix stripped",
			lib: &config.Library{
				Name: "swift-google-type",
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleType",
				},
			},
			want: nil,
		},
		{
			name: "non-default acronym library name override preserved",
			lib: &config.Library{
				Name: "google-cloud-beyondcorp-appconnections-v1",
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
				},
			},
			want: &config.SwiftPackage{
				LibraryNameOverride: "GoogleCloudBeyondCorpAppConnectionsV1",
			},
		},
		{
			name: "package name override preserved",
			lib: &config.Library{
				Name: "grafeas-v1",
				Swift: &config.SwiftPackage{
					PackageNameOverride: "google-grafeas-v1",
				},
			},
			want: &config.SwiftPackage{
				PackageNameOverride: "google-grafeas-v1",
			},
		},
		{
			name: "redundant library name override stripped while keeping package name override",
			lib: &config.Library{
				Name: "google-showcase-v1beta1",
				Swift: &config.SwiftPackage{
					LibraryNameOverride: "GoogleShowcaseV1Beta1",
					PackageNameOverride: "custom-showcase-v1beta1",
				},
			},
			want: &config.SwiftPackage{
				PackageNameOverride: "custom-showcase-v1beta1",
			},
		},
		{
			name: "legacy modules and codegen fields stripped while preserving overrides",
			lib: &config.Library{
				Name: "google-cloud-timeseriesinsights-v1",
				Swift: &config.SwiftPackage{
					Dependencies:              []config.SwiftDependency{{Name: "GoogleGax"}},
					DefaultVersion:            "0.7.0",
					LibraryNameOverride:       "GoogleCloudTimeseriesInsightsV1",
					PackageNameOverride:       "google-cloud-timeseriesinsights-v1",
					IncludeList:               []string{"service.proto"},
					IncludedIDs:               []string{".google.cloud.timeseriesinsights.v1.Service"},
					SkippedIds:                []string{".google.cloud.timeseriesinsights.v1.Unused"},
					Modules:                   []*config.SwiftModule{{Output: "generated/swift-google-cloud-timeseriesinsights-v1/Sources/GoogleCloudTimeseriesInsightsV1/version", ModuleType: "package-version"}},
					NameOverrides:             map[string]string{".foo": "Bar"},
					PerServiceTraits:          true,
					DefaultTraits:             []string{"Default"},
					Discovery:                 &config.SwiftDiscovery{OperationID: ".op"},
					LROAnyConverter:           "Converter",
					QuickstartServiceOverride: "Service",
					IdempotencyHook:           "hook",
				},
			},
			want: &config.SwiftPackage{
				LibraryNameOverride: "GoogleCloudTimeseriesInsightsV1",
				PackageNameOverride: "google-cloud-timeseriesinsights-v1",
			},
		},
		{
			name: "legacy modules without overrides returns nil",
			lib: &config.Library{
				Name: "google-cloud-tpu-v2",
				Swift: &config.SwiftPackage{
					Modules: []*config.SwiftModule{{Output: "generated/swift-google-cloud-tpu-v2/Sources/GoogleCloudTpuV2/version", ModuleType: "package-version"}},
				},
			},
			want: nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := Offboard(test.lib)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
