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
	"path"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func (s *serviceAnnotations) HeaderPrefix() string {
	if s == nil || s.codec == nil {
		return ""
	}
	return path.Join(s.codec.ProductPath, s.FilePrefix())
}

func (s *serviceAnnotations) InternalHeaderPrefix() string {
	if s == nil || s.codec == nil {
		return ""
	}
	return path.Join(s.codec.ProductPath, "internal", s.FilePrefix())
}

func (s *serviceAnnotations) MockHeaderPrefix() string {
	if s == nil || s.codec == nil {
		return ""
	}
	return path.Join(s.codec.ProductPath, "mocks", "mock_"+s.FilePrefix())
}

func (s *serviceAnnotations) OperationContextHeaderPath() string {
	if s == nil || s.codec == nil {
		return ""
	}
	return path.Join(s.codec.ProductPath, "internal/operation_context.h")
}

func (s *serviceAnnotations) ProtoHeaderPath() string {
	return protoFileToHeaderPath(s.ProtoFileName, false)
}

func (s *serviceAnnotations) ProtoGrpcHeaderPath() string {
	return protoFileToHeaderPath(s.ProtoFileName, true)
}

func (s *serviceAnnotations) ProtoHeaderPathByTransport() string {
	if s.GenerateGrpcTransport() {
		return s.ProtoGrpcHeaderPath()
	}
	return s.ProtoHeaderPath()
}

func (s *serviceAnnotations) AdditionalProtoHeaders() []string {
	if s == nil || s.codec == nil || len(s.codec.AdditionalProtoFiles) == 0 {
		return nil
	}
	var out []string
	for _, f := range s.codec.AdditionalProtoFiles {
		if hdr := protoFileToHeaderPath(f, false); hdr != "" {
			out = append(out, hdr)
		}
	}
	slices.Sort(out)
	return out
}

func (s *serviceAnnotations) MixinProtoHeaders() []string {
	return mixinHeaderPaths(s.mixinMethods, false)
}

func (s *serviceAnnotations) MixinGrpcHeaders() []string {
	return mixinHeaderPaths(s.mixinMethods, true)
}

func (s *serviceAnnotations) MixinHeadersByTransport() []string {
	return mixinHeaderPaths(s.mixinMethods, s.GenerateGrpcTransport())
}

func (s *serviceAnnotations) IdempotencyPolicyProtoHeaders() []string {
	headers := append([]string{}, s.MixinHeadersByTransport()...)
	if hdr := s.ProtoHeaderPathByTransport(); hdr != "" {
		headers = append(headers, hdr)
	}
	slices.Sort(headers)
	return headers
}

// MethodSignatureWKTIncludes returns well-known protobuf headers required in
// client headers for active method_signature parameters. It matches
// google-cloud-cpp's IncludePathForWellKnownProtobufType allowlist (only
// google.protobuf.Duration), because other WKTs such as FieldMask are already
// provided transitively by <service>.pb.h and emitting them would change
// existing client headers.
func (s *serviceAnnotations) MethodSignatureWKTIncludes() []string {
	if s == nil {
		return nil
	}
	seen := make(map[string]bool)
	var includes []string
	for _, m := range s.Methods {
		if m == nil || m.InputType() == nil {
			continue
		}
		for _, sig := range m.RawMethodSignatures() {
			for rawParam := range strings.SplitSeq(sig, ",") {
				paramName := strings.TrimSpace(rawParam)
				if paramName == "" {
					continue
				}
				field := findFieldByName(m.InputType(), paramName)
				if field == nil || field.Typez() != api.TypezMessage || field.MessageType() == nil {
					continue
				}
				msg := field.MessageType()
				if protoFullName(msg.ID()) != "google.protobuf.Duration" {
					continue
				}
				hdr := protoFileToHeaderPath(msg.SourceFile(), false)
				if hdr == "" {
					hdr = "google/protobuf/duration.pb.h"
				}
				if !seen[hdr] {
					seen[hdr] = true
					includes = append(includes, hdr)
				}
			}
		}
	}
	slices.Sort(includes)
	return includes
}

func (s *serviceAnnotations) LROIncludeHeader() string {
	if s == nil || s.LongrunningService == nil {
		return ""
	}
	return s.LongrunningService.IncludeHeader
}

func (s *serviceAnnotations) RestStubLROHeader() string {
	hdr := s.LROIncludeHeader()
	if !s.HasLongrunningMethod() || hdr == "" || slices.Contains(s.MixinProtoHeaders(), hdr) {
		return ""
	}
	return hdr
}

func (s *serviceAnnotations) StubNeedsOperationsGrpcHeader() bool {
	return s.HasLongrunningMethod() && !slices.Contains(s.MixinGrpcHeaders(), "google/longrunning/operations.grpc.pb.h")
}

