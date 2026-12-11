// Copyright 2025 Google LLC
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

// Package dart implements a native Dart code generator.
package dart

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/iancoleman/strcase"
)

const (
	httpImport          = "package:http/http.dart as http"
	serviceClientImport = "package:google_cloud_rpc/service_client.dart"
	retryImport         = "package:google_cloud_rpc/retry.dart"
	encodingImport      = "package:google_cloud_protobuf/src/encoding.dart"
	protobufImport      = "package:google_cloud_protobuf/protobuf.dart"
)

var needsCtorValidation = map[string]string{
	".google.protobuf.Duration":  "",
	".google.protobuf.Timestamp": "",
}

// usesCustomEncoding needs to be kept in sync with
// generated/google_cloud_protobuf/lib/src/protobuf.p.dart in
// googleapis/google-cloud-dart. Each listed type delegates fromJson/toJson to
// a `_<CodecName>Helper` class (e.g., `_WktDurationHelper`).
var usesCustomEncoding = map[string]string{
	".google.protobuf.BoolValue":   "",
	".google.protobuf.BytesValue":  "",
	".google.protobuf.DoubleValue": "",
	".google.protobuf.Duration":    "",
	".google.protobuf.FieldMask":   "",
	".google.protobuf.FloatValue":  "",
	".google.protobuf.Int32Value":  "",
	".google.protobuf.Int64Value":  "",
	".google.protobuf.ListValue":   "",
	".google.protobuf.NullValue":   "",
	".google.protobuf.StringValue": "",
	".google.protobuf.Struct":      "",
	".google.protobuf.Timestamp":   "",
	".google.protobuf.UInt32Value": "",
	".google.protobuf.UInt64Value": "",
	".google.protobuf.Value":       "",
}

// canHaveNullJsonSerialization indicates whether the message type's serialized
// JSON can be `null`.
var canHaveNullJsonSerialization = map[string]bool{
	".google.protobuf.NullValue": true,
	".google.protobuf.Value":     true,
}

const (
	// wellKnownProtobufPackage is the protobuf package for well-known types.
	wellKnownProtobufPackage = "google.protobuf"

	// wktPrefix is prepended to top-level messages and enums in google.protobuf.
	wktPrefix = "Wkt"

	// nestedMessageChar is used to concatenate a message and a child message.
	nestedMessageChar = "_"

	// nestedEnumChar is used to concatenate a message and a child enum.
	nestedEnumChar = "_"

	// deconflictChar is appended to a name to avoid conflicting with a Dart identifier.
	deconflictChar = "$"
)

// reservedNames is a blocklist of Dart reserved words.
//
// This blocklist includes words that can never be used as an identifier as well
// as a few that could be used depending on context. We can add additional
// context keywords as we discover conflicts.
//
// See also https://dart.dev/language/keywords.
var reservedNames = map[string]string{
	"assert":   "",
	"await":    "",
	"break":    "",
	"case":     "",
	"catch":    "",
	"class":    "",
	"const":    "",
	"continue": "",
	"default":  "",
	"do":       "",
	"else":     "",
	"enum":     "",
	"extends":  "",
	"false":    "",
	"final":    "",
	"finally":  "",
	"for":      "",
	"Function": "",
	"if":       "",
	"in":       "",
	"is":       "",
	"new":      "",
	"null":     "",
	"rethrow":  "",
	"return":   "",
	"super":    "",
	"switch":   "",
	"this":     "",
	"throw":    "",
	"true":     "",
	"try":      "",
	"var":      "",
	"void":     "",
	"while":    "",
	"with":     "",
	"yield":    "",

	// Names from dart:core to avoid.
	"bool":     "",
	"double":   "",
	"Duration": "",
}

func messageName(m *api.Message) string {
	name := strcase.ToCamel(m.Name())
	if m.Parent() != nil {
		return messageName(m.Parent()) + nestedMessageChar + name
	}
	return topLevelTypeName(m.Package(), name)
}

func qualifiedName(m *api.Message) string {
	// Convert '.google.protobuf.Duration' to 'google.protobuf.Duration'.
	return strings.TrimPrefix(m.ID(), ".")
}

func fieldName(field *api.Field) string {
	name := strcase.ToLowerCamel(field.Name())
	if _, hasConflict := reservedNames[name]; hasConflict {
		name = name + deconflictChar
	}
	return name
}

