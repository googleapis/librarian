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
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type licenseAnnotations struct {
	CopyrightYear string
	BoilerPlate   []string
	ProtoFileName string
}

type serviceAnnotations struct {
	Model                            *modelAnnotations
	Name                             string
	FilePrefix                       string
	Omitted                          bool
	License                          *licenseAnnotations
	SourcesLicense                   *licenseAnnotations
	ClientHeaderGuard                string
	ConnectionHeaderGuard            string
	IdempotencyPolicyHeaderGuard     string
	MockConnectionHeaderGuard        string
	OptionDefaultsHeaderGuard        string
	OptionsHeaderGuard               string
	RetryTraitsHeaderGuard           string
	TracingConnectionHeaderGuard     string
	ConnectionImplHeaderGuard        string
	StubFactoryHeaderGuard           string
	AuthDecoratorHeaderGuard         string
	LoggingDecoratorHeaderGuard      string
	MetadataDecoratorHeaderGuard     string
	StubHeaderGuard                  string
	TracingStubHeaderGuard           string
	RoundRobinDecoratorHeaderGuard   string
	RestConnectionHeaderGuard        string
	RestConnectionImplHeaderGuard    string
	RestLoggingDecoratorHeaderGuard  string
	RestMetadataDecoratorHeaderGuard string
	RestStubFactoryHeaderGuard       string
	RestStubHeaderGuard              string
}

var headerGuardReplacer = strings.NewReplacer("/", "_", ".", "_")

func (c *codec) annotateService(s *api.Service, mAnn *modelAnnotations) error {
	effectiveName := c.effectiveServiceName(s.Name())
	prefix := serviceNameToFilePath(effectiveName)
	guard := func(relPath string) string {
		return formatHeaderIncludeGuard(path.Join(c.ProductPath, relPath))
	}
	sAnn := &serviceAnnotations{
		Model:      mAnn,
		Name:       effectiveName,
		FilePrefix: prefix,
		Omitted:    c.isOmittedService(s),
		License: &licenseAnnotations{
			CopyrightYear: mAnn.CopyrightYear,
			BoilerPlate:   mAnn.BoilerPlate,
			ProtoFileName: mAnn.ProtoFileName,
		},
		SourcesLicense: &licenseAnnotations{
			CopyrightYear: mAnn.SourcesCopyrightYear,
			BoilerPlate:   mAnn.BoilerPlate,
			ProtoFileName: mAnn.ProtoFileName,
		},
		ClientHeaderGuard:                guard(prefix + "_client.h"),
		ConnectionHeaderGuard:            guard(prefix + "_connection.h"),
		IdempotencyPolicyHeaderGuard:     guard(prefix + "_connection_idempotency_policy.h"),
		MockConnectionHeaderGuard:        guard(path.Join("mocks", "mock_"+prefix+"_connection.h")),
		OptionDefaultsHeaderGuard:        guard(path.Join("internal", prefix+"_option_defaults.h")),
		OptionsHeaderGuard:               guard(prefix + "_options.h"),
		RetryTraitsHeaderGuard:           guard(path.Join("internal", prefix+"_retry_traits.h")),
		TracingConnectionHeaderGuard:     guard(path.Join("internal", prefix+"_tracing_connection.h")),
		ConnectionImplHeaderGuard:        guard(path.Join("internal", prefix+"_connection_impl.h")),
		StubFactoryHeaderGuard:           guard(path.Join("internal", prefix+"_stub_factory.h")),
		AuthDecoratorHeaderGuard:         guard(path.Join("internal", prefix+"_auth_decorator.h")),
		LoggingDecoratorHeaderGuard:      guard(path.Join("internal", prefix+"_logging_decorator.h")),
		MetadataDecoratorHeaderGuard:     guard(path.Join("internal", prefix+"_metadata_decorator.h")),
		StubHeaderGuard:                  guard(path.Join("internal", prefix+"_stub.h")),
		TracingStubHeaderGuard:           guard(path.Join("internal", prefix+"_tracing_stub.h")),
		RoundRobinDecoratorHeaderGuard:   guard(path.Join("internal", prefix+"_round_robin_decorator.h")),
		RestConnectionHeaderGuard:        guard(prefix + "_rest_connection.h"),
		RestConnectionImplHeaderGuard:    guard(path.Join("internal", prefix+"_rest_connection_impl.h")),
		RestLoggingDecoratorHeaderGuard:  guard(path.Join("internal", prefix+"_rest_logging_decorator.h")),
		RestMetadataDecoratorHeaderGuard: guard(path.Join("internal", prefix+"_rest_metadata_decorator.h")),
		RestStubFactoryHeaderGuard:       guard(path.Join("internal", prefix+"_rest_stub_factory.h")),
		RestStubHeaderGuard:              guard(path.Join("internal", prefix+"_rest_stub.h")),
	}
	s.SetAnnotations(sAnn)
	for _, m := range s.Methods() {
		if err := c.annotateMethod(m, sAnn); err != nil {
			return err
		}
	}
	return nil
}

func (c *codec) effectiveServiceName(name string) string {
	if mapped, ok := c.ServiceNameMapping[name]; ok && mapped != "" {
		return mapped
	}
	return name
}

func (c *codec) isOmittedService(s *api.Service) bool {
	if c.OmittedServices[s.Name()] {
		return true
	}
	return c.OmittedServices[strings.TrimPrefix(s.ID(), ".")]
}

func camelCaseToSnakeCase(input string) string {
	var out strings.Builder
	out.Grow(len(input) + 4)
	for i := range len(input) {
		ch := input[i]
		lower := toLowerASCII(ch)
		if ch != '_' && i+2 < len(input) && isUpperASCII(input[i+1]) && isLowerASCII(input[i+2]) {
			out.WriteByte(lower)
			out.WriteByte('_')
			continue
		}
		if ch != '_' && i+1 < len(input) && (isLowerASCII(ch) || isDigitASCII(ch)) && isUpperASCII(input[i+1]) {
			out.WriteByte(lower)
			out.WriteByte('_')
			continue
		}
		out.WriteByte(lower)
	}
	return strings.ReplaceAll(out.String(), "big_query", "bigquery")
}

func serviceNameToFilePath(serviceName string) string {
	components := strings.Split(serviceName, ".")
	last := components[len(components)-1]
	if last != "Service" {
		components[len(components)-1] = strings.TrimSuffix(last, "Service")
	}
	for i, comp := range components {
		components[i] = camelCaseToSnakeCase(comp)
	}
	return strings.Join(components, "/")
}

func formatHeaderIncludeGuard(headerPath string) string {
	return strings.ToUpper(headerGuardReplacer.Replace("GOOGLE_CLOUD_CPP_" + headerPath))
}

func isUpperASCII(b byte) bool { return b >= 'A' && b <= 'Z' }
func isLowerASCII(b byte) bool { return b >= 'a' && b <= 'z' }
func isDigitASCII(b byte) bool { return b >= '0' && b <= '9' }
func toLowerASCII(b byte) byte {
	if isUpperASCII(b) {
		return b + ('a' - 'A')
	}
	return b
}
