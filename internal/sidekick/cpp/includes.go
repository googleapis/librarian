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

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type includeSet struct {
	Local  []string
	System []string
}

type includeEntry struct {
	Path     string
	IsSystem bool
}

type serviceIncludes struct {
	ClientHeaderIncludes             includeSet
	ClientCcIncludes                 []includeEntry
	SamplesIncludes                  includeSet
	SourcesIncludes                  []string
	OptionsIncludes                  includeSet
	OptionDefaultsHeaderIncludes     includeSet
	OptionDefaultsCcIncludes         includeSet
	RetryTraitsIncludes              includeSet
	IdempotencyPolicyHeaderIncludes  includeSet
	IdempotencyPolicyCcIncludes      includeSet
	ConnectionHeaderIncludes         includeSet
	ConnectionCcIncludes             includeSet
	ConnectionImplHeaderIncludes     includeSet
	ConnectionImplCcIncludes         includeSet
	TracingConnectionHeaderIncludes  includeSet
	TracingConnectionCcIncludes      includeSet
	MockConnectionHeaderIncludes     includeSet
	StubHeaderIncludes               includeSet
	StubCcIncludes                   includeSet
	StubFactoryHeaderIncludes        includeSet
	StubFactoryCcIncludes            includeSet
	AuthHeaderIncludes               includeSet
	AuthCcIncludes                   includeSet
	LoggingHeaderIncludes            includeSet
	LoggingCcIncludes                includeSet
	MetadataHeaderIncludes           includeSet
	MetadataCcIncludes               includeSet
	TracingStubHeaderIncludes        includeSet
	TracingStubCcIncludes            includeSet
	RoundRobinHeaderIncludes         includeSet
	RoundRobinCcIncludes             includeSet
	RestConnectionHeaderIncludes     includeSet
	RestConnectionCcIncludes         includeSet
	RestConnectionImplHeaderIncludes includeSet
	RestConnectionImplCcIncludes     includeSet
	RestLoggingHeaderIncludes        includeSet
	RestLoggingCcIncludes            includeSet
	RestMetadataHeaderIncludes       includeSet
	RestMetadataCcIncludes           includeSet
	RestStubFactoryHeaderIncludes    includeSet
	RestStubFactoryCcIncludes        includeSet
	RestStubHeaderIncludes           includeSet
	RestStubCcIncludes               includeSet
}

type serviceIncludeInput struct {
	codec                  *codec
	prefix                 string
	protoFile              string
	methods                []*api.Method
	mixinMethods           []*api.Method
	asyncMethods           []*api.Method
	lroIncludeHeader       string
	hasLocationParam       bool
	hasLongrunning         bool
	hasGRPCLongrunning     bool
	hasPaginated           bool
	hasRequestID           bool
	hasAsync               bool
	hasStreamingRead       bool
	hasStreamingWrite      bool
	hasBidirStreaming      bool
	hasAsyncStreamingRead  bool
	hasAsyncStreamingWrite bool
	hasExplicitRouting     bool
	hasIAM                 bool
}

type serviceHeaderPaths struct {
	client             string
	connection         string
	restConnection     string
	connectionImpl     string
	restConnectionImpl string
	tracingConnection  string
	idempotency        string
	optionDefaults     string
	options            string
	retryTraits        string
	stub               string
	stubFactory        string
	auth               string
	logging            string
	metadata           string
	tracingStub        string
	roundRobin         string
	restStub           string
	restStubFactory    string
	restLogging        string
	restMetadata       string
	proto              string
	protoGrpc          string
	operationContext   string
}

