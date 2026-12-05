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

// Package cpp implements a C++ GAPIC code generator for sidekick.
package cpp

import (
	"context"
	"embed"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
)

var (
	//go:embed all:templates
	templates       embed.FS
	parsedTemplates = language.MustParseTemplates(templates)
)

// Generate renders C++ GAPIC source and header files for model into outdir.
func Generate(_ context.Context, model *api.API, outdir string, svcCfg *config.CppService) error {
	if model == nil {
		return ErrMissingModel
	}
	c, err := newCodec(svcCfg)
	if err != nil {
		return err
	}
	if err := c.annotateModel(model); err != nil {
		return err
	}
	for _, s := range model.Services() {
		sAnn := s.Codec().(*serviceAnnotations)
		if sAnn.Omitted {
			continue
		}
		for _, gen := range c.serviceFiles(sAnn) {
			if err := validateOutputPath(outdir, gen.OutputPath); err != nil {
				return err
			}
			if err := parsedTemplates.GenerateService(outdir, s, gen); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *codec) serviceFiles(sAnn *serviceAnnotations) []language.GeneratedFile {
	p := sAnn.FilePrefix
	var files []language.GeneratedFile
	if !c.OmitClient {
		files = append(files,
			language.GeneratedFile{TemplatePath: "templates/client.h.gotmpl", OutputPath: p + "_client.h"},
			language.GeneratedFile{TemplatePath: "templates/client.cc.gotmpl", OutputPath: p + "_client.cc"},
			language.GeneratedFile{TemplatePath: "templates/client_samples.cc.gotmpl", OutputPath: path.Join("samples", p+"_client_samples.cc")},
			language.GeneratedFile{TemplatePath: "templates/sources.cc.gotmpl", OutputPath: path.Join("internal", p+"_sources.cc")},
		)
	}
	if !c.OmitConnection {
		if c.GenerateGrpcTransport {
			files = append(files,
				language.GeneratedFile{TemplatePath: "templates/connection_impl.h.gotmpl", OutputPath: path.Join("internal", p+"_connection_impl.h")},
				language.GeneratedFile{TemplatePath: "templates/connection_impl.cc.gotmpl", OutputPath: path.Join("internal", p+"_connection_impl.cc")},
			)
		}
		files = append(files,
			language.GeneratedFile{TemplatePath: "templates/connection.h.gotmpl", OutputPath: p + "_connection.h"},
			language.GeneratedFile{TemplatePath: "templates/connection.cc.gotmpl", OutputPath: p + "_connection.cc"},
			language.GeneratedFile{TemplatePath: "templates/idempotency_policy.h.gotmpl", OutputPath: p + "_connection_idempotency_policy.h"},
			language.GeneratedFile{TemplatePath: "templates/idempotency_policy.cc.gotmpl", OutputPath: p + "_connection_idempotency_policy.cc"},
			language.GeneratedFile{TemplatePath: "templates/mock_connection.h.gotmpl", OutputPath: path.Join("mocks", "mock_"+p+"_connection.h")},
			language.GeneratedFile{TemplatePath: "templates/option_defaults.h.gotmpl", OutputPath: path.Join("internal", p+"_option_defaults.h")},
			language.GeneratedFile{TemplatePath: "templates/option_defaults.cc.gotmpl", OutputPath: path.Join("internal", p+"_option_defaults.cc")},
			language.GeneratedFile{TemplatePath: "templates/options.h.gotmpl", OutputPath: p + "_options.h"},
			language.GeneratedFile{TemplatePath: "templates/tracing_connection.h.gotmpl", OutputPath: path.Join("internal", p+"_tracing_connection.h")},
			language.GeneratedFile{TemplatePath: "templates/tracing_connection.cc.gotmpl", OutputPath: path.Join("internal", p+"_tracing_connection.cc")},
		)
		if c.HasRetryableStatusCodes {
			files = append(files,
				language.GeneratedFile{TemplatePath: "templates/retry_traits.h.gotmpl", OutputPath: path.Join("internal", p+"_retry_traits.h")},
			)
		}
	}
	if !c.OmitStubFactory && c.GenerateGrpcTransport {
		files = append(files,
			language.GeneratedFile{TemplatePath: "templates/stub_factory.h.gotmpl", OutputPath: path.Join("internal", p+"_stub_factory.h")},
			language.GeneratedFile{TemplatePath: "templates/stub_factory.cc.gotmpl", OutputPath: path.Join("internal", p+"_stub_factory.cc")},
		)
	}
	if c.GenerateGrpcTransport {
		files = append(files,
			language.GeneratedFile{TemplatePath: "templates/auth_decorator.h.gotmpl", OutputPath: path.Join("internal", p+"_auth_decorator.h")},
			language.GeneratedFile{TemplatePath: "templates/auth_decorator.cc.gotmpl", OutputPath: path.Join("internal", p+"_auth_decorator.cc")},
			language.GeneratedFile{TemplatePath: "templates/logging_decorator.h.gotmpl", OutputPath: path.Join("internal", p+"_logging_decorator.h")},
			language.GeneratedFile{TemplatePath: "templates/logging_decorator.cc.gotmpl", OutputPath: path.Join("internal", p+"_logging_decorator.cc")},
			language.GeneratedFile{TemplatePath: "templates/metadata_decorator.h.gotmpl", OutputPath: path.Join("internal", p+"_metadata_decorator.h")},
			language.GeneratedFile{TemplatePath: "templates/metadata_decorator.cc.gotmpl", OutputPath: path.Join("internal", p+"_metadata_decorator.cc")},
			language.GeneratedFile{TemplatePath: "templates/stub.h.gotmpl", OutputPath: path.Join("internal", p+"_stub.h")},
			language.GeneratedFile{TemplatePath: "templates/stub.cc.gotmpl", OutputPath: path.Join("internal", p+"_stub.cc")},
			language.GeneratedFile{TemplatePath: "templates/tracing_stub.h.gotmpl", OutputPath: path.Join("internal", p+"_tracing_stub.h")},
			language.GeneratedFile{TemplatePath: "templates/tracing_stub.cc.gotmpl", OutputPath: path.Join("internal", p+"_tracing_stub.cc")},
		)
	}
	if c.GenerateRoundRobinDecorator {
		files = append(files,
			language.GeneratedFile{TemplatePath: "templates/round_robin_decorator.h.gotmpl", OutputPath: path.Join("internal", p+"_round_robin_decorator.h")},
			language.GeneratedFile{TemplatePath: "templates/round_robin_decorator.cc.gotmpl", OutputPath: path.Join("internal", p+"_round_robin_decorator.cc")},
		)
	}
	if c.GenerateRestTransport {
		files = append(files,
			language.GeneratedFile{TemplatePath: "templates/rest_connection.h.gotmpl", OutputPath: p + "_rest_connection.h"},
			language.GeneratedFile{TemplatePath: "templates/rest_connection.cc.gotmpl", OutputPath: p + "_rest_connection.cc"},
			language.GeneratedFile{TemplatePath: "templates/rest_connection_impl.h.gotmpl", OutputPath: path.Join("internal", p+"_rest_connection_impl.h")},
			language.GeneratedFile{TemplatePath: "templates/rest_connection_impl.cc.gotmpl", OutputPath: path.Join("internal", p+"_rest_connection_impl.cc")},
			language.GeneratedFile{TemplatePath: "templates/rest_logging_decorator.h.gotmpl", OutputPath: path.Join("internal", p+"_rest_logging_decorator.h")},
			language.GeneratedFile{TemplatePath: "templates/rest_logging_decorator.cc.gotmpl", OutputPath: path.Join("internal", p+"_rest_logging_decorator.cc")},
			language.GeneratedFile{TemplatePath: "templates/rest_metadata_decorator.h.gotmpl", OutputPath: path.Join("internal", p+"_rest_metadata_decorator.h")},
			language.GeneratedFile{TemplatePath: "templates/rest_metadata_decorator.cc.gotmpl", OutputPath: path.Join("internal", p+"_rest_metadata_decorator.cc")},
			language.GeneratedFile{TemplatePath: "templates/rest_stub_factory.h.gotmpl", OutputPath: path.Join("internal", p+"_rest_stub_factory.h")},
			language.GeneratedFile{TemplatePath: "templates/rest_stub_factory.cc.gotmpl", OutputPath: path.Join("internal", p+"_rest_stub_factory.cc")},
			language.GeneratedFile{TemplatePath: "templates/rest_stub.h.gotmpl", OutputPath: path.Join("internal", p+"_rest_stub.h")},
			language.GeneratedFile{TemplatePath: "templates/rest_stub.cc.gotmpl", OutputPath: path.Join("internal", p+"_rest_stub.cc")},
		)
	}
	return files
}

func validateOutputPath(outdir, relPath string) error {
	if strings.TrimSpace(outdir) == "" || strings.TrimSpace(relPath) == "" {
		return fmt.Errorf("%w: empty path", ErrOutputPathEscape)
	}
	if filepath.IsAbs(relPath) || strings.HasPrefix(relPath, "/") {
		return fmt.Errorf("%w: %q is absolute", ErrOutputPathEscape, relPath)
	}
	absOut, err := filepath.Abs(outdir)
	if err != nil {
		return fmt.Errorf("resolving output directory %q: %w", outdir, err)
	}
	absDest, err := filepath.Abs(filepath.Join(absOut, filepath.FromSlash(relPath)))
	if err != nil {
		return fmt.Errorf("resolving destination %q: %w", relPath, err)
	}
	rel, err := filepath.Rel(absOut, absDest)
	if err != nil {
		return fmt.Errorf("%w: %q escapes %q: %w", ErrOutputPathEscape, relPath, outdir, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("%w: %q escapes %q", ErrOutputPathEscape, relPath, outdir)
	}
	return nil
}
