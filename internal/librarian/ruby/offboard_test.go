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

package ruby

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestActiveWrappers(t *testing.T) {
	for _, test := range []struct {
		name      string
		target    *config.Library
		libraries []*config.Library
		want      []string
	}{
		{
			name: "active wrapper references versioned gem via apis",
			target: &config.Library{
				Name: "google-cloud-secret_manager-v1",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-secret_manager",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
			want: []string{"google-cloud-secret_manager"},
		},
		{
			name: "active wrapper references versioned gem via ruby.wrapper_of alongside different api",
			target: &config.Library{
				Name: "google-cloud-secret_manager-v1beta1",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1beta1"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-secret_manager",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0;v1beta1:0.1"}},
				},
			},
			want: []string{"google-cloud-secret_manager"},
		},
		{
			name: "active multi-wrapper references versioned gem via api ruby-cloud-wrapper-of",
			target: &config.Library{
				Name: "google-cloud-workflows-executions-v1beta",
				APIs: []*config.API{{Path: "google/cloud/workflows/executions/v1beta"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-workflows",
					APIs: []*config.API{
						{Path: "google/cloud/workflows/v1"},
						{
							Path: "google/cloud/workflows/executions/v1",
							Ruby: &config.RubyAPI{
								RubyCloudOpts: &config.RubyCloudOpts{
									WrapperOf: "v1:0.0;v1beta:0.0",
								},
							},
						},
					},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
			want: []string{"google-cloud-workflows"},
		},
		{
			name: "api ruby-cloud-wrapper-of overrides library wrapper_of",
			target: &config.Library{
				Name: "google-cloud-workflows-executions-v1beta",
				APIs: []*config.API{{Path: "google/cloud/workflows/executions/v1beta"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-workflows",
					APIs: []*config.API{
						{Path: "google/cloud/workflows/v1"},
						{
							Path: "google/cloud/workflows/executions/v1",
							Ruby: &config.RubyAPI{
								RubyCloudOpts: &config.RubyCloudOpts{
									WrapperOf: "v1:0.0",
								},
							},
						},
					},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0;v1beta:0.0"}},
				},
			},
		},
		{
			name: "multiple matching wrappers are returned sorted",
			target: &config.Library{
				Name: "google-cloud-secret_manager-v1",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-secret_manager_z",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
				{
					Name: "google-cloud-secret_manager_a",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
			want: []string{"google-cloud-secret_manager_a", "google-cloud-secret_manager_z"},
		},
		{
			name: "active wrapper referencing sibling version does not block different version",
			target: &config.Library{
				Name: "google-cloud-secret_manager-v1beta1",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1beta1"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-secret_manager",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
		},
		{
			name: "active wrapper for different service does not match",
			target: &config.Library{
				Name: "google-cloud-secret_manager-v1",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-other",
					APIs: []*config.API{{Path: "google/cloud/other/v1"}},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
		},
		{
			name: "offboarded wrapper is ignored",
			target: &config.Library{
				Name: "google-cloud-secret_manager-v1",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			libraries: []*config.Library{
				{
					Name:       "google-cloud-secret_manager",
					Offboarded: true,
					APIs:       []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby:       &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
		},
		{
			name: "wrapper target returns nil",
			target: &config.Library{
				Name: "google-cloud-secret_manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
			},
			libraries: []*config.Library{
				{
					Name: "google-cloud-secret_manager",
					APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
					Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := ActiveWrappers(test.libraries, test.target)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFilterOutAPI(t *testing.T) {
	for _, test := range []struct {
		name    string
		lib     *config.Library
		apiPath string
		want    []*config.API
	}{
		{
			name:    "nil library",
			lib:     nil,
			apiPath: "google/cloud/secretmanager/v1",
			want:    nil,
		},
		{
			name: "versioned gem removes exact versioned api",
			lib: &config.Library{
				Name: "google-cloud-secret_manager-v1",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			apiPath: "google/cloud/secretmanager/v1",
			want:    []*config.API{},
		},
		{
			name: "wrapper gem removes unversioned path",
			lib: &config.Library{
				Name: "google-cloud-secret_manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
			},
			apiPath: "google/cloud/secretmanager",
			want:    []*config.API{},
		},
		{
			name: "wrapper gem keeps apis when given versioned path",
			lib: &config.Library{
				Name: "google-cloud-secret_manager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
			},
			apiPath: "google/cloud/secretmanager/v1",
			want:    []*config.API{{Path: "google/cloud/secretmanager/v1"}},
		},
		{
			name: "multi-wrapper gem removes only matching sub-service",
			lib: &config.Library{
				Name: "google-cloud-workflows",
				APIs: []*config.API{
					{Path: "google/cloud/workflows/v1"},
					{Path: "google/cloud/workflows/executions/v1"},
				},
				Ruby: &config.RubyPackage{WrapperOf: []string{"v1:0.0"}},
			},
			apiPath: "google/cloud/workflows/executions",
			want:    []*config.API{{Path: "google/cloud/workflows/v1"}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := FilterOutAPI(test.lib, test.apiPath)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