func computeServiceHeaderPaths(productPath, prefix, protoFile string) serviceHeaderPaths {
	full := func(relPath string) string {
		return path.Join(productPath, relPath)
	}
	return serviceHeaderPaths{
		client:             full(prefix + "_client.h"),
		connection:         full(prefix + "_connection.h"),
		restConnection:     full(prefix + "_rest_connection.h"),
		connectionImpl:     full(path.Join("internal", prefix+"_connection_impl.h")),
		restConnectionImpl: full(path.Join("internal", prefix+"_rest_connection_impl.h")),
		tracingConnection:  full(path.Join("internal", prefix+"_tracing_connection.h")),
		idempotency:        full(prefix + "_connection_idempotency_policy.h"),
		optionDefaults:     full(path.Join("internal", prefix+"_option_defaults.h")),
		options:            full(prefix + "_options.h"),
		retryTraits:        full(path.Join("internal", prefix+"_retry_traits.h")),
		stub:               full(path.Join("internal", prefix+"_stub.h")),
		stubFactory:        full(path.Join("internal", prefix+"_stub_factory.h")),
		auth:               full(path.Join("internal", prefix+"_auth_decorator.h")),
		logging:            full(path.Join("internal", prefix+"_logging_decorator.h")),
		metadata:           full(path.Join("internal", prefix+"_metadata_decorator.h")),
		tracingStub:        full(path.Join("internal", prefix+"_tracing_stub.h")),
		roundRobin:         full(path.Join("internal", prefix+"_round_robin_decorator.h")),
		restStub:           full(path.Join("internal", prefix+"_rest_stub.h")),
		restStubFactory:    full(path.Join("internal", prefix+"_rest_stub_factory.h")),
		restLogging:        full(path.Join("internal", prefix+"_rest_logging_decorator.h")),
		restMetadata:       full(path.Join("internal", prefix+"_rest_metadata_decorator.h")),
		proto:              protoFileToHeaderPath(protoFile, false),
		protoGrpc:          protoFileToHeaderPath(protoFile, true),
		operationContext:   full("internal/operation_context.h"),
	}
}

func buildServiceIncludes(in serviceIncludeInput) serviceIncludes {
	c := in.codec
	p := computeServiceHeaderPaths(c.ProductPath, in.prefix, in.protoFile)
	additionalPbHeaders := make([]string, 0, len(c.AdditionalProtoFiles))
	for _, f := range c.AdditionalProtoFiles {
		if hdr := protoFileToHeaderPath(f, false); hdr != "" {
			additionalPbHeaders = append(additionalPbHeaders, hdr)
		}
	}

	var out serviceIncludes
	out = withClientAndConnectionIncludes(out, in, p, additionalPbHeaders)
	out = withGrpcStubIncludes(out, in, p, additionalPbHeaders)
	out = withRestIncludes(out, in, p, additionalPbHeaders)
	return out
}

