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

package proto

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestPartitionModel_CommonGroupingAndImports(t *testing.T) {
	// Schema graph:
	// - Address (used by addresses) -> depends on SharedMeta
	// - Network (used by networks) -> depends on SharedMeta
	// - Subnetwork (used by subnetworks) -> depends on inline Details -> Status (uses Any)
	// - SharedMeta (used by addresses and networks)
	// - Status (used by subnetworks) -> has repeated google.protobuf.Any and Timestamp (no import)
	// - Unreferenced -> not used by any service; still gets its own common file.
	// - RecursiveNode -> self-referential cycle (used by networks)
	// - MapHolder -> map<string, Value> and map<string, SharedMeta> (used by addresses)
	sharedMeta := api.NewTestMessage("SharedMeta").WithFields(
		api.NewTestField("label").WithType(api.TypezString).WithOptional(),
	)
	statusMsg := api.NewTestMessage("Status").WithFields(
		api.NewTestField("details").WithType(api.TypezMessage).WithTypezID(api.WktAnyID).WithRepeated(),
		api.NewTestField("createdAt").WithType(api.TypezMessage).WithTypezID(api.WktTimestampID).WithOptional(),
	)
	inlineDetails := api.NewTestMessage("details").WithFields(
		api.NewTestField("status").WithMessageType(statusMsg).WithOptional(),
	)
	subnetwork := api.NewTestMessage("Subnetwork").
		WithMessages(inlineDetails).
		WithFields(
			api.NewTestField("details").WithMessageType(inlineDetails).WithOptional(),
		)
	address := api.NewTestMessage("Address").WithFields(
		api.NewTestField("meta").WithMessageType(sharedMeta).WithOptional(),
	)
	recursiveNode := api.NewTestMessage("RecursiveNode")
	recursiveNode.WithFields(
		api.NewTestField("next").WithMessageType(recursiveNode).WithOptional(),
	)
	network := api.NewTestMessage("Network").WithFields(
		api.NewTestField("meta").WithMessageType(sharedMeta).WithOptional(),
		api.NewTestField("node").WithMessageType(recursiveNode).WithOptional(),
	)
	valueMap := api.NewTestMapWithFields(
		"$map<string, .google.protobuf.Value>",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithType(api.TypezMessage).WithTypezID(api.WktValueID),
	)
	metaMap := api.NewTestMapWithFields(
		"$map<string, .test.SharedMeta>",
		api.NewTestField("key").WithType(api.TypezString),
		api.NewTestField("value").WithMessageType(sharedMeta),
	)
	mapHolder := api.NewTestMessage("MapHolder").WithFields(
		api.NewTestField("attrs").WithMapType(valueMap),
		api.NewTestField("metas").WithMapType(metaMap),
	)
	unreferenced := api.NewTestMessage("Unreferenced").WithFields(
		api.NewTestField("id").WithType(api.TypezString).WithOptional(),
	)

	// Synthetic placeholder & request messages must be excluded from common files.
	placeholder := api.NewTestMessage("addresses").WithServicePlaceholder()
	getAddrReq := api.NewTestMessage("getRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)
	insertAddrReq := api.NewTestMessage("insertRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
		api.NewTestField("body").WithMessageType(mapHolder).WithOptional(),
	)
	getNetReq := api.NewTestMessage("getNetRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)
	getSubReq := api.NewTestMessage("getSubRequest").WithSyntheticRequest().WithFields(
		api.NewTestField("project").WithType(api.TypezString),
	)

	addrSvc := api.NewTestService("addresses").WithMethods(
		api.NewTestMethod("get").WithInput(getAddrReq).WithOutput(address),
		api.NewTestMethod("insert").WithInput(insertAddrReq).WithBodyFieldPath("body").WithOutput(address),
	)
	netSvc := api.NewTestService("networks").WithMethods(
		api.NewTestMethod("get").WithInput(getNetReq).WithOutput(network),
	)
	subSvc := api.NewTestService("subnetworks").WithMethods(
		api.NewTestMethod("get").WithInput(getSubReq).WithOutput(subnetwork),
	)

	model := api.NewTestAPI(
		[]*api.Message{
			unreferenced,
			statusMsg,
			subnetwork,
			sharedMeta,
			recursiveNode,
			network,
			mapHolder,
			address,
			placeholder,
			getAddrReq,
			insertAddrReq,
			getNetReq,
			getSubReq,
		},
		nil,
		[]*api.Service{addrSvc, netSvc, subSvc},
	).WithName("compute").WithVersion("v1")

	part := partitionModel(model)

	// Top-level schema messages in ASCII order:
	// 1. Address       -> key "addresses"           -> common_000.proto
	// 2. MapHolder     -> key "addresses"           -> common_000.proto
	// 3. Network       -> key "networks"            -> common_001.proto
	// 4. RecursiveNode -> key "networks"            -> common_001.proto
	// 5. SharedMeta    -> key "addresses:networks"  -> common_002.proto
	// 6. Status        -> key "subnetworks"         -> common_003.proto
	// 7. Subnetwork    -> key "subnetworks"         -> common_003.proto
	// 8. Unreferenced  -> key ""                    -> common_004.proto
	type wantCommon struct {
		relPath     string
		resourceKey string
		messages    []string
		imports     []string
	}
	wantCommons := []wantCommon{
		{
			relPath:     "google/cloud/compute/v1/internal/common_000.proto",
			resourceKey: "addresses",
			messages:    []string{"Address", "MapHolder"},
			imports: []string{
				"google/cloud/compute/v1/internal/common_002.proto",
				"google/protobuf/struct.proto",
			},
		},
		{
			relPath:     "google/cloud/compute/v1/internal/common_001.proto",
			resourceKey: "networks",
			messages:    []string{"Network", "RecursiveNode"},
			imports: []string{
				"google/cloud/compute/v1/internal/common_002.proto",
			},
		},
		{
			relPath:     "google/cloud/compute/v1/internal/common_002.proto",
			resourceKey: "addresses:networks",
			messages:    []string{"SharedMeta"},
			imports:     nil,
		},
		{
			relPath:     "google/cloud/compute/v1/internal/common_003.proto",
			resourceKey: "subnetworks",
			messages:    []string{"Status", "Subnetwork"},
			imports: []string{
				"google/protobuf/any.proto",
			},
		},
		{
			relPath:     "google/cloud/compute/v1/internal/common_004.proto",
			resourceKey: "",
			messages:    []string{"Unreferenced"},
			imports:     nil,
		},
	}

	var gotCommons []wantCommon
	for _, cf := range part.commonFiles {
		var names []string
		for _, m := range cf.messages {
			names = append(names, m.Name())
		}
		gotCommons = append(gotCommons, wantCommon{
			relPath:     cf.relPath,
			resourceKey: cf.resourceKey,
			messages:    names,
			imports:     cf.imports,
		})
	}
	if diff := cmp.Diff(wantCommons, gotCommons, cmp.AllowUnexported(wantCommon{})); diff != "" {
		t.Fatalf("commonFiles mismatch (-want +got):\n%s", diff)
	}

	// Verify export header substring matching: "networks" MUST match both
	// "networks" (common_001), "addresses:networks" (common_002), AND
	// "subnetworks" (common_003)!
	gotExports := make(map[string][]string)
	for _, sf := range part.serviceFiles {
		gotExports[sf.service.Name()] = sf.exportIncludes
	}
	wantExports := map[string][]string{
		"addresses": {
			"google/cloud/compute/v1/internal/common_000.pb.h",
			"google/cloud/compute/v1/internal/common_002.pb.h",
		},
		"networks": {
			"google/cloud/compute/v1/internal/common_001.pb.h",
			"google/cloud/compute/v1/internal/common_002.pb.h",
			"google/cloud/compute/v1/internal/common_003.pb.h",
		},
		"subnetworks": {
			"google/cloud/compute/v1/internal/common_003.pb.h",
		},
	}
	if diff := cmp.Diff(wantExports, gotExports); diff != "" {
		t.Errorf("exportIncludes mismatch (-want +got):\n%s", diff)
	}
}

func TestPartitionModel_ServiceImports(t *testing.T) {
	operation := api.NewTestMessage("Operation").WithFields(
		api.NewTestField("name").WithType(api.TypezString).WithOptional(),
	)
	item := api.NewTestMessage("Item").WithFields(
		api.NewTestField("id").WithType(api.TypezString).WithOptional(),
	)

	// Service 1: method with empty request (!hasParameters) -> imports empty.proto.
	emptyReq := api.NewTestMessage("emptyReq").WithSyntheticRequest()
	emptyReqSvc := api.NewTestService("emptyReqSvc").WithMethods(
		api.NewTestMethod("ping").WithInput(emptyReq).WithOutput(item),
	)

	// Service 2: method with empty response -> imports empty.proto.
	deleteReq := api.NewTestMessage("deleteReq").WithSyntheticRequest().WithFields(
		api.NewTestField("id").WithType(api.TypezString),
	)
	emptyRespSvc := api.NewTestService("emptyRespSvc").WithMethods(
		api.NewTestMethod("delete").WithInput(deleteReq).ReturnEmpty(),
	)

	// Service 3: operation service (returns Operation) -> STILL imports extended_operations.proto.
	getOpReq := api.NewTestMessage("getOpReq").WithSyntheticRequest().WithFields(
		api.NewTestField("operation").WithType(api.TypezString),
	)
	opSvc := api.NewTestService("globalOperations").WithMethods(
		api.NewTestMethod("get").WithInput(getOpReq).WithOutput(operation),
	)

	model := api.NewTestAPI(
		[]*api.Message{operation, item, emptyReq, deleteReq, getOpReq},
		nil,
		[]*api.Service{emptyReqSvc, emptyRespSvc, opSvc},
	).WithName("compute").WithVersion("v1")

	part := partitionModel(model)
	gotImports := make(map[string][]string)
	for _, sf := range part.serviceFiles {
		gotImports[sf.service.Name()] = sf.imports
	}

	wantImports := map[string][]string{
		"emptyReqSvc": {
			"google/api/annotations.proto",
			"google/api/client.proto",
			"google/api/field_behavior.proto",
			"google/cloud/compute/v1/internal/common_000.proto",
			"google/protobuf/empty.proto",
		},
		"emptyRespSvc": {
			"google/api/annotations.proto",
			"google/api/client.proto",
			"google/api/field_behavior.proto",
			"google/protobuf/empty.proto",
		},
		"globalOperations": {
			"google/api/annotations.proto",
			"google/api/client.proto",
			"google/api/field_behavior.proto",
			"google/cloud/compute/v1/internal/common_001.proto",
			"google/cloud/extended_operations.proto",
		},
	}
	if diff := cmp.Diff(wantImports, gotImports); diff != "" {
		t.Errorf("service imports mismatch (-want +got):\n%s", diff)
	}
}

func TestMethodHasParameters(t *testing.T) {
	bodyMsg := api.NewTestMessage("Body")
	for _, test := range []struct {
		name   string
		method *api.Method
		want   bool
	}{
		{
			name:   "nil input",
			method: api.NewTestMethod("ping"),
			want:   false,
		},
		{
			name: "zero fields",
			method: api.NewTestMethod("ping").
				WithInput(api.NewTestMessage("pingReq").WithSyntheticRequest()),
			want: false,
		},
		{
			name: "body field only is not a parameter",
			method: api.NewTestMethod("insert").
				WithInput(api.NewTestMessage("insertReq").WithSyntheticRequest().WithFields(
					api.NewTestField("body").WithMessageType(bodyMsg).WithOptional(),
				)).
				WithBodyFieldPath("body"),
			want: false,
		},
		{
			name: "parameter and body field",
			method: api.NewTestMethod("insert").
				WithInput(api.NewTestMessage("insertReq").WithSyntheticRequest().WithFields(
					api.NewTestField("project").WithType(api.TypezString),
					api.NewTestField("body").WithMessageType(bodyMsg).WithOptional(),
				)).
				WithBodyFieldPath("body"),
			want: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := methodHasParameters(nil, test.method); got != test.want {
				t.Errorf("methodHasParameters() = %v, want %v", got, test.want)
			}
		})
	}
}