func (s *serviceAnnotations) SourcesIncludes() []string {
	if s == nil || s.codec == nil {
		return nil
	}
	var sources []string
	for _, f := range s.codec.serviceFiles(s) {
		if strings.HasSuffix(f.OutputPath, ".cc") &&
			!strings.HasPrefix(f.OutputPath, "samples/") &&
			!strings.HasSuffix(f.OutputPath, "_sources.cc") {
			sources = append(sources, path.Join(s.codec.ProductPath, f.OutputPath))
		}
	}
	if s.GenerateGrpcTransport() && s.OmitStreamingUpdater() {
		sources = append(sources, path.Join(s.codec.ProductPath, "internal", s.FilePrefix()+"_streaming.cc"))
	}
	slices.Sort(sources)
	return sources
}

func (s *serviceAnnotations) UsesDeprecatedSignatureField() bool {
	if s == nil {
		return false
	}
	check := func(m *api.Method) bool {
		if m == nil {
			return false
		}
		mAnn, ok := m.Codec().(*methodAnnotations)
		return ok && mAnn.UsesDeprecatedSignatureField
	}
	return slices.ContainsFunc(s.Methods, check) || slices.ContainsFunc(s.AsyncMethods, check)
}

func (s *serviceAnnotations) HasMergeOptionsHeader() bool {
	return s != nil && s.codec != nil && s.codec.MergeOptionsHeader != ""
}

func (s *serviceAnnotations) HasIAM() bool {
	return s != nil && s.IAMConcurrency != nil
}

func (s *serviceAnnotations) HasMessageWithMapField() bool {
	if s == nil {
		return false
	}
	return slices.ContainsFunc(s.Methods, func(m *api.Method) bool {
		return m != nil && (messageHasMapField(m.InputType()) || messageHasMapField(m.OutputType()))
	})
}

func messageHasMapField(msg *api.Message) bool {
	return msg != nil && slices.ContainsFunc(msg.Fields(), func(f *api.Field) bool {
		return f.Map()
	})
}

func (s *serviceAnnotations) HasPaginatedMethod() bool {
	if s == nil {
		return false
	}
	var overrides []*config.CppPaginationOverride
	if s.codec != nil {
		overrides = s.codec.PaginationOverrides
	}
	return slices.ContainsFunc(s.Methods, func(m *api.Method) bool {
		if m == nil {
			return false
		}
		if mAnn, ok := m.Codec().(*methodAnnotations); ok {
			return mAnn.IsPaginated()
		}
		return isPaginated(m, overrides)
	})
}

func (s *serviceAnnotations) HasAsyncMethod() bool {
	return s != nil && (len(s.AsyncMethods) > 0 || s.HasLongrunningMethod())
}

func (s *serviceAnnotations) HasExplicitAsyncMethods() bool {
	return s != nil && len(s.AsyncMethods) > 0
}

func (s *serviceAnnotations) HasStreamingReadMethod() bool {
	return s != nil && slices.ContainsFunc(s.Methods, isStreamingRead)
}

func (s *serviceAnnotations) HasStreamingWriteMethod() bool {
	return s != nil && slices.ContainsFunc(s.Methods, isStreamingWrite)
}

func (s *serviceAnnotations) HasBidirStreamingMethod() bool {
	return s != nil && slices.ContainsFunc(s.Methods, isBidirStreaming)
}

func (s *serviceAnnotations) HasAsyncStreamingReadMethod() bool {
	return s != nil && slices.ContainsFunc(s.AsyncMethods, isStreamingRead)
}

func (s *serviceAnnotations) HasAsyncStreamingWriteMethod() bool {
	return s != nil && slices.ContainsFunc(s.AsyncMethods, isStreamingWrite)
}

func (s *serviceAnnotations) HasStreamingReadOrPaginatedMethod() bool {
	return s.HasStreamingReadMethod() || s.HasPaginatedMethod()
}

func (s *serviceAnnotations) HasAsyncOrBidirMethod() bool {
	return s.HasAsyncMethod() || s.HasBidirStreamingMethod()
}

func (s *serviceAnnotations) HasExplicitRoutingMethod() bool {
	return s != nil && slices.ContainsFunc(s.Methods, func(m *api.Method) bool {
		return m != nil && len(m.RawRoutingParameters()) > 0
	})
}

func (s *serviceAnnotations) HasGrpcLocationParam() bool {
	return s.GenerateGrpcTransport() && s.HasLocationEndpointParam()
}

func (s *serviceAnnotations) HasHTTPLongrunningMethod() bool {
	return s != nil && s.LongrunningService != nil && s.LongrunningService.IsHTTP
}