func withClientAndConnectionIncludes(
	out serviceIncludes,
	in serviceIncludeInput,
	p serviceHeaderPaths,
	additionalPbHeaders []string,
) serviceIncludes {
	c := in.codec
	clientConnHeader := p.restConnection
	if c.GenerateGrpcTransport {
		clientConnHeader = p.connection
	}
	out.ClientHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				clientConnHeader,
				ifStr(in.hasLongrunning, "google/cloud/no_await_tag.h"),
				ifStr(c.Experimental, "google/cloud/experimental_tag.h"),
				"google/cloud/future.h",
				"google/cloud/options.h",
				"google/cloud/polling_policy.h",
				ifStr(in.hasIAM, "google/cloud/internal/make_status.h"),
				"google/cloud/status_or.h",
				"google/cloud/version.h",
			},
			[]string{ifStr(in.hasIAM, "google/cloud/iam_updater.h")},
			methodSignatureWKTIncludes(in.methods),
			[]string{ifStr(in.hasGRPCLongrunning, "google/longrunning/operations.grpc.pb.h")},
		),
		System: sortedHeaderIncludes([]string{
			ifStr(hasMessageWithMapField(in.methods), "map"),
			"memory",
			"string",
		}),
	}
	out.SamplesIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{
			p.client,
			p.options,
			p.idempotency,
			"google/cloud/common_options.h",
			"google/cloud/credentials.h",
			"google/cloud/universe_domain.h",
			ifStr(in.hasLongrunning, "google/cloud/polling_policy.h"),
			"google/cloud/internal/getenv.h",
			"google/cloud/testing_util/example_driver.h",
			ifStr(c.Experimental, "google/cloud/experimental_tag.h"),
		}),
		System: []string{"fstream", "iostream", "string", "vector"},
	}
	out.SourcesIncludes = buildSourcesIncludes(c, in.prefix)

	out.OptionsIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{
			p.connection,
			p.idempotency,
			"google/cloud/backoff_policy.h",
			"google/cloud/options.h",
			"google/cloud/version.h",
		}),
		System: []string{"memory"},
	}

	var optionDefaultsHeaderSys []string
	if in.hasLocationParam {
		optionDefaultsHeaderSys = []string{"string"}
	}
	out.OptionDefaultsHeaderIncludes = includeSet{
		Local:  sortedHeaderIncludes([]string{"google/cloud/options.h", "google/cloud/version.h"}),
		System: optionDefaultsHeaderSys,
	}

	optionDefaultsCcGroups := [][]string{{
		p.connection,
		p.options,
		"google/cloud/internal/populate_common_options.h",
		"google/cloud/internal/populate_grpc_options.h",
	}}
	if in.hasLocationParam {
		optionDefaultsCcGroups = append(optionDefaultsCcGroups, []string{"absl/strings/str_cat.h"})
	}
	if c.DisableOpenTelemetryTracing {
		optionDefaultsCcGroups = append(optionDefaultsCcGroups, []string{"google/cloud/opentelemetry_options.h"})
	}
	out.OptionDefaultsCcIncludes = includeSet{
		Local:  sortedCcIncludes(p.optionDefaults, optionDefaultsCcGroups...),
		System: sortedHeaderIncludes([]string{"memory", "utility"}),
	}

	out.RetryTraitsIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{"google/cloud/status.h", "google/cloud/version.h"}),
	}

	pbIncludeByTransport := p.proto
	if c.GenerateGrpcTransport {
		pbIncludeByTransport = p.protoGrpc
	}
	idempotencyProtoHeaders := append(mixinHeaderPaths(in.mixinMethods, c.GenerateGrpcTransport), pbIncludeByTransport)
	out.IdempotencyPolicyHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{"google/cloud/idempotency.h", "google/cloud/version.h"},
			idempotencyProtoHeaders,
		),
		System: []string{"memory"},
	}
	out.IdempotencyPolicyCcIncludes = includeSet{
		Local:  sortedCcIncludes(p.idempotency),
		System: []string{"memory"},
	}

	connectionHeaderSys := []string{"memory"}
	if c.GenerateGrpcTransport && in.hasLocationParam {
		connectionHeaderSys = []string{"memory", "string"}
	}
	out.ConnectionHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.idempotency,
				p.retryTraits,
				ifStr(in.hasLongrunning, "google/cloud/no_await_tag.h"),
				ifStr(c.Experimental, "google/cloud/experimental_tag.h"),
				"google/cloud/backoff_policy.h",
				ifStr(in.hasAsync, "google/cloud/future.h"),
				"google/cloud/internal/retry_policy_impl.h",
				"google/cloud/options.h",
				ifStr(in.hasLongrunning, "google/cloud/polling_policy.h"),
				"google/cloud/status_or.h",
				ifStr(in.hasStreamingRead || in.hasPaginated, "google/cloud/stream_range.h"),
				ifStr(in.hasBidirStreaming, "google/cloud/internal/async_read_write_stream_impl.h"),
				"google/cloud/version.h",
			},
			additionalPbHeaders,
			[]string{p.proto},
			[]string{ifStr(in.hasGRPCLongrunning, "google/longrunning/operations.grpc.pb.h")},
		),
		System: connectionHeaderSys,
	}
	out.ConnectionCcIncludes = includeSet{
		Local: sortedCcIncludes(p.connection, []string{
			p.options,
			ifStr(c.GenerateGrpcTransport, p.connectionImpl),
			p.optionDefaults,
			p.tracingConnection,
			ifStr(c.GenerateGrpcTransport, p.stubFactory),
			"google/cloud/background_threads.h",
			"google/cloud/common_options.h",
			"google/cloud/credentials.h",
			"google/cloud/grpc_options.h",
			"google/cloud/internal/unified_grpc_credentials.h",
			ifStr(in.hasStreamingRead, "google/cloud/internal/make_stream_range.h"),
			ifStr(in.hasPaginated, "google/cloud/internal/pagination_range.h"),
		}),
		System: []string{"memory", "utility"},
	}

	lroGrpcHeaderGroup := []string{ifStr(in.hasLongrunning, "google/longrunning/operations.grpc.pb.h")}
	out.ConnectionImplHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.idempotency,
				p.options,
				p.stub,
				p.connection,
				p.retryTraits,
				ifStr(in.hasBidirStreaming, "google/cloud/async_streaming_read_write_rpc.h"),
				"google/cloud/background_threads.h",
				"google/cloud/backoff_policy.h",
				ifStr(in.hasLongrunning, "google/cloud/future.h"),
				ifStr(in.hasRequestID, "google/cloud/internal/invocation_id_generator.h"),
				"google/cloud/options.h",
				ifStr(in.hasLongrunning, "google/cloud/polling_policy.h"),
				"google/cloud/status_or.h",
				ifStr(in.hasStreamingRead || in.hasPaginated, "google/cloud/stream_range.h"),
				"google/cloud/version.h",
			},
			lroGrpcHeaderGroup,
		),
		System: []string{"memory"},
	}
	out.ConnectionImplCcIncludes = includeSet{
		Local: sortedCcIncludes(p.connectionImpl, []string{
			p.optionDefaults,
			"google/cloud/background_threads.h",
			"google/cloud/common_options.h",
			"google/cloud/grpc_options.h",
			ifStr(in.hasPaginated, "google/cloud/internal/pagination_range.h"),
			ifStr(in.hasLongrunning, "google/cloud/internal/async_long_running_operation.h"),
			ifStr(len(in.asyncMethods) > 0, "google/cloud/internal/async_retry_loop.h"),
			ifStr(in.hasStreamingRead, "google/cloud/internal/resumable_streaming_read_rpc.h"),
			"google/cloud/internal/retry_loop.h",
			ifStr(in.hasStreamingRead, "google/cloud/internal/streaming_read_rpc_logging.h"),
		}),
		System: []string{"memory", "utility"},
	}
	out.TracingConnectionHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{
			p.connection,
			"google/cloud/version.h",
		}),
		System: []string{"memory"},
	}
	out.TracingConnectionCcIncludes = includeSet{
		Local: sortedCcIncludes(p.tracingConnection, []string{
			"google/cloud/internal/opentelemetry.h",
			ifStr(in.hasPaginated || in.hasStreamingRead, "google/cloud/internal/traced_stream_range.h"),
		}),
		System: []string{"memory", "utility"},
	}
	out.MockConnectionHeaderIncludes = includeSet{
		Local:  []string{p.connection},
		System: []string{"gmock/gmock.h"},
	}
	return out
}

