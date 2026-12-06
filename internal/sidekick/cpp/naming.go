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

var headerGuardReplacer = strings.NewReplacer("/", "_", ".", "_")

// cppKeywords matches protobuf v35.1 src/google/protobuf/compiler/cpp/helpers.cc
// kKeywordList.
var cppKeywords = map[string]bool{
	"alignas":          true,
	"alignof":          true,
	"and":              true,
	"and_eq":           true,
	"asm":              true,
	"assert":           true,
	"auto":             true,
	"bitand":           true,
	"bitor":            true,
	"bool":             true,
	"break":            true,
	"case":             true,
	"catch":            true,
	"char":             true,
	"char8_t":          true,
	"char16_t":         true,
	"char32_t":         true,
	"class":            true,
	"co_await":         true,
	"co_return":        true,
	"co_yield":         true,
	"compl":            true,
	"concept":          true,
	"const":            true,
	"const_cast":       true,
	"consteval":        true,
	"constexpr":        true,
	"constinit":        true,
	"continue":         true,
	"decltype":         true,
	"default":          true,
	"delete":           true,
	"do":               true,
	"double":           true,
	"dynamic_cast":     true,
	"else":             true,
	"enum":             true,
	"explicit":         true,
	"export":           true,
	"extern":           true,
	"false":            true,
	"float":            true,
	"for":              true,
	"friend":           true,
	"goto":             true,
	"if":               true,
	"inline":           true,
	"int":              true,
	"long":             true,
	"mutable":          true,
	"namespace":        true,
	"new":              true,
	"noexcept":         true,
	"not":              true,
	"not_eq":           true,
	"nullptr":          true,
	"operator":         true,
	"or":               true,
	"or_eq":            true,
	"private":          true,
	"protected":        true,
	"public":           true,
	"register":         true,
	"reinterpret_cast": true,
	"requires":         true,
	"return":           true,
	"short":            true,
	"signed":           true,
	"sizeof":           true,
	"static":           true,
	"static_assert":    true,
	"static_cast":      true,
	"struct":           true,
	"switch":           true,
	"template":         true,
	"this":             true,
	"thread_local":     true,
	"throw":            true,
	"true":             true,
	"try":              true,
	"typedef":          true,
	"typeid":           true,
	"typename":         true,
	"union":            true,
	"unsigned":         true,
	"using":            true,
	"virtual":          true,
	"void":             true,
	"volatile":         true,
	"wchar_t":          true,
	"while":            true,
	"xor":              true,
	"xor_eq":           true,
}

// cppMessageNullaryMethods matches protobuf v35.1 MessageKnownNullaryMethodsSnakeCase
// used by FieldName() when resolving member accessor collisions.
var cppMessageNullaryMethods = map[string]bool{
	"unknown_fields":         true,
	"mutable_unknown_fields": true,
	"descriptor":             true,
	"default_instance":       true,
}

type productPathParts struct {
	Prefix              string
	LibraryName         string
	ServiceSubdirectory string
}

type cppNamespaces struct {
	Public       string
	OptionsGroup string
}

func (n cppNamespaces) Internal() string {
	if n.Public == "" {
		return ""
	}
	return n.Public + "_internal"
}

func (n cppNamespaces) Mocks() string {
	if n.Public == "" {
		return ""
	}
	return n.Public + "_mocks"
}

func camelCaseToSnakeCase(input string, acronyms ...string) string {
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
	result := out.String()
	for _, acronym := range acronyms {
		if acronym == "" {
			continue
		}
		snakeAcronym := camelCaseToSnakeCase(acronym)
		lowerAcronym := toLowerASCIIString(acronym)
		if snakeAcronym != "" && snakeAcronym != lowerAcronym {
			result = strings.ReplaceAll(result, snakeAcronym, lowerAcronym)
		}
	}
	return result
}

func serviceNameToFilePath(serviceName string, acronyms ...string) string {
	components := strings.Split(serviceName, ".")
	last := components[len(components)-1]
	if last != "Service" {
		components[len(components)-1] = strings.TrimSuffix(last, "Service")
	}
	for i, comp := range components {
		components[i] = camelCaseToSnakeCase(comp, acronyms...)
	}
	return strings.Join(components, "/")
}

func formatHeaderIncludeGuard(headerPath string) string {
	return strings.ToUpper(headerGuardReplacer.Replace("GOOGLE_CLOUD_CPP_" + headerPath))
}

