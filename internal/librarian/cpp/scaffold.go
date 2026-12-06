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
	Repo             string
	LibraryDir       string
	Title            string
	Description      string
	DocumentationURI string
	CopyrightYear    string
	BoilerPlate      []string
	Experimental     bool
	RestTransport    bool
	ServiceDirs      []string
	GoogleapisDeps   []string
	AdditionalDeps   []string
	CrossLibDeps     []string
}

func shouldGenerateScaffold(library *config.Library) bool {
	return library != nil && library.Cpp != nil && library.Cpp.GenerateScaffold != nil && *library.Cpp.GenerateScaffold
}

func writeScaffoldFiles(repo string, library *config.Library, jobs []serviceJob, meta *serviceYAMLMetadata) error {
	if len(jobs) == 0 {
		return ErrNoServices
	}
	libDir, err := libraryBaseDir(library, jobs[0].outDir)
	if err != nil {
		return err
	}

	serviceDirs, allExperimental, allRestOnly, anyRest, err := collectScaffoldServiceInfo(libDir, jobs)
	if err != nil {
		return err
	}

	googleapisDeps, err := resolveScaffoldBazelDeps(library, jobs)
	if err != nil {
		return err
	}

	effectiveRepo := strings.TrimSpace(repo)
	if effectiveRepo == "" {
		effectiveRepo = cppMetadataRepo
	}
	additionalDeps := slices.Clone(library.Cpp.AdditionalBazelDeps)
	if anyRest {
		additionalDeps = append(additionalDeps,
			"//google/cloud:google_cloud_cpp_rest_internal",
			"//google/cloud:google_cloud_cpp_rest_protobuf_internal",
		)
	}

	libName := path.Base(libDir)
	data := scaffoldTemplateData{
		Name:             libName,
		Repo:             effectiveRepo,
		LibraryDir:       libDir,
		Title:            scaffoldTitle(libName, meta),
		Description:      scaffoldDescription(meta),
		DocumentationURI: scaffoldDocumentationURI(libName, meta),
		CopyrightYear:    scaffoldCopyrightYear(library, jobs),
		BoilerPlate:      license.HeaderBulk(),
		Experimental:     allExperimental,
		RestTransport:    allRestOnly,
		ServiceDirs:      serviceDirs,
		GoogleapisDeps:   googleapisDeps,
		AdditionalDeps:   sortedUnique(additionalDeps),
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
		if target.templateName == "main.dox.gotmpl" {
			err = writePreservingInjectMarkers(dest, buf.Bytes())
		} else {
			err = os.WriteFile(dest, buf.Bytes(), 0o644)
		}
		if err != nil {
			return fmt.Errorf("writing scaffold file %q: %w", dest, err)
		}
	}
	return nil
}

func collectScaffoldServiceInfo(libDir string, jobs []serviceJob) ([]string, bool, bool, bool, error) {
	seen := make(map[string]bool, len(jobs))
	var serviceDirs []string
	allExperimental := true
	allRestOnly := true
	anyRest := false
	for _, job := range jobs {
		if job.svc == nil {
			continue
		}
		relDir, err := relativeServiceDir(libDir, job.outDir)
		if err != nil {
			return nil, false, false, false, err
		}
		if !seen[relDir] {
			seen[relDir] = true
			serviceDirs = append(serviceDirs, relDir)
		}
		if !job.svc.Experimental {
			allExperimental = false
		}
		if job.svc.GenerateRestTransport {
			anyRest = true
		}
		isRestOnly := job.svc.GenerateRestTransport && job.svc.GenerateGrpcTransport != nil && !*job.svc.GenerateGrpcTransport
		if !isRestOnly {
			allRestOnly = false
		}
	}
	if len(serviceDirs) == 0 {
		return nil, false, false, false, ErrNoServices
	}
	slices.Sort(serviceDirs)
	return serviceDirs, allExperimental, allRestOnly, anyRest, nil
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
		protoStem   string
		ruleName    string
	}
	seen := make(map[targetKey]bool, len(jobs))
	var deps []string
	addTarget := func(primaryRoot, protoPath, ruleName, label string) error {
		protoDir := path.Dir(protoPath)
		protoStem := strings.TrimSuffix(path.Base(protoPath), ".proto")
		key := targetKey{
			primaryRoot: primaryRoot,
			protoDir:    protoDir,
			protoStem:   protoStem,
			ruleName:    ruleName,
		}
		if seen[key] {
			return nil
		}
		seen[key] = true
		if primaryRoot == "" || protoDir == "" || protoDir == "." {
			return fmt.Errorf("%w: missing proto source directory for %q (configure cpp.bazel_deps explicitly)", ErrMissingBazelTarget, label)
		}
		buildPath := filepath.Join(primaryRoot, filepath.FromSlash(protoDir), "BUILD.bazel")
		targetName, err := findBazelTarget(buildPath, ruleName, protoStem)
		if err != nil {
			return fmt.Errorf("%w for %q: %w", ErrMissingBazelTarget, label, err)
		}
		deps = append(deps, fmt.Sprintf("@googleapis//%s:%s", protoDir, targetName))
		return nil
	}

	for _, job := range jobs {
		if job.svc == nil {
			continue
		}
		ruleName := "cc_grpc_library"
		if job.svc.GenerateGrpcTransport != nil && !*job.svc.GenerateGrpcTransport {
			ruleName = "cc_proto_library"
		}
		protoPath, err := validateProtoPath(job.svc.ServiceProtoPath)
		if err != nil {
			return nil, fmt.Errorf("%w for %q: %w", ErrMissingBazelTarget, job.svc.ServiceProtoPath, err)
		}
		if err := addTarget(job.primaryRoot, protoPath, ruleName, job.svc.ServiceProtoPath); err != nil {
			return nil, err
		}
		for _, extra := range job.svc.AdditionalProtoFiles {
			if strings.TrimSpace(extra) == "" {
				continue
			}
			extraPath, err := validateProtoPath(extra)
			if err != nil {
				return nil, fmt.Errorf("%w for %q: %w", ErrMissingBazelTarget, extra, err)
			}
			if err := addTarget(job.primaryRoot, extraPath, ruleName, extra); err != nil {
				return nil, err
			}
		}
	}
	if len(deps) == 0 {
		return nil, fmt.Errorf("%w: no proto targets resolved", ErrMissingBazelTarget)
	}
	return sortedUnique(deps), nil
}

