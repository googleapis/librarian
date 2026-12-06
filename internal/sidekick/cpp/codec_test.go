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

package cpp

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestNewCodec(t *testing.T) {
	currentYear := strconv.Itoa(time.Now().UTC().Year())
	for _, test := range []struct {
		name   string
		libCfg *config.CppLibrary
		svcCfg *config.CppService
		want   *codec
	}{
		{
			name: "defaults grpc transport to true and fills current year",
			svcCfg: &config.CppService{
				ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
				ProductPath:          "google/cloud/secretmanager/v1/",
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			want: &codec{
				ServiceProtoPath:        "google/cloud/secretmanager/v1/service.proto",
				ProductPath:             "google/cloud/secretmanager/v1",
				CopyrightYear:           currentYear,
				OmittedServices:         map[string]bool{},
				RetryableStatusCodes:    []string{"kUnavailable"},
				HasRetryableStatusCodes: true,
				GenerateGrpcTransport:   true,
			},
		},
		{
			name: "normalizes namespace_root from library config",
			libCfg: &config.CppLibrary{
				NamespaceRoot: "generator/integration_tests/",
			},
			svcCfg: &config.CppService{
				ServiceProtoPath:     "generator/integration_tests/test.proto",
				ProductPath:          "generator/integration_tests/golden/v1",
				CopyrightYear:        "2022",
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			want: &codec{
				ServiceProtoPath:        "generator/integration_tests/test.proto",
				ProductPath:             "generator/integration_tests/golden/v1",
				NamespaceRoot:           "generator/integration_tests",
				CopyrightYear:           "2022",
				OmittedServices:         map[string]bool{},
				RetryableStatusCodes:    []string{"kUnavailable"},
				HasRetryableStatusCodes: true,
				GenerateGrpcTransport:   true,
			},
		},
		{
			name: "dot namespace_root normalizes to empty",
			libCfg: &config.CppLibrary{
				NamespaceRoot: ".",
			},
			svcCfg: &config.CppService{
				ServiceProtoPath:     "google/cloud/secretmanager/v1/service.proto",
				ProductPath:          "google/cloud/secretmanager/v1",
				CopyrightYear:        "2024",
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			want: &codec{
				ServiceProtoPath:        "google/cloud/secretmanager/v1/service.proto",
				ProductPath:             "google/cloud/secretmanager/v1",
				CopyrightYear:           "2024",
				OmittedServices:         map[string]bool{},
				RetryableStatusCodes:    []string{"kUnavailable"},
				HasRetryableStatusCodes: true,
				GenerateGrpcTransport:   true,
			},
		},
		{
			name: "omit_retry_traits allows empty retryable status codes",
			svcCfg: &config.CppService{
				ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
				ProductPath:      "google/cloud/secretmanager/v1",
				CopyrightYear:    "2024",
				OmitRetryTraits:  true,
			},
			want: &codec{
				ServiceProtoPath:      "google/cloud/secretmanager/v1/service.proto",
				ProductPath:           "google/cloud/secretmanager/v1",
				CopyrightYear:         "2024",
				OmittedServices:       map[string]bool{},
				OmitRetryTraits:       true,
				GenerateGrpcTransport: true,
			},
		},
		{
			name: "explicit flags and mappings",
			svcCfg: &config.CppService{
				ServiceProtoPath:            "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:                 "google/cloud/compute/disks/v1",
				CopyrightYear:               "2023",
				OmittedServices:             []string{"LegacyService"},
				ServiceNameMapping:          map[string]string{"Publisher": "TopicAdmin"},
				OmitClient:                  true,
				OmitConnection:              true,
				OmitStubFactory:             true,
				GenerateGrpcTransport:       new(false),
				GenerateRestTransport:       true,
				GenerateRoundRobinDecorator: true,
				RetryableStatusCodes:        []string{"kUnavailable"},
				IdempotencyOverrides: []*config.CppIdempotencyOverride{
					{RPCName: "Disks.Insert", Idempotency: "IDEMPOTENT"},
					{RPCName: "Disks.Get", Idempotency: "NON_IDEMPOTENT"},
				},
			},
			want: &codec{
				ServiceProtoPath:            "google/cloud/compute/disks/v1/disks.proto",
				ProductPath:                 "google/cloud/compute/disks/v1",
				CopyrightYear:               "2023",
				OmittedServices:             map[string]bool{"LegacyService": true},
				RetryableStatusCodes:        []string{"kUnavailable"},
				ServiceNameMapping:          map[string]string{"Publisher": "TopicAdmin"},
				IdempotencyOverrides:        map[string]string{"Disks.Insert": "kIdempotent", "Disks.Get": "kNonIdempotent"},
				OmitClient:                  true,
				OmitConnection:              true,
				OmitStubFactory:             true,
				GenerateGrpcTransport:       false,
				GenerateRestTransport:       true,
				GenerateRoundRobinDecorator: true,
				HasRetryableStatusCodes:     true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := newCodec(test.libCfg, test.svcCfg)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewCodec_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		input   *config.CppService
		wantErr error
	}{
		{
			name:    "nil service config",
			input:   nil,
			wantErr: ErrMissingServiceConfig,
		},
		{
			name:    "empty product path",
			input:   &config.CppService{},
			wantErr: ErrMissingProductPath,
		},
		{
			name:    "absolute product path",
			input:   &config.CppService{ProductPath: "/google/cloud/secretmanager/v1"},
			wantErr: ErrInvalidProductPath,
		},
		{
			name:    "parent traversal product path",
			input:   &config.CppService{ProductPath: "../outside"},
			wantErr: ErrInvalidProductPath,
		},
		{
			name:    "dot product path",
			input:   &config.CppService{ProductPath: "."},
			wantErr: ErrInvalidProductPath,
		},
		{
			name: "service name mapping with path traversal",
			input: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Echo": "foo/../../evil"},
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name: "service name mapping with empty value",
			input: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Echo": ""},
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name: "service name mapping starting with digit",
			input: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Echo": "123Service"},
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name: "service name mapping with backslash",
			input: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Echo": `Foo\Bar`},
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name: "service name mapping with dot",
			input: &config.CppService{
				ProductPath:        "google/cloud/test/v1",
				ServiceNameMapping: map[string]string{"Echo": "Foo.Bar"},
			},
			wantErr: ErrInvalidServiceName,
		},
		{
			name: "invalid idempotency override value",
			input: &config.CppService{
				ProductPath:          "google/cloud/test/v1",
				RetryableStatusCodes: []string{"kUnavailable"},
				IdempotencyOverrides: []*config.CppIdempotencyOverride{
					{RPCName: "Echo.Ping", Idempotency: "MAYBE"},
				},
			},
			wantErr: ErrInvalidIdempotency,
		},
		{
			name: "empty idempotency override value",
			input: &config.CppService{
				ProductPath:          "google/cloud/test/v1",
				RetryableStatusCodes: []string{"kUnavailable"},
				IdempotencyOverrides: []*config.CppIdempotencyOverride{
					{RPCName: "Echo.Ping", Idempotency: ""},
				},
			},
			wantErr: ErrInvalidIdempotency,
		},
		{
			name: "missing retryable status codes with connection",
			input: &config.CppService{
				ProductPath: "google/cloud/test/v1",
			},
			wantErr: ErrMissingRetryableStatusCodes,
		},
		{
			name: "invalid endpoint location style",
			input: &config.CppService{
				ProductPath:           "google/cloud/test/v1",
				RetryableStatusCodes:  []string{"kUnavailable"},
				EndpointLocationStyle: "BOGUS_STYLE",
			},
			wantErr: ErrInvalidEndpointLocationStyle,
		},
		{
			name: "hyphenated product path segment",
			input: &config.CppService{
				ProductPath:          "google/cloud/area-insights/v1",
				RetryableStatusCodes: []string{"kUnavailable"},
			},
			wantErr: ErrInvalidProductPath,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := newCodec(nil, test.input)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("newCodec() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func newTestCodec() *codec {
	return &codec{
		ServiceProtoPath:        "google/cloud/secretmanager/v1/service.proto",
		ProductPath:             "google/cloud/secretmanager/v1",
		CopyrightYear:           "2021",
		OmittedServices:         map[string]bool{},
		RetryableStatusCodes:    []string{"kUnavailable"},
		GenerateGrpcTransport:   true,
		HasRetryableStatusCodes: true,
	}
}