func splitPathParts(p string) []string {
	rawParts := strings.Split(p, "/")
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

func parseProductPath(productPath, namespaceRoot string) productPathParts {
	parts := splitPathParts(productPath)
	if len(parts) == 0 {
		return productPathParts{}
	}
	makeResult := func(idx int) productPathParts {
		return productPathParts{
			Prefix:              strings.Join(parts[:idx], "/"),
			LibraryName:         parts[idx],
			ServiceSubdirectory: strings.Join(parts[idx+1:], "/"),
		}
	}
	if rootParts := splitPathParts(namespaceRoot); len(rootParts) > 0 &&
		len(parts) > len(rootParts) &&
		slices.Equal(parts[:len(rootParts)], rootParts) {
		return makeResult(len(rootParts))
	}
	if len(parts) > 2 && parts[0] == "google" && parts[1] == "cloud" {
		return makeResult(2)
	}
	return makeResult(len(parts) - 1)
}

func buildNamespaces(productPath, namespaceRoot string) cppNamespaces {
	parsed := parseProductPath(productPath, namespaceRoot)
	if parsed.LibraryName == "" {
		return cppNamespaces{}
	}
	subdir := ""
	if parsed.ServiceSubdirectory != "" {
		subdir = parsed.ServiceSubdirectory + "/"
	}
	base := strings.TrimSuffix(parsed.LibraryName+"/"+subdir, "/")
	base = strings.ReplaceAll(base, "/", "_")
	libraryPath := path.Join(parsed.Prefix, parsed.LibraryName)
	optionsGroup := strings.ReplaceAll(libraryPath, "/", "-") + "-options"
	return cppNamespaces{
		Public:       base,
		OptionsGroup: optionsGroup,
	}
}

func protoFullName(id string) string {
	return strings.TrimPrefix(id, ".")
}

func protoNameToCppName(protoName string) string {
	return strings.ReplaceAll(protoFullName(protoName), ".", "::")
}

func protoFileToHeaderPath(protoFile string, grpc bool) string {
	if protoFile == "" {
		return ""
	}
	base := strings.TrimSuffix(protoFile, ".proto")
	if grpc {
		return base + ".grpc.pb.h"
	}
	return base + ".pb.h"
}

func cppTypeToString(field *api.Field) string {
	if field == nil {
		return ""
	}
	switch field.Typez() {
	case api.TypezInt32, api.TypezSfixed32, api.TypezSint32:
		return "std::int32_t"
	case api.TypezInt64, api.TypezSfixed64, api.TypezSint64:
		return "std::int64_t"
	case api.TypezUint32, api.TypezFixed32:
		return "std::uint32_t"
	case api.TypezUint64, api.TypezFixed64:
		return "std::uint64_t"
	case api.TypezDouble:
		return "double"
	case api.TypezFloat:
		return "float"
	case api.TypezBool:
		return "bool"
	case api.TypezString, api.TypezBytes:
		return "std::string"
	case api.TypezEnum:
		if field.EnumType() != nil {
			return protoNameToCppName(field.EnumType().ID())
		}
		return protoNameToCppName(field.TypezID())
	case api.TypezMessage, api.TypezGroup:
		if field.MessageType() != nil {
			return protoNameToCppName(field.MessageType().ID())
		}
		return protoNameToCppName(field.TypezID())
	case api.TypezMap:
		if field.MapType() != nil {
			return protoNameToCppName(field.MapType().ID())
		}
		return protoNameToCppName(field.TypezID())
	default:
		return ""
	}
}

func cppSignatureParamType(field *api.Field) string {
	if field == nil {
		return ""
	}
	if field.Map() && field.MapType() != nil {
		return "std::map<" + cppTypeToString(field.MapType().Key()) + ", " + cppTypeToString(field.MapType().Value()) + "> const&"
	}
	if field.Repeated() {
		return "std::vector<" + cppTypeToString(field) + "> const&"
	}
	switch field.Typez() {
	case api.TypezMessage, api.TypezGroup, api.TypezString, api.TypezBytes:
		return cppTypeToString(field) + " const&"
	default:
		return cppTypeToString(field)
	}
}

func fieldAccessorName(fieldName string) string {
	lower := toLowerASCIIString(fieldName)
	if cppKeywords[lower] || cppMessageNullaryMethods[lower] {
		return lower + "_"
	}
	return lower
}

func isOmittedRPC(omittedRPCs []string, serviceName, methodName string) bool {
	qualified := serviceName + "." + methodName
	return slices.ContainsFunc(omittedRPCs, func(entry string) bool {
		return entry == methodName || entry == qualified
	})
}

func isOmittedMethodSignature(omittedRPCs []string, serviceName, methodName string, paramTypes []string) bool {
	qualified := serviceName + "." + methodName
	sig := methodName + "(" + strings.Join(paramTypes, ", ") + ")"
	qualifiedSig := serviceName + "." + sig
	return slices.ContainsFunc(omittedRPCs, func(entry string) bool {
		return entry == methodName || entry == qualified || entry == sig || entry == qualifiedSig
	})
}

func retryableStatusCodesForService(codes []string, serviceName string) []string {
	if len(codes) == 0 {
		return nil
	}
	sorted := slices.Clone(codes)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)
	var out []string
	for _, entry := range sorted {
		if entry == "" {
			continue
		}
		first, second, hasDot := strings.Cut(entry, ".")
		if !hasDot {
			out = append(out, first)
			continue
		}
		if first == serviceName && second != "" {
			out = append(out, second)
		}
	}
	return out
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

func toLowerASCIIString(s string) string {
	var out strings.Builder
	out.Grow(len(s))
	for i := range len(s) {
		out.WriteByte(toLowerASCII(s[i]))
	}
	return out.String()
}
