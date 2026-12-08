// Copyright 2024 Google LLC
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

package parser

import (
	"fmt"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
	ann "google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func protobufMethodSignatures(m *descriptorpb.MethodDescriptorProto) ([]*api.MethodSignature, error) {
	var signatures []*api.MethodSignature

	extensionId := ann.E_MethodSignature
	if !proto.HasExtension(m.GetOptions(), extensionId) {
		return signatures, nil
	}
	ext, ok := proto.GetExtension(m.GetOptions(), extensionId).([]string)
	if !ok {
		return nil, fmt.Errorf("invalid signature type for %v", m.Name)
	}
	for _, signature := range ext {
		if signature == "" {
			continue
		}
		// TODO(https://github.com/googleapis/librarian/issues/6460) - support sub-message fields.
		if strings.ContainsRune(signature, '.') {
			continue
		}
		var names []string
		for name := range strings.SplitSeq(signature, ",") {
			names = append(names, strings.TrimSpace(name))
		}
		signatures = append(signatures, api.NewMethodSignatureBuilder().WithNames(names...).Build())
	}
	return signatures, nil
}

func protobufRawMethodSignatures(m *descriptorpb.MethodDescriptorProto) ([]string, error) {
	extensionID := ann.E_MethodSignature
	if !proto.HasExtension(m.GetOptions(), extensionID) {
		return nil, nil
	}
	ext, ok := proto.GetExtension(m.GetOptions(), extensionID).([]string)
	if !ok {
		return nil, fmt.Errorf("invalid signature type for %q", m.GetName())
	}
	return slices.Clone(ext), nil
}
