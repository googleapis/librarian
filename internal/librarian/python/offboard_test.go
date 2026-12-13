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

package python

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
			apiPath: "google/cloud/secretmanager/v1beta1",
			want:    nil,
		},
		{
			name: "nil python config",
			lib: &config.Library{
				Name: "google-cloud-secret-manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			apiPath: "google/cloud/secretmanager/v1beta1",
			want: &config.Library{
				Name: "google-cloud-secret-manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
		},
		{
			name: "deletes removed api from opt_args_by_api while keeping sibling",
			lib: &config.Library{
				Name: "google-cloud-secret-manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
					OptArgsByAPI: map[string][]string{
						"google/cloud/secretmanager/v1":      {"opt1"},
						"google/cloud/secretmanager/v1beta1": {"opt2"},
					},
				},
			},
			apiPath: "google/cloud/secretmanager/v1beta1",
			want: &config.Library{
				Name: "google-cloud-secret-manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
					OptArgsByAPI: map[string][]string{
						"google/cloud/secretmanager/v1": {"opt1"},
					},
				},
			},
		},
		{
			name: "nils opt_args_by_api when last entry removed",
			lib: &config.Library{
				Name: "google-cloud-secret-manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
					OptArgsByAPI: map[string][]string{
						"google/cloud/secretmanager/v1beta1": {"opt2"},
					},
				},
			},
			apiPath: "google/cloud/secretmanager/v1beta1",
			want: &config.Library{
				Name: "google-cloud-secret-manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "deletes removed api from proto_only_apis while keeping sibling",
			lib: &config.Library{
				Name: "google-cloud-compute",
				APIs: []*config.API{
					{Path: "google/cloud/compute/v1"},
					{Path: "google/cloud/common"},
				},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
					ProtoOnlyAPIs:  []string{"google/cloud/common", "google/cloud/legacy"},
				},
			},
			apiPath: "google/cloud/legacy",
			want: &config.Library{
				Name: "google-cloud-compute",
				APIs: []*config.API{
					{Path: "google/cloud/compute/v1"},
					{Path: "google/cloud/common"},
				},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
					ProtoOnlyAPIs:  []string{"google/cloud/common"},
				},
			},
		},
		{
			name: "nils proto_only_apis when last entry removed",
			lib: &config.Library{
				Name: "google-cloud-compute",
				APIs: []*config.API{{Path: "google/cloud/compute/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
					ProtoOnlyAPIs:  []string{"google/cloud/common"},
				},
			},
			apiPath: "google/cloud/common",
			want: &config.Library{
				Name: "google-cloud-compute",
				APIs: []*config.API{{Path: "google/cloud/compute/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "updates default_version from v1beta to v1",
			lib: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1beta",
				},
			},
			apiPath: "google/shopping/merchant/accounts/v1beta",
			want: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "updates default_version from v1 to v2",
			lib: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v2"},
					{Path: "google/cloud/example/v1beta"},
				},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
			apiPath: "google/cloud/example/v1",
			want: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v2"},
					{Path: "google/cloud/example/v1beta"},
				},
				Python: &config.PythonPackage{
					DefaultVersion: "v2",
				},
			},
		},
		{
			name: "updates default_version from v1 to v1beta when only beta remains",
			lib: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{{Path: "google/cloud/example/v1beta"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
			apiPath: "google/cloud/example/v1",
			want: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{{Path: "google/cloud/example/v1beta"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1beta",
				},
			},
		},
		{
			name: "prefers non-proto-only API when updating default_version",
			lib: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v2"},
					{Path: "google/cloud/example/v1beta"},
				},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
					ProtoOnlyAPIs:  []string{"google/cloud/example/v2"},
				},
			},
			apiPath: "google/cloud/example/v1",
			want: &config.Library{
				Name: "google-cloud-example",
				APIs: []*config.API{
					{Path: "google/cloud/example/v2"},
					{Path: "google/cloud/example/v1beta"},
				},
				Python: &config.PythonPackage{
					DefaultVersion: "v1beta",
					ProtoOnlyAPIs:  []string{"google/cloud/example/v2"},
				},
			},
		},
		{
			name: "updates non-standard default_version such as oauth2 to v1",
			lib: &config.Library{
				Name: "google-cloud-auth",
				APIs: []*config.API{{Path: "google/cloud/auth/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "oauth2",
				},
			},
			apiPath: "google/cloud/auth/oauth2",
			want: &config.Library{
				Name: "google-cloud-auth",
				APIs: []*config.API{{Path: "google/cloud/auth/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "clears default_version and nils python when only unversioned proto-only API remains",
			lib: &config.Library{
				Name: "google-cloud-common",
				APIs: []*config.API{{Path: "google/cloud/common"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
			apiPath: "google/cloud/common/v1",
			want: &config.Library{
				Name: "google-cloud-common",
				APIs: []*config.API{{Path: "google/cloud/common"}},
			},
		},
		{
			name: "preserves default_version when non-default version is removed",
			lib: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
			apiPath: "google/shopping/merchant/accounts/v1beta",
			want: &config.Library{
				Name: "google-shopping-merchant-accounts",
				APIs: []*config.API{{Path: "google/shopping/merchant/accounts/v1"}},
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
		},
		{
			name: "preserves default_version when another remaining API shares the same version",
			lib: &config.Library{
				Name: "google-cloud-multi",
				APIs: []*config.API{
					{Path: "google/cloud/other/v1"},
					{Path: "google/cloud/multi/v2"},
				},
				Python: &config.PythonPackage{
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
				Python: &config.PythonPackage{
					DefaultVersion: "v1",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := OffboardAPI(test.lib, test.apiPath)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