func withGrpcStubIncludes(
	out serviceIncludes,
	in serviceIncludeInput,
	p serviceHeaderPaths,
	additionalPbHeaders []string,
) serviceIncludes {
	c := in.codec
	mixinGrpcHeaders := mixinHeaderPaths(in.mixinMethods, true)
	stubProtoGroup := []string{p.protoGrpc}
	if in.hasLongrunning && !slices.Contains(mixinGrpcHeaders, "google/longrunning/operations.grpc.pb.h") {
		stubProtoGroup = append(stubProtoGroup, "google/longrunning/operations.grpc.pb.h")
	}
	var stubOpCtxGroup []string
	if c.ExperimentalOperationContext {
		stubOpCtxGroup = []string{p.operationContext}
	}
	out.StubHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				ifStr(in.hasBidirStreaming, "google/cloud/async_streaming_read_write_rpc.h"),
				ifStr(in.hasAsync || in.hasBidirStreaming, "google/cloud/completion_queue.h"),
				ifStr(in.hasAsync, "google/cloud/future.h"),
				ifStr(in.hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc.h"),
				ifStr(in.hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc.h"),
				ifStr(in.hasStreamingRead, "google/cloud/internal/streaming_read_rpc.h"),
				ifStr(in.hasStreamingWrite, "google/cloud/internal/streaming_write_rpc.h"),
				"google/cloud/options.h",
				"google/cloud/status_or.h",
				"google/cloud/version.h",
			},
			additionalPbHeaders,
			mixinGrpcHeaders,
			stubProtoGroup,
			stubOpCtxGroup,
		),
		System: []string{"memory", "utility"},
	}

	stubCcLocal := sortedCcIncludes(p.stub, []string{
		ifStr(in.hasBidirStreaming, "google/cloud/internal/async_read_write_stream_impl.h"),
		ifStr(in.hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_impl.h"),
		ifStr(in.hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_impl.h"),
		ifStr(in.hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_impl.h"),
		"google/cloud/grpc_error_delegate.h",
		"google/cloud/status_or.h",
	})
	stubCcLocal = append(stubCcLocal, sortedCcIncludes(p.protoGrpc, []string{
		ifStr(in.hasLongrunning, "google/longrunning/operations.grpc.pb.h"),
	})...)
	out.StubCcIncludes = includeSet{
		Local:  stubCcLocal,
		System: []string{"memory", "utility"},
	}

	out.StubFactoryHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{
			p.stub,
			"google/cloud/internal/unified_grpc_credentials.h",
			"google/cloud/options.h",
			"google/cloud/version.h",
		}),
		System: []string{"memory"},
	}

	stubFactoryProtoHeaders := mixinHeaderPathsLIFO(in.mixinMethods, true)
	stubFactoryProtoHeaders = append(stubFactoryProtoHeaders, p.protoGrpc)
	stubFactoryCcLocal := sortedCcIncludes(p.stubFactory, []string{
		p.auth,
		p.logging,
		p.metadata,
		p.stub,
		p.tracingStub,
		"google/cloud/common_options.h",
		"google/cloud/grpc_options.h",
		"google/cloud/internal/algorithm.h",
		"google/cloud/internal/opentelemetry.h",
		"google/cloud/options.h",
		"google/cloud/log.h",
	})
	if len(stubFactoryProtoHeaders) > 0 {
		stubFactoryCcLocal = append(stubFactoryCcLocal, sortedCcIncludes(stubFactoryProtoHeaders[0], stubFactoryProtoHeaders[1:])...)
	}
	out.StubFactoryCcIncludes = includeSet{
		Local:  stubFactoryCcLocal,
		System: []string{"memory", "utility"},
	}

	lroGrpcHeaderGroup := []string{ifStr(in.hasLongrunning, "google/longrunning/operations.grpc.pb.h")}
	out.AuthHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.stub,
				"google/cloud/internal/unified_grpc_credentials.h",
				"google/cloud/version.h",
			},
			lroGrpcHeaderGroup,
		),
		System: []string{"memory", "set", "string"},
	}
	out.AuthCcIncludes = includeSet{
		Local: sortedCcIncludes(p.auth,
			[]string{
				ifStr(in.hasBidirStreaming, "google/cloud/internal/async_read_write_stream_auth.h"),
				ifStr(in.hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_auth.h"),
				ifStr(in.hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_auth.h"),
				ifStr(in.hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_impl.h"),
			},
			[]string{p.protoGrpc},
		),
		System: []string{"memory", "utility"},
	}
	out.LoggingHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.stub,
				"google/cloud/tracing_options.h",
				"google/cloud/version.h",
			},
			lroGrpcHeaderGroup,
		),
		System: []string{"memory", "set", "string"},
	}
	out.LoggingCcIncludes = includeSet{
		Local: sortedCcIncludes(p.logging,
			[]string{
				"google/cloud/internal/log_wrapper.h",
				ifStr(in.hasStreamingRead, "google/cloud/internal/streaming_read_rpc_logging.h"),
				ifStr(in.hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_logging.h"),
				ifStr(in.hasBidirStreaming, "google/cloud/internal/async_read_write_stream_logging.h"),
				ifStr(in.hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_logging.h"),
				ifStr(in.hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_logging.h"),
				"google/cloud/status_or.h",
			},
			[]string{p.protoGrpc},
		),
		System: []string{"memory", "set", "string", "utility"},
	}
	out.MetadataHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.stub,
				"google/cloud/options.h",
				"google/cloud/version.h",
			},
			lroGrpcHeaderGroup,
		),
		System: []string{"map", "memory", "string"},
	}
	out.MetadataCcIncludes = includeSet{
		Local: sortedCcIncludes(p.metadata,
			[]string{
				"absl/strings/str_cat.h",
				"absl/strings/str_join.h",
				"google/cloud/internal/api_client_header.h",
				"google/cloud/grpc_options.h",
				ifStr(in.hasExplicitRouting, "google/cloud/internal/routing_matcher.h"),
				"google/cloud/status_or.h",
				"google/cloud/internal/url_encode.h",
			},
			[]string{p.protoGrpc},
		),
		System: []string{"memory", "string", "utility", "vector"},
	}

	tracingStubHeaderSys := []string{"memory"}
	tracingStubCcSys := []string{"memory", "utility"}
	if c.ExperimentalOperationContext {
		tracingStubHeaderSys = []string{"functional", "memory"}
		tracingStubCcSys = []string{"functional", "memory", "utility"}
	}
	out.TracingStubHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{
			p.stub,
			ifStr(c.ExperimentalOperationContext, "google/cloud/internal/opentelemetry.h"),
			"google/cloud/internal/trace_propagator.h",
			"google/cloud/options.h",
			"google/cloud/version.h",
		}),
		System: tracingStubHeaderSys,
	}
	out.TracingStubCcIncludes = includeSet{
		Local: sortedCcIncludes(p.tracingStub, []string{
			ifStr(in.hasAsyncStreamingRead, "google/cloud/internal/async_streaming_read_rpc_tracing.h"),
			ifStr(in.hasAsyncStreamingWrite, "google/cloud/internal/async_streaming_write_rpc_tracing.h"),
			ifStr(in.hasBidirStreaming, "google/cloud/internal/async_read_write_stream_tracing.h"),
			ifStr(in.hasStreamingRead, "google/cloud/internal/streaming_read_rpc_tracing.h"),
			ifStr(in.hasStreamingWrite, "google/cloud/internal/streaming_write_rpc_tracing.h"),
			"google/cloud/internal/grpc_opentelemetry.h",
		}),
		System: tracingStubCcSys,
	}
	out.RoundRobinHeaderIncludes = includeSet{
		Local:  sortedHeaderIncludes([]string{p.stub, "google/cloud/version.h"}),
		System: []string{"memory", "mutex", "vector"},
	}
	out.RoundRobinCcIncludes = includeSet{
		Local:  sortedCcIncludes(p.roundRobin),
		System: []string{"memory", "mutex", "vector"},
	}
	return out
}

