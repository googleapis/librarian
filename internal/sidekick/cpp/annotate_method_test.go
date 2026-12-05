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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateMethod(t *testing.T) {
	for _, test := range []struct {
		name      string
		build     func() ([]*api.Message, *api.Method)
		overrides map[string]string
		want      *methodAnnotations
	}{
		{
			name: "GET method with request_id",
			build: func() ([]*api.Message, *api.Method) {
				reqMsg := api.NewTestMessage("GetSecretRequest").
					WithPackage("google.cloud.secretmanager.v1").
					WithFields(
						api.NewTestField("request_id").
							WithType(api.TypezString).
							WithFormatUUID4(true),
					)
				respMsg := api.NewTestMessage("Secret").
					WithPackage("google.cloud.secretmanager.v1")
				m := api.NewTestMethod("GetSecret").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithRawHTTP(&api.RawHTTPRule{Verb: "get", Path: "/v1/{name=projects/*/secrets/*}"}).
					WithConfiguredAutoPopulatedFieldNames("request_id")
				return []*api.Message{reqMsg, respMsg}, m
			},
			want: &methodAnnotations{
				Name:               "GetSecret",
				NameSnake:          "get_secret",
				RequestCppType:     "google::cloud::secretmanager::v1::GetSecretRequest",
				ResponseCppType:    "google::cloud::secretmanager::v1::Secret",
				IsNonStreaming:     true,
				Idempotency:        "kIdempotent",
				RequestIDFieldName: "request_id",
				HasRequestID:       true,
			},
		},
		{
			name: "idempotency override beats default",
			build: func() ([]*api.Message, *api.Method) {
				reqMsg := api.NewTestMessage("CreateSecretRequest").
					WithPackage("google.cloud.secretmanager.v1")
				respMsg := api.NewTestMessage("Secret").
					WithPackage("google.cloud.secretmanager.v1")
				m := api.NewTestMethod("CreateSecret").
					WithInput(reqMsg).
					WithOutput(respMsg).
					WithRawHTTP(&api.RawHTTPRule{Verb: "post", Path: "/v1/{parent=projects/*}/secrets"})
				return []*api.Message{reqMsg, respMsg}, m
			},
			overrides: map[string]string{"SecretManagerService.CreateSecret": "kIdempotent"},
			want: &methodAnnotations{
				Name:            "CreateSecret",
				NameSnake:       "create_secret",
				RequestCppType:  "google::cloud::secretmanager::v1::CreateSecretRequest",
				ResponseCppType: "google::cloud::secretmanager::v1::Secret",
				IsNonStreaming:  true,
				Idempotency:     "kIdempotent",
			},
		},
		{
			name: "SetIamPolicy sets IsSetIamPolicy flag",
			build: func() ([]*api.Message, *api.Method) {
				setIamReq := api.NewTestMessage("SetIamPolicyRequest").WithPackage("google.iam.v1")
				policyMsg := api.NewTestMessage("Policy").WithPackage("google.iam.v1")
				m := api.NewTestMethod("SetIamPolicy").
					WithInput(setIamReq).
					WithOutput(policyMsg)
				return []*api.Message{setIamReq, policyMsg}, m
			},
			want: &methodAnnotations{
				Name:            "SetIamPolicy",
				NameSnake:       "set_iam_policy",
				RequestCppType:  "google::iam::v1::SetIamPolicyRequest",
				ResponseCppType: "google::iam::v1::Policy",
				IsNonStreaming:  true,
				Idempotency:     "kNonIdempotent",
				IsSetIamPolicy:  true,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			msgs, method := test.build()
			svc := api.NewTestService("SecretManagerService").
				WithPackage("google.cloud.secretmanager.v1").
				WithMethods(method)
			model := api.NewTestAPI(msgs, nil, []*api.Service{svc})
			c := newTestCodec()
			c.IdempotencyOverrides = test.overrides
			if err := c.annotateModel(model); err != nil {
				t.Fatal(err)
			}
			got, ok := method.Codec().(*methodAnnotations)
			if !ok {
				t.Fatalf("expected *methodAnnotations, got %T", method.Codec())
			}
			if diff := cmp.Diff(test.want, got, cmpopts.IgnoreFields(methodAnnotations{}, "Service")); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
