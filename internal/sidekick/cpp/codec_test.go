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
		name  string
		input *config.CppService
		want  *codec
	}{
		{
			name: "defaults grpc transport to true and fills current year",
			input: &config.CppService{
				ServiceProtoPath: "google/cloud/secretmanager/v1/service.proto",
				ProductPath:      "google/cloud/secretmanager/v1/",
			},
			want: &codec{
				ServiceProtoPath:      "google/cloud/secretmanager/v1/service.proto",
				ProductPath:           "google/cloud/secretmanager/v1",
				CopyrightYear:         currentYear,
				OmittedServices:       map[string]bool{},
				GenerateGrpcTransport: true,
			},
		},
		{
			name: "explicit flags and mappings",
			input: &config.CppService{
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
			got, err := newCodec(test.input)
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
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := newCodec(test.input)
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
		GenerateGrpcTransport:   true,
		HasRetryableStatusCodes: true,
	}
}
