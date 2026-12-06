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
	"errors"
	"fmt"
	"io/fs"
	"os"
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

type plannedFile struct {
	service *api.Service
	gen     language.GeneratedFile
}

// Generate renders C++ GAPIC source and header files for model into outdir.
func Generate(_ context.Context, model *api.API, outdir string, libCfg *config.CppLibrary, svcCfg *config.CppService) error {
	if model == nil {
		return ErrMissingModel
	}
	c, err := newCodec(libCfg, svcCfg)
	if err != nil {
		return err
	}
	if err := c.annotateModel(model); err != nil {
		return err
	}
	var planned []plannedFile
	seenOutputs := make(map[string]bool)
	for _, s := range model.Services() {
		sAnn := s.Codec().(*serviceAnnotations)
		if sAnn.Omitted {
			continue
		}
		for _, gen := range c.serviceFiles(sAnn) {
			if seenOutputs[gen.OutputPath] {
				return fmt.Errorf("%w: %q", ErrDuplicateOutputPath, gen.OutputPath)
			}
			seenOutputs[gen.OutputPath] = true
			if err := validateOutputPath(outdir, gen.OutputPath); err != nil {
				return err
			}
			planned = append(planned, plannedFile{service: s, gen: gen})
		}
	}
	for _, item := range planned {
		if err := parsedTemplates.GenerateService(outdir, item.service, item.gen); err != nil {
			return err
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
		if !c.OmitRetryTraits && len(sAnn.RetryableStatusCodes) > 0 {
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
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("%w: %q escapes %q", ErrOutputPathEscape, relPath, outdir)
	}
	return validateOutputSymlinks(outdir, absOut, relPath, rel)
}

func validateOutputSymlinks(outdir, absOut, relPath, rel string) error {
	outInfo, err := os.Lstat(absOut)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspecting output directory %q: %w", outdir, err)
	}
	if outInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: output directory %q is a symlink", ErrOutputPathEscape, outdir)
	}
	if !outInfo.IsDir() {
		return fmt.Errorf("%w: output directory %q is not a directory", ErrOutputPathEscape, outdir)
	}
	realOut, err := filepath.EvalSymlinks(absOut)
	if err != nil {
		return fmt.Errorf("resolving output directory %q: %w", outdir, err)
	}
	cur := absOut
	for comp := range strings.SplitSeq(filepath.ToSlash(rel), "/") {
		cur = filepath.Join(cur, comp)
		info, err := os.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("inspecting output path %q: %w", relPath, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %q traverses symlink %q", ErrOutputPathEscape, relPath, cur)
		}
		resolved, err := filepath.EvalSymlinks(cur)
		if err != nil {
			return fmt.Errorf("%w: resolving %q: %w", ErrOutputPathEscape, relPath, err)
		}
		resolvedRel, err := filepath.Rel(realOut, resolved)
		if err != nil || resolvedRel == ".." || strings.HasPrefix(resolvedRel, ".."+string(filepath.Separator)) || filepath.IsAbs(resolvedRel) {
			return fmt.Errorf("%w: %q resolves outside %q", ErrOutputPathEscape, relPath, outdir)
		}
	}
	return nil
}
