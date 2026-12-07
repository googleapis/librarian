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
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

const (
	// protoLineLength is the target column width for wrapped comment lines.
	protoLineLength = 80
	// protoIndentWidth is the number of spaces per indentation level in proto files.
	protoIndentWidth = 2
	// protoCommentPrefixLen is the length of "// ".
	protoCommentPrefixLen = 3
)

var relativeDocLinkRe = regexp.MustCompile(`\]\(/([a-zA-Z0-9_#/-]+)\)`)

// keyValue holds a name and description pair for comment list formatting.
type keyValue struct {
	Key   string
	Value string
}

// ProtoFileAnnotation holds the template view model for a single generated .proto file.
type ProtoFileAnnotation struct {
	RelPath              string
	CopyrightYear        string
	BoilerPlate          []string
	DiscoveryDocumentURL string
	Revision             string
	Package              string
	Imports              []string
	Messages             []*MessageAnnotation
}

type codec struct {
	copyrightYear        string
	boilerPlate          []string
	discoveryDocumentURL string
	operationServices    []string
}

func newCodec(cfg *Config) *codec {
	if cfg == nil {
		cfg = &Config{}
	}
	return &codec{
		copyrightYear:        cfg.CopyrightYear,
		boilerPlate:          protoBoilerPlate(),
		discoveryDocumentURL: cfg.DiscoveryDocumentURL,
		operationServices:    slices.Clone(cfg.OperationServices),
	}
}

// protoBoilerPlate builds the Apache 2.0 license lines from license.HeaderBulk,
// using a 6-space URL indent for byte-for-byte parity with google-cloud-cpp.
func protoBoilerPlate() []string {
	bulk := license.HeaderBulk()
	lines := make([]string, len(bulk))
	for i, line := range bulk {
		if strings.Contains(line, "https://www.apache.org/licenses/LICENSE-2.0") {
			lines[i] = "      https://www.apache.org/licenses/LICENSE-2.0"
		} else {
			lines[i] = line
		}
	}
	return lines
}

// camelCaseToSnakeCase converts a camelCase or PascalCase identifier to
// snake_case, normalizing "big_query" to "bigquery".
func camelCaseToSnakeCase(input string) string {
	var out strings.Builder
	out.Grow(len(input) + 4)
	for i := range len(input) {
		c := input[i]
		lower := asciiLower(c)
		if c != '_' && i+2 < len(input) && isASCIIUpper(input[i+1]) && isASCIILower(input[i+2]) {
			out.WriteByte(lower)
			out.WriteByte('_')
			continue
		}
		if c != '_' && i+1 < len(input) && (isASCIILower(c) || isASCIIDigit(c)) && isASCIIUpper(input[i+1]) {
			out.WriteByte(lower)
			out.WriteByte('_')
			continue
		}
		out.WriteByte(lower)
	}
	return strings.ReplaceAll(out.String(), "big_query", "bigquery")
}

// capitalizeFirstLetter uppercases the first ASCII byte of s.
func capitalizeFirstLetter(s string) string {
	if s == "" {
		return ""
	}
	if isASCIILower(s[0]) {
		return string(s[0]-('a'-'A')) + s[1:]
	}
	return s
}

// formatHeaderIncludeGuard formats the C++ include guard macro for relPath.
func formatHeaderIncludeGuard(relPath string) string {
	s := "GOOGLE_CLOUD_CPP_" + relPath
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, ".", "_")
	return strings.ToUpper(s)
}

// formatURLPath formats an api.PathTemplate into a google.api.http URL path.
func formatURLPath(tmpl *api.PathTemplate) (string, error) {
	if tmpl == nil {
		return "", fmt.Errorf("missing path template")
	}
	segments := tmpl.Segments()
	if len(segments) == 0 {
		return "", fmt.Errorf("empty path template")
	}
	parts := make([]string, 0, len(segments))
	for _, seg := range segments {
		if v := seg.Variable(); v != nil {
			name := camelCaseToSnakeCase(strings.Join(v.FieldPath(), "."))
			if v.AllowReserved() {
				parts = append(parts, "{"+name+"=**}")
			} else {
				parts = append(parts, "{"+name+"}")
			}
			continue
		}
		parts = append(parts, seg.Literal())
	}
	urlPath := "/" + strings.Join(parts, "/")
	if verb := tmpl.Verb(); verb != "" {
		urlPath += ":" + verb
	}
	return urlPath, nil
}