func enumName(e *api.Enum) string {
	name := strcase.ToCamel(e.Name())
	if e.Parent() != nil {
		return messageName(e.Parent()) + nestedEnumChar + name
	}
	return topLevelTypeName(e.Package(), name)
}

func topLevelTypeName(pkg, name string) string {
	if pkg == wellKnownProtobufPackage {
		name = wktPrefix + name
	}
	// For top-most symbols, check for conflicts with reserved names.
	if _, hasConflict := reservedNames[name]; hasConflict {
		return name + deconflictChar
	}
	return name
}

func httpPathFmt(pathInfo *api.PathInfo) string {
	var builder strings.Builder
	t := pathInfo.Bindings()[0].PathTemplate()
	for _, segment := range t.Segments() {
		switch {
		case segment.Literal() != "":
			builder.WriteString("/")
			builder.WriteString(segment.Literal())
		case segment.Variable() != nil:
			// Form '${encodePathVariable(request.foo!.bar!.baz, multiSegment: false)}'.
			//
			// `Uri.replace(path:)` expects an encoded path, so the value must
			// be percent-encoded: otherwise `%2F` or `..` in a value would
			// address another resource.
			builder.WriteString("/${encodePathVariable(request")
			deref := "."
			for _, f := range segment.Variable().FieldPath() {
				builder.WriteString(deref)
				builder.WriteString(strcase.ToLowerCamel(f))
				deref = "!."
			}
			fmt.Fprintf(&builder, ", multiSegment: %t)}", isMultiSegment(segment.Variable()))
		}
	}
	if t.Verb() != "" {
		builder.WriteString(":")
		builder.WriteString(t.Verb())
	}

	return builder.String()
}

// isMultiSegment returns whether a path variable can span several URL path
// segments, such as `{name=projects/*/secrets/*}` or `{name=**}`, rather than
// exactly one, such as `{name}` or `{name=*}`. A variable without segments is
// `{name}`, with its `*` implied.
//
// See the rules for path variables in `google/api/http.proto`.
func isMultiSegment(v *api.PathVariable) bool {
	segments := v.Segments()
	return len(segments) > 1 || (len(segments) == 1 && segments[0] == api.MultiSegmentWildcard)
}

// commentRefsRegex matches Google API documentation reference links; it supports
// both regular references as well as implit references.
//
// - `[Code][google.rpc.Code]`
// - `[google.rpc.Code][]`.
var commentRefsRegex = regexp.MustCompile(`\[([\w\d\._]+)\]\[([\d\w\._]*)\]`)

func formatDocComments(documentation string, _ *api.API) []string {
	lines := strings.Split(documentation, "\n")

	// Remove trailing whitespace.
	for i, line := range lines {
		lines[i] = strings.TrimRightFunc(line, unicode.IsSpace)
	}

	// Re-write Google API doc references to code formatted text.
	// TODO(#1575): Instead, resolve and insert dartdoc style references.
	for i, line := range lines {
		lines[i] = commentRefsRegex.ReplaceAllString(line, "`$1`")
	}

	// Remove trailing blank lines.
	for len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}

	// Convert to dartdoc format.
	for i, line := range lines {
		if len(line) == 0 {
			lines[i] = "///"
		} else {
			lines[i] = "/// " + line
		}
	}

	return lines
}

func packageName(api *api.API, packageNameOverride string) string {
	if len(packageNameOverride) > 0 {
		return packageNameOverride
	}

	// Convert 'google.protobuf' to 'google_cloud_protobuf' and
	// 'google.cloud.language.v2' to 'google_cloud_language_v2.
	packageName := api.PackageName()
	packageName = strings.TrimPrefix(packageName, "google.cloud.")
	packageName = strings.TrimPrefix(packageName, "google.")
	return "google_cloud_" + strings.ReplaceAll(packageName, ".", "_")
}

func shouldGenerateMethod(m *api.Method) bool {
	// Ignore methods without HTTP annotations; we cannot generate working RPCs
	// for them.
	// TODO(#499) Switch to explicitly excluding such functions.
	if m.ClientSideStreaming() || m.PathInfo() == nil {
		return false
	}
	bindings := m.PathInfo().Bindings()
	if len(bindings) == 0 {
		return false
	}
	return bindings[0].PathTemplate() != nil
}

func formatDirectory(ctx context.Context, dir string) error {
	if err := command.Run(ctx, "dart", "format", dir); err != nil {
		return fmt.Errorf("got an error trying to run `dart format`; perhaps try https://dart.dev/get-dart (%w)", err)
	}
	return nil
}
