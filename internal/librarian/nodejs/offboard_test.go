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

package nodejs

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestOffboardAPI(t *testing.T) {
	for _, test := range []struct {
		name    string
		lib     *config.Library
		apiPath string
		want    *config.Library
	}{
		{
			name:    "nil library",
			lib:     nil,
			apiPath: "google/shopping/merchant/accounts/v1beta",
			want:    nil,
		},
		{
			name: "nil nodejs config",
			lib: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
			},
			apiPath: "google/shopping/merchant/accounts/v1beta",
			want: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
			},
		},
		{
			name: "empty default_version is no-op",
			lib: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Nodejs: &config.NodejsPackage{
					PackageName: "@google-shopping/accounts",
				},
			},
			apiPath: "google/shopping/merchant/accounts/v1beta",
			want: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Nodejs: &config.NodejsPackage{
					PackageName: "@google-shopping/accounts",
				},
			},
		},
		{
			name: "updates default_version from v1beta to v1 and preserves package_name",
			lib: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Nodejs: &config.NodejsPackage{
					PackageName:    "@google-shopping/accounts",
					DefaultVersion: "v1beta",
				},
			},
			apiPath: "google/shopping/merchant/accounts/v1beta",
			want: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Nodejs: &config.NodejsPackage{
					PackageName:    "@google-shopping/accounts",
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "preserves default_version when non-default version removed",
			lib: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Nodejs: &config.NodejsPackage{
					PackageName:    "@google-shopping/accounts",
					DefaultVersion: "v1",
				},
			},
			apiPath: "google/shopping/merchant/accounts/v1beta",
			want: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Nodejs: &config.NodejsPackage{
					PackageName:    "@google-shopping/accounts",
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "preserves default_version when another remaining API shares version",
			lib: &config.Library{
				Name: "google-cloud-multi",
				APIs: []*config.API{
					{Path: "google/cloud/other/v1"},
					{Path: "google/cloud/multi/v2"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v1",
				},
			},
			apiPath: "google/cloud/multi/v1",
			want: &config.Library{
				Name: "google-cloud-multi",
				APIs: []*config.API{
					{Path: "google/cloud/other/v1"},
					{Path: "google/cloud/multi/v2"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "selects highest stable version when multiple versions remain",
			lib: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v1"},
					{Path: "google/cloud/example/v2"},
					{Path: "google/cloud/example/v2beta1"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v1alpha",
				},
			},
			apiPath: "google/cloud/example/v1alpha",
			want: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v1"},
					{Path: "google/cloud/example/v2"},
					{Path: "google/cloud/example/v2beta1"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v2",
				},
			},
		},
		{
			name: "selects v1 over v1beta when multiple versions remain",
			lib: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v1beta"},
					{Path: "google/cloud/example/v1"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v2",
				},
			},
			apiPath: "google/cloud/example/v2",
			want: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v1beta"},
					{Path: "google/cloud/example/v1"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v1",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := OffboardAPI(test.lib, test.apiPath)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
