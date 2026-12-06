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
	"bytes"
	"embed"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/license"
)

var (
	// ErrMissingBazelTarget indicates that no Bazel proto or gRPC target could
	// be resolved for a service when generating BUILD.bazel.
	ErrMissingBazelTarget = errors.New("cannot find Bazel proto/gRPC target")

	bazelRuleStartRE = regexp.MustCompile(`(?m)^[ \t]*([A-Za-z_][A-Za-z0-9_]*)[ \t]*\(`)
	bazelNameAttrRE  = regexp.MustCompile(`\bname[ \t]*=[ \t]*["']([^"']+)["']`)

	//go:embed templates/README.md.gotmpl templates/BUILD.bazel.gotmpl templates/CMakeLists.txt.gotmpl templates/main.dox.gotmpl templates/partials/hash_license.gotmpl
	scaffoldTemplatesFS embed.FS

	scaffoldTemplates = template.Must(template.New("").ParseFS(
		scaffoldTemplatesFS,
		"templates/README.md.gotmpl",
		"templates/BUILD.bazel.gotmpl",
		"templates/CMakeLists.txt.gotmpl",
		"templates/main.dox.gotmpl",
		"templates/partials/hash_license.gotmpl",
	))
)

type scaffoldTemplateData struct {
	Name             string
	LibraryDir       string
	Title            string
	Description      string
	DocumentationURI string
	CopyrightYear    string
	BoilerPlate      []string
	Experimental     bool
	RestTransport    bool
	ServiceDirs      []string
	CMakeServiceDirs []string
	GoogleapisDeps   []string
	AdditionalDeps   []string
	CrossLibDeps     []string
}

func shouldGenerateScaffold(library *config.Library) bool {
	return library != nil && library.Cpp != nil && library.Cpp.GenerateScaffold != nil && *library.Cpp.GenerateScaffold
}

func writeScaffoldFiles(library *config.Library, jobs []serviceJob, meta *serviceYAMLMetadata) error {
	if len(jobs) == 0 {
		return ErrNoServices
	}
	libDir, err := libraryBaseDir(library, jobs[0].outDir)
	if err != nil {
		return err
	}

	serviceDirs, allExperimental, allRestOnly, err := collectScaffoldServiceInfo(libDir, jobs)
	if err != nil {
		return err
	}
	cmakeServiceDirs := make([]string, len(serviceDirs))
	for i, d := range serviceDirs {
		if d == "" {
			cmakeServiceDirs[i] = "__EMPTY__"
		} else {
			cmakeServiceDirs[i] = d
		}
	}

	googleapisDeps, err := resolveScaffoldBazelDeps(library, jobs)
	if err != nil {
		return err
	}

	libName := path.Base(libDir)
	data := scaffoldTemplateData{
		Name:             libName,
		LibraryDir:       libDir,
		Title:            scaffoldTitle(libName, meta),
		Description:      scaffoldDescription(meta),
		DocumentationURI: scaffoldDocumentationURI(libName, meta),
		CopyrightYear:    scaffoldCopyrightYear(library, jobs),
		BoilerPlate:      license.HeaderBulk(),
		Experimental:     allExperimental,
		RestTransport:    allRestOnly,
		ServiceDirs:      serviceDirs,
		CMakeServiceDirs: cmakeServiceDirs,
		GoogleapisDeps:   googleapisDeps,
		AdditionalDeps:   sortedUnique(library.Cpp.AdditionalBazelDeps),
		CrossLibDeps:     sortedUnique(library.Cpp.CrossLibDeps),
	}

	targets := []struct {
		templateName string
		relPath      string
	}{
		{"README.md.gotmpl", path.Join(libDir, "README.md")},
		{"BUILD.bazel.gotmpl", path.Join(libDir, "BUILD.bazel")},
		{"CMakeLists.txt.gotmpl", path.Join(libDir, "CMakeLists.txt")},
	}
	if !library.Cpp.OmitDocDir {
		targets = append(targets, struct {
			templateName string
			relPath      string
		}{"main.dox.gotmpl", path.Join(libDir, "doc", "main.dox")})
	}

	// Validate all output paths before creating directories or writing files.
	for _, target := range targets {
		if err := validatePathWithinRoot(".", target.relPath); err != nil {
			return err
		}
	}

	for _, target := range targets {
		var buf bytes.Buffer
		if err := scaffoldTemplates.ExecuteTemplate(&buf, target.templateName, data); err != nil {
			return fmt.Errorf("rendering scaffold template %q: %w", target.templateName, err)
		}
		dest := filepath.FromSlash(target.relPath)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return fmt.Errorf("creating scaffold directory %q: %w", filepath.Dir(dest), err)
		}
		if err := os.WriteFile(dest, buf.Bytes(), 0o644); err != nil {
			return fmt.Errorf("writing scaffold file %q: %w", dest, err)
		}
	}
	return nil
}

func collectScaffoldServiceInfo(libDir string, jobs []serviceJob) ([]string, bool, bool, error) {
	seen := make(map[string]bool, len(jobs))
	var serviceDirs []string
	allExperimental := true
	allRestOnly := true
	for _, job := range jobs {
		if job.svc == nil {
			continue
		}
		relDir, err := relativeServiceDir(libDir, job.outDir)
		if err != nil {
			return nil, false, false, err
		}
		if !seen[relDir] {
			seen[relDir] = true
			serviceDirs = append(serviceDirs, relDir)
		}
		if !job.svc.Experimental {
			allExperimental = false
		}
		isRestOnly := job.svc.GenerateRestTransport && job.svc.GenerateGrpcTransport != nil && !*job.svc.GenerateGrpcTransport
		if !isRestOnly {
			allRestOnly = false
		}
	}
	if len(serviceDirs) == 0 {
		return nil, false, false, ErrNoServices
	}
	slices.Sort(serviceDirs)
	return serviceDirs, allExperimental, allRestOnly, nil
}