func withRestIncludes(
	out serviceIncludes,
	in serviceIncludeInput,
	p serviceHeaderPaths,
	additionalPbHeaders []string,
) serviceIncludes {
	restConnectionHeaderSys := []string{"memory"}
	if in.hasLocationParam {
		restConnectionHeaderSys = []string{"memory", "string"}
	}
	mixinPbHeaders := mixinHeaderPaths(in.mixinMethods, false)
	restStubLROHeader := ""
	if in.hasLongrunning && in.lroIncludeHeader != "" && !slices.Contains(mixinPbHeaders, in.lroIncludeHeader) {
		restStubLROHeader = in.lroIncludeHeader
	}
	restConnImplCcLROExtract := ""
	restConnImplCcLROOp := ""
	restConnImplCcLROHelper := ""
	if in.hasLongrunning {
		restConnImplCcLROExtract = "google/cloud/internal/extract_long_running_result.h"
		if in.hasGRPCLongrunning {
			restConnImplCcLROOp = "google/cloud/internal/async_rest_long_running_operation.h"
		} else {
			restConnImplCcLROOp = "google/cloud/internal/async_rest_long_running_operation_custom.h"
			restConnImplCcLROHelper = "google/cloud/internal/rest_lro_helpers.h"
		}
	}
	restStubCcLocal := sortedCcIncludes(p.restStub, []string{
		"google/cloud/common_options.h",
		"google/cloud/internal/rest_stub_helpers.h",
		"google/cloud/status_or.h",
	})
	restStubCcLocal = append(restStubCcLocal, sortedCcIncludes(p.proto, []string{
		ifStr(in.hasLongrunning, in.lroIncludeHeader),
	})...)

	out.RestConnectionHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{
			p.connection,
			"google/cloud/options.h",
			"google/cloud/version.h",
		}),
		System: restConnectionHeaderSys,
	}
	out.RestConnectionCcIncludes = includeSet{
		Local: sortedCcIncludes(p.restConnection, []string{
			p.options,
			p.restConnectionImpl,
			p.optionDefaults,
			p.restStubFactory,
			p.tracingConnection,
			"google/cloud/common_options.h",
			"google/cloud/internal/rest_options.h",
			"google/cloud/credentials.h",
			"google/cloud/internal/rest_background_threads_impl.h",
		}),
		System: []string{"memory", "utility"},
	}
	out.RestConnectionImplHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.idempotency,
				p.options,
				p.restStub,
				p.connection,
				p.retryTraits,
				"google/cloud/backoff_policy.h",
				"google/cloud/background_threads.h",
				"google/cloud/options.h",
				"google/cloud/status_or.h",
				ifStr(in.hasPaginated, "google/cloud/stream_range.h"),
				"google/cloud/version.h",
			},
			[]string{ifStr(in.hasLongrunning, in.lroIncludeHeader)},
		),
		System: []string{"memory"},
	}
	out.RestConnectionImplCcIncludes = includeSet{
		Local: sortedCcIncludes(p.restConnectionImpl, []string{
			p.restStubFactory,
			"google/cloud/common_options.h",
			"google/cloud/credentials.h",
			"google/cloud/rest_options.h",
			ifStr(in.hasPaginated, "google/cloud/internal/pagination_range.h"),
			restConnImplCcLROExtract,
			restConnImplCcLROOp,
			restConnImplCcLROHelper,
			ifStr(len(in.asyncMethods) > 0, "google/cloud/internal/async_rest_retry_loop.h"),
			"google/cloud/internal/rest_retry_loop.h",
		}),
		System: []string{"memory", "utility"},
	}
	out.RestLoggingHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.restStub,
				"google/cloud/internal/rest_context.h",
				"google/cloud/future.h",
				"google/cloud/tracing_options.h",
				"google/cloud/version.h",
			},
			[]string{
				p.proto,
				ifStr(in.hasLongrunning, in.lroIncludeHeader),
			},
		),
		System: []string{"memory", "set", "string"},
	}
	out.RestLoggingCcIncludes = includeSet{
		Local: sortedCcIncludes(p.restLogging, []string{
			"google/cloud/internal/log_wrapper.h",
			"google/cloud/status_or.h",
		}),
		System: []string{"memory", "utility"},
	}
	out.RestMetadataHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				p.restStub,
				"google/cloud/future.h",
				"google/cloud/rest_options.h",
				"google/cloud/version.h",
			},
			[]string{
				p.proto,
				ifStr(in.hasLongrunning, in.lroIncludeHeader),
			},
		),
		System: []string{"memory", "string"},
	}
	out.RestMetadataCcIncludes = includeSet{
		Local: sortedCcIncludes(p.restMetadata, []string{
			"google/cloud/internal/api_client_header.h",
			ifStr(in.hasExplicitRouting, "google/cloud/internal/routing_matcher.h"),
			"google/cloud/status_or.h",
			"absl/strings/str_cat.h",
			"google/cloud/internal/rest_set_metadata.h",
			"absl/strings/str_format.h",
		}),
		System: []string{"memory", "utility"},
	}
	out.RestStubFactoryHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes([]string{
			p.restStub,
			"google/cloud/options.h",
			"google/cloud/version.h",
		}),
		System: []string{"memory"},
	}
	out.RestStubFactoryCcIncludes = includeSet{
		Local: sortedCcIncludes(p.restStubFactory, []string{
			p.restLogging,
			p.restMetadata,
			p.restStub,
			"google/cloud/common_options.h",
			"google/cloud/internal/populate_rest_options.h",
			"google/cloud/rest_options.h",
			"google/cloud/internal/algorithm.h",
			"google/cloud/options.h",
			"google/cloud/log.h",
			"absl/strings/match.h",
		}),
		System: []string{"memory", "utility"},
	}
	out.RestStubHeaderIncludes = includeSet{
		Local: sortedHeaderIncludes(
			[]string{
				"google/cloud/internal/rest_client.h",
				"google/cloud/completion_queue.h",
				"google/cloud/internal/rest_context.h",
				"google/cloud/status_or.h",
				"google/cloud/version.h",
			},
			additionalPbHeaders,
			mixinPbHeaders,
			[]string{
				p.proto,
				restStubLROHeader,
			},
		),
		System: []string{"memory"},
	}
	out.RestStubCcIncludes = includeSet{
		Local:  restStubCcLocal,
		System: []string{"memory", "utility"},
	}
	return out
}