func findBazelTarget(buildPath, ruleName, protoStem string) (string, error) {
	content, err := os.ReadFile(buildPath)
	if err != nil {
		return "", fmt.Errorf("reading %q: %w", buildPath, err)
	}
	targetName, ok := parseBazelTargetForProto(string(content), ruleName, protoStem)
	if !ok {
		return "", fmt.Errorf("no %s target found in %q (configure cpp.bazel_deps explicitly)", ruleName, buildPath)
	}
	return targetName, nil
}

func parseBazelTarget(content, ruleName string) (string, bool) {
	return parseBazelTargetForProto(content, ruleName, "")
}

func parseBazelTargetForProto(content, ruleName, protoStem string) (string, bool) {
	type candidate struct {
		name string
		body string
	}
	var candidates []candidate
	for _, idx := range bazelRuleStartRE.FindAllStringSubmatchIndex(content, -1) {
		if content[idx[2]:idx[3]] != ruleName {
			continue
		}
		argsBody, ok := extractParenBlock(content, idx[1])
		if !ok {
			continue
		}
		cleanedBody := stripHashComments(argsBody)
		if m := bazelNameAttrRE.FindStringSubmatch(cleanedBody); m != nil && m[1] != "" {
			candidates = append(candidates, candidate{name: m[1], body: cleanedBody})
		}
	}
	if len(candidates) == 0 {
		return "", false
	}
	if protoStem != "" {
		for _, c := range candidates {
			if c.name == protoStem ||
				strings.HasPrefix(c.name, protoStem+"_") ||
				strings.Contains(c.body, `":`+protoStem+`_`) ||
				strings.Contains(c.body, `':`+protoStem+`_`) ||
				strings.Contains(c.body, `":`+protoStem+`.proto"`) ||
				strings.Contains(c.body, `':`+protoStem+`.proto'`) {
				return c.name, true
			}
		}
	}
	return candidates[0].name, true
}

func hasTripleQuoteAt(s string, i int, quote byte) bool {
	return i+2 < len(s) && s[i] == quote && s[i+1] == quote && s[i+2] == quote
}

func stripHashComments(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	var quote byte
	triple := false
	escaped := false
	inComment := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inComment {
			if c == '\n' {
				inComment = false
				b.WriteByte('\n')
			}
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
				if triple {
					writeMaskedProtoChar(&b, c)
				} else {
					b.WriteByte(c)
				}
				continue
			}
			if c == '\\' {
				escaped = true
				if triple {
					b.WriteByte(' ')
				} else {
					b.WriteByte(c)
				}
				continue
			}
			if triple {
				if c == quote && hasTripleQuoteAt(s, i, quote) {
					b.WriteByte(quote)
					b.WriteByte(quote)
					b.WriteByte(quote)
					i += 2
					quote = 0
					triple = false
					continue
				}
				writeMaskedProtoChar(&b, c)
				continue
			}
			b.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '#':
			inComment = true
		case '"', '\'':
			b.WriteByte(c)
			quote = c
			if hasTripleQuoteAt(s, i, c) {
				b.WriteByte(s[i+1])
				b.WriteByte(s[i+2])
				i += 2
				triple = true
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// extractParenBlock returns the substring after an opening '(' at startIdx up
// to its matching ')', ignoring parentheses inside comments and string literals
// (including Python/Starlark triple-quoted strings).
func extractParenBlock(s string, startIdx int) (string, bool) {
	depth := 1
	var quote byte
	triple := false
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
			if triple {
				if c == quote && hasTripleQuoteAt(s, i, quote) {
					i += 2
					quote = 0
					triple = false
				}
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
			if hasTripleQuoteAt(s, i, c) {
				i += 2
				triple = true
			}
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