func relativeServiceDir(libDir, outDir string) (string, error) {
	if outDir == libDir {
		return "", nil
	}
	prefix := libDir + "/"
	if !strings.HasPrefix(outDir, prefix) {
		return "", fmt.Errorf("%w: %q is outside library output %q", ErrInvalidProductPath, outDir, libDir)
	}
	return strings.TrimPrefix(outDir, prefix) + "/", nil
}

func resolveScaffoldBazelDeps(library *config.Library, jobs []serviceJob) ([]string, error) {
	if library.Cpp != nil && len(library.Cpp.BazelDeps) > 0 {
		return sortedUnique(library.Cpp.BazelDeps), nil
	}
	type targetKey struct {
		primaryRoot string
		protoDir    string
		ruleName    string
	}
	seen := make(map[targetKey]bool, len(jobs))
	var deps []string
	for _, job := range jobs {
		if job.svc == nil {
			continue
		}
		ruleName := "cc_grpc_library"
		if job.svc.GenerateGrpcTransport != nil && !*job.svc.GenerateGrpcTransport {
			ruleName = "cc_proto_library"
		}
		key := targetKey{
			primaryRoot: job.primaryRoot,
			protoDir:    job.protoDir,
			ruleName:    ruleName,
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		if job.primaryRoot == "" || job.protoDir == "" || job.protoDir == "." {
			return nil, fmt.Errorf("%w: missing proto source directory for %q (configure cpp.bazel_deps explicitly)", ErrMissingBazelTarget, job.svc.ServiceProtoPath)
		}
		buildPath := filepath.Join(job.primaryRoot, filepath.FromSlash(job.protoDir), "BUILD.bazel")
		targetName, err := findBazelTarget(buildPath, ruleName)
		if err != nil {
			return nil, fmt.Errorf("%w for %q: %w", ErrMissingBazelTarget, job.svc.ServiceProtoPath, err)
		}
		deps = append(deps, fmt.Sprintf("@googleapis//%s:%s", job.protoDir, targetName))
	}
	if len(deps) == 0 {
		return nil, fmt.Errorf("%w: no proto targets resolved", ErrMissingBazelTarget)
	}
	slices.Sort(deps)
	return slices.Compact(deps), nil
}

func findBazelTarget(buildPath, ruleName string) (string, error) {
	content, err := os.ReadFile(buildPath)
	if err != nil {
		return "", fmt.Errorf("reading %q: %w", buildPath, err)
	}
	targetName, ok := parseBazelTarget(string(content), ruleName)
	if !ok {
		return "", fmt.Errorf("no %s target found in %q (configure cpp.bazel_deps explicitly)", ruleName, buildPath)
	}
	return targetName, nil
}

func parseBazelTarget(content, ruleName string) (string, bool) {
	for _, idx := range bazelRuleStartRE.FindAllStringSubmatchIndex(content, -1) {
		if content[idx[2]:idx[3]] != ruleName {
			continue
		}
		argsBody, ok := extractParenBlock(content, idx[1])
		if !ok {
			continue
		}
		if m := bazelNameAttrRE.FindStringSubmatch(argsBody); m != nil && m[1] != "" {
			return m[1], true
		}
	}
	return "", false
}

// extractParenBlock returns the substring after an opening '(' at startIdx up
// to its matching ')', ignoring parentheses inside comments and string literals.
func extractParenBlock(s string, startIdx int) (string, bool) {
	depth := 1
	var quote byte
	escaped := false
	inComment := false
	for i := startIdx; i < len(s); i++ {
		c := s[i]
		if inComment {
			if c == '\n' {
				inComment = false
			}
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '#':
			inComment = true
		case '"', '\'':
			quote = c
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[startIdx:i], true
			}
		}
	}
	return "", false
}

func scaffoldTitle(libName string, meta *serviceYAMLMetadata) string {
	if meta != nil {
		if t := strings.TrimSpace(meta.Title); t != "" {
			return t
		}
	}
	return libName
}

func scaffoldDescription(meta *serviceYAMLMetadata) string {
	if meta == nil {
		return ""
	}
	return strings.TrimSpace(meta.Description)
}

func scaffoldDocumentationURI(libName string, meta *serviceYAMLMetadata) string {
	if meta != nil {
		if uri := strings.TrimSpace(meta.DocumentationURI); uri != "" {
			return uri
		}
	}
	return "https://cloud.google.com/" + libName
}

func scaffoldCopyrightYear(library *config.Library, jobs []serviceJob) string {
	if library != nil {
		if y := strings.TrimSpace(library.CopyrightYear); y != "" {
			return y
		}
	}
	for _, job := range jobs {
		if job.svc != nil {
			if y := strings.TrimSpace(job.svc.CopyrightYear); y != "" {
				return y
			}
		}
	}
	return strconv.Itoa(time.Now().Year())
}

func sortedUnique(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	out := slices.Clone(items)
	slices.Sort(out)
	return slices.Compact(out)
}