func buildClientCcIncludes(
	usesDeprecatedSigField bool,
	clientHeaderPath string,
	mergeOptionsHeader string,
	hasIAM bool,
	optionsHeaderPath string,
) []includeEntry {
	var out []includeEntry
	if usesDeprecatedSigField {
		out = append(out, includeEntry{Path: "google/cloud/internal/disable_deprecation_warnings.inc"})
	}
	for _, hdr := range sortedCcIncludes(clientHeaderPath, []string{mergeOptionsHeader}) {
		out = append(out, includeEntry{Path: hdr})
	}
	out = append(out, includeEntry{Path: "memory", IsSystem: true})
	if hasIAM {
		out = append(out,
			includeEntry{Path: optionsHeaderPath},
			includeEntry{Path: "thread", IsSystem: true},
		)
	}
	out = append(out, includeEntry{Path: "utility", IsSystem: true})
	return out
}

func buildSourcesIncludes(c *codec, prefix string) []string {
	fullPath := func(relPath string) string {
		return path.Join(c.ProductPath, relPath)
	}
	sources := []string{
		fullPath(prefix + "_client.cc"),
		fullPath(prefix + "_connection.cc"),
		fullPath(prefix + "_connection_idempotency_policy.cc"),
		fullPath(path.Join("internal", prefix+"_option_defaults.cc")),
		fullPath(path.Join("internal", prefix+"_tracing_connection.cc")),
	}
	if c.GenerateRoundRobinDecorator {
		sources = append(sources, fullPath(path.Join("internal", prefix+"_round_robin_decorator.cc")))
	}
	if c.GenerateGrpcTransport {
		sources = append(sources,
			fullPath(path.Join("internal", prefix+"_connection_impl.cc")),
			fullPath(path.Join("internal", prefix+"_stub_factory.cc")),
			fullPath(path.Join("internal", prefix+"_auth_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_logging_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_metadata_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_stub.cc")),
			fullPath(path.Join("internal", prefix+"_tracing_stub.cc")),
		)
		if c.OmitStreamingUpdater {
			sources = append(sources, fullPath(path.Join("internal", prefix+"_streaming.cc")))
		}
	}
	if c.GenerateRestTransport {
		sources = append(sources,
			fullPath(prefix+"_rest_connection.cc"),
			fullPath(path.Join("internal", prefix+"_rest_connection_impl.cc")),
			fullPath(path.Join("internal", prefix+"_rest_logging_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_rest_metadata_decorator.cc")),
			fullPath(path.Join("internal", prefix+"_rest_stub_factory.cc")),
			fullPath(path.Join("internal", prefix+"_rest_stub.cc")),
		)
	}
	slices.Sort(sources)
	return sources
}