// rewriteRelativeLinks rewrites root-relative markdown links to cloud.google.com URLs.
func rewriteRelativeLinks(s string) string {
	return relativeDocLinkRe.ReplaceAllString(s, "](https://cloud.google.com/$1)")
}

// formatDocDescription prepares a Discovery documentation string for comment wrapping.
func formatDocDescription(s string) string {
	return rewriteRelativeLinks(s)
}

// formatCommentBlock wraps comment text to fit within 80 columns at indentLevel
// and returns comment content lines without the leading "// " prefix.
func formatCommentBlock(comment string, indentLevel int) []string {
	if comment == "" {
		return nil
	}
	width := max(protoLineLength-(indentLevel*protoIndentWidth+protoCommentPrefixLen), 1)
	comment = strings.TrimSuffix(comment, "\n")
	paragraphs := strings.Split(comment, "\n")
	var lines []string
	for _, paragraph := range paragraphs {
		if paragraph == "" {
			lines = append(lines, "")
			continue
		}
		for start := 0; start < len(paragraph); {
			boundary := start + width
			var end int
			if boundary < len(paragraph) {
				end = strings.LastIndexByte(paragraph[:boundary+1], ' ')
				if end == -1 || end < start {
					if idx := strings.IndexByte(paragraph[boundary:], ' '); idx != -1 {
						end = boundary + idx
					} else {
						end = len(paragraph)
					}
				}
			} else {
				end = len(paragraph)
			}
			lines = append(lines, strings.TrimRight(paragraph[start:end], " \t"))
			next := end
			for next < len(paragraph) && paragraph[next] == ' ' {
				next++
			}
			start = next
		}
	}
	return lines
}

// formatCommentKeyValueList formats key/description pairs as wrapped comment lines.
func formatCommentKeyValueList(entries []keyValue, indentLevel int) []string {
	var lines []string
	for _, entry := range entries {
		text := entry.Key + ":"
		if entry.Value != "" {
			text += " " + entry.Value
		}
		lines = append(lines, formatCommentBlock(text, indentLevel)...)
	}
	return lines
}

func commonPackageName(product, version string) string {
	return fmt.Sprintf("google.cloud.cpp.%s.%s", product, version)
}

func resourcePackageName(product, resourceName, version string) string {
	return fmt.Sprintf("google.cloud.cpp.%s.%s.%s",
		camelCaseToSnakeCase(product), camelCaseToSnakeCase(resourceName), version)
}

func serviceProtoRelPath(product, resourceName, version string) string {
	snake := camelCaseToSnakeCase(resourceName)
	return path.Join("google", "cloud", product, snake, version, snake+".proto")
}

func commonProtoRelPath(product, version string, index int) string {
	return path.Join("google", "cloud", product, version, "internal", fmt.Sprintf("common_%03d.proto", index))
}

func exportHeaderRelPath(product, resourceName, version string) string {
	snake := camelCaseToSnakeCase(resourceName)
	return path.Join("google", "cloud", product, snake, version, snake+"_proto_export.h")
}

func validateModelMetadata(model *api.API) error {
	if model == nil {
		return fmt.Errorf("model is required")
	}
	if err := validatePathSegment("API name", model.Name()); err != nil {
		return err
	}
	if err := validatePathSegment("API version", model.Version()); err != nil {
		return err
	}
	for _, svc := range model.Services() {
		if err := validatePathSegment("service name", svc.Name()); err != nil {
			return err
		}
		if svc.DefaultHost() == "" {
			return fmt.Errorf("service %q is missing default_host", svc.Name())
		}
	}
	return nil
}

func validatePathSegment(label, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", label)
	}
	if value == "." || value == ".." || strings.ContainsAny(value, `/\`) {
		return fmt.Errorf("invalid %s %q: must be a clean path segment", label, value)
	}
	return nil
}

func isASCIIUpper(b byte) bool { return b >= 'A' && b <= 'Z' }
func isASCIILower(b byte) bool { return b >= 'a' && b <= 'z' }
func isASCIIDigit(b byte) bool { return b >= '0' && b <= '9' }

func asciiLower(b byte) byte {
	if isASCIIUpper(b) {
		return b + ('a' - 'A')
	}
	return b
}