func methodSignatureWKTIncludes(methods []*api.Method) []string {
	var includes []string
	for _, m := range methods {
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
				if protoFullName(field.MessageType().ID()) == "google.protobuf.Duration" {
					includes = append(includes, "google/protobuf/duration.pb.h")
				}
			}
		}
	}
	return includes
}

func hasMessageWithMapField(methods []*api.Method) bool {
	return slices.ContainsFunc(methods, func(m *api.Method) bool {
		return m != nil && (messageHasMapField(m.InputType()) || messageHasMapField(m.OutputType()))
	})
}

func messageHasMapField(msg *api.Message) bool {
	return msg != nil && slices.ContainsFunc(msg.Fields(), func(f *api.Field) bool {
		return f.Map()
	})
}

// mixinHeaderPathsLIFO returns unique mixin protobuf headers in reverse
// first-appearance order, matching libstdc++ std::unordered_set iteration in
// google-cloud-cpp's FormatMixinPbHeaderPaths for raw (unformatted) stub
// factory files.
func mixinHeaderPathsLIFO(mixinMethods []*api.Method, grpc bool) []string {
	seen := make(map[string]bool)
	var headers []string
	for _, m := range mixinMethods {
		if m == nil {
			continue
		}
		spec, ok := knownMixinServices[protoFullName(m.SourceServiceID())]
		if !ok {
			continue
		}
		hdr := protoFileToHeaderPath(spec.protoPath, grpc)
		if !seen[hdr] {
			seen[hdr] = true
			headers = append(headers, hdr)
		}
	}
	slices.Reverse(headers)
	return headers
}

// sortedHeaderIncludes sorts each include group independently (removing empty
// entries) and concatenates them in group order, matching C++'s separate
// HeaderLocalIncludes / HeaderProtobufGenCodeIncludes calls.
func sortedHeaderIncludes(groups ...[]string) []string {
	var out []string
	for _, group := range groups {
		var cleaned []string
		for _, inc := range group {
			if inc != "" {
				cleaned = append(cleaned, inc)
			}
		}
		slices.Sort(cleaned)
		out = append(out, cleaned...)
	}
	return out
}

// sortedCcIncludes keeps first pinned at index 0 (matching C++'s
// CcLocalIncludes sorting from begin()+1) and sorts each remaining group
// independently in order.
func sortedCcIncludes(first string, groups ...[]string) []string {
	var out []string
	if first != "" {
		out = append(out, first)
	}
	return append(out, sortedHeaderIncludes(groups...)...)
}

func ifStr(cond bool, val string) string {
	if cond {
		return val
	}
	return ""
}
