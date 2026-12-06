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
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

var (
	errInvalidPathTemplate = errors.New("invalid HTTP path template")
	errUnsupportedHTTPVerb = errors.New("unsupported HTTP verb")

	apiVersionPattern = regexp.MustCompile(`^v\d+(?:(?:alpha|beta|p\d+(?:alpha|beta))\d*)?$`)
)

const (
	httpLiteralValidChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~%!$&'()*+,;="
	httpIdentStartChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	httpIdentValidChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_"
)

type pathSegmentKind int

const (
	pathSegmentLiteral pathSegmentKind = iota
	pathSegmentMatch
	pathSegmentMatchRecursive
	pathSegmentVariable
)

type pathSegment struct {
	Kind      pathSegmentKind
	Literal   string
	FieldPath string
	Segments  []pathSegment
}

type parsedPathTemplate struct {
	Segments []pathSegment
	Verb     string
}

type restPathPieceKind int

const (
	restPathLiteral restPathPieceKind = iota
	restPathAPIVersion
	restPathSingleSegmentVar
	restPathMultiSegmentVar
)

type restPathPiece struct {
	Kind          restPathPieceKind
	Literal       string
	FieldPath     string
	AccessorChain []string
}

type httpFieldSubstitution struct {
	FieldPath        string
	EncodedFieldPath string
	Pattern          string
	AccessorChain    []string
}

type httpExtensionInfo struct {
	Verb               string
	URLPath            string
	Body               string
	FieldSubstitutions []httpFieldSubstitution
	RestPathPieces     []restPathPiece
	RestPathVerb       string
}

type queryParamKind int

const (
	queryParamString queryParamKind = iota
	queryParamBool
	queryParamNumeric
)

type queryParameter struct {
	Name          string
	AccessorName  string
	Kind          queryParamKind
	CheckPresence bool
	IsWrapper     bool
}

var supportedWrapperQueryParamKinds = map[string]queryParamKind{
	"google.protobuf.BoolValue":   queryParamBool,
	"google.protobuf.DoubleValue": queryParamNumeric,
	"google.protobuf.FloatValue":  queryParamNumeric,
	"google.protobuf.Int32Value":  queryParamNumeric,
	"google.protobuf.Int64Value":  queryParamNumeric,
	"google.protobuf.StringValue": queryParamString,
	"google.protobuf.UInt32Value": queryParamNumeric,
	"google.protobuf.UInt64Value": queryParamNumeric,
}

func isStreaming(method *api.Method) bool {
	return method != nil && (method.ClientSideStreaming() || method.ServerSideStreaming())
}

func isStreamingRead(method *api.Method) bool {
	return method != nil && !method.ClientSideStreaming() && method.ServerSideStreaming()
}

func isStreamingWrite(method *api.Method) bool {
	return method != nil && method.ClientSideStreaming() && !method.ServerSideStreaming()
}

func isBidirStreaming(method *api.Method) bool {
	return method != nil && method.ClientSideStreaming() && method.ServerSideStreaming()
}

func isResponseTypeEmpty(method *api.Method) bool {
	return method != nil && method.OutputType() != nil &&
		protoFullName(method.OutputType().ID()) == "google.protobuf.Empty"
}

func parsePathTemplate(input string) (*parsedPathTemplate, error) {
	if len(input) == 0 || input[0] != '/' {
		return nil, makePathParseError(input, 0, " '/'")
	}
	segments, offset, err := parseTemplateSegments(input, 1, parseSegment)
	if err != nil {
		return nil, err
	}
	if offset == len(input) {
		return &parsedPathTemplate{Segments: segments}, nil
	}
	if input[offset] != ':' {
		return nil, makePathParseError(input, offset, " ':'")
	}
	verbSeg, end, err := parseLiteralSegment(input, offset+1)
	if err != nil {
		return nil, err
	}
	if end != len(input) {
		return nil, makePathParseError(input, end, " end of input")
	}
	return &parsedPathTemplate{
		Segments: segments,
		Verb:     verbSeg.Literal,
	}, nil
}

type segmentParser func(input string, offset int) (pathSegment, int, error)

func parseTemplateSegments(input string, offset int, parseOne segmentParser) ([]pathSegment, int, error) {
	var segments []pathSegment
	for offset != len(input) {
		seg, end, err := parseOne(input, offset)
		if err != nil {
			return nil, 0, err
		}
		segments = append(segments, seg)
		offset = end
		if offset == len(input) || input[offset] != '/' {
			break
		}
		offset++
	}
	if len(segments) == 0 {
		return nil, 0, makePathParseError(input, offset, " segment")
	}
	return segments, offset, nil
}

func parseSegment(input string, offset int) (pathSegment, int, error) {
	candidate := input[offset:]
	if strings.HasPrefix(candidate, "**") {
		return pathSegment{Kind: pathSegmentMatchRecursive}, offset + 2, nil
	}
	if strings.HasPrefix(candidate, "*") {
		return pathSegment{Kind: pathSegmentMatch}, offset + 1, nil
	}
	if strings.HasPrefix(candidate, "{") {
		return parseVariableSegment(input, offset)
	}
	return parseLiteralSegment(input, offset)
}

func parsePlainSegment(input string, offset int) (pathSegment, int, error) {
	candidate := input[offset:]
	if strings.HasPrefix(candidate, "**") {
		return pathSegment{Kind: pathSegmentMatchRecursive}, offset + 2, nil
	}
	if strings.HasPrefix(candidate, "*") {
		return pathSegment{Kind: pathSegmentMatch}, offset + 1, nil
	}
	if strings.HasPrefix(candidate, "{") {
		return pathSegment{}, 0, makePathParseError(input, offset, " literal")
	}
	return parseLiteralSegment(input, offset)
}

func parseLiteralSegment(input string, offset int) (pathSegment, int, error) {
	end := offset
	for end < len(input) && strings.IndexByte(httpLiteralValidChars, input[end]) >= 0 {
		end++
	}
	if end == offset {
		return pathSegment{}, 0, makePathParseError(input, offset, " non-empty literal")
	}
	return pathSegment{Kind: pathSegmentLiteral, Literal: input[offset:end]}, end, nil
}

func parseIdent(input string, offset int) (string, int, error) {
	if offset >= len(input) || strings.IndexByte(httpIdentStartChars, input[offset]) < 0 {
		return "", 0, makePathParseError(input, offset, " start of identifier")
	}
	end := offset + 1
	for end < len(input) && strings.IndexByte(httpIdentValidChars, input[end]) >= 0 {
		end++
	}
	return input[offset:end], end, nil
}

func parseFieldPath(input string, offset int) (string, int, error) {
	var parts []string
	for offset != len(input) {
		ident, end, err := parseIdent(input, offset)
		if err != nil {
			return "", 0, err
		}
		parts = append(parts, ident)
		offset = end
		if offset == len(input) || input[offset] != '.' {
			break
		}
		offset++
	}
	if len(parts) == 0 {
		return "", 0, makePathParseError(input, offset, " identifier")
	}
	return strings.Join(parts, "."), offset, nil
}

func parseVariableSegment(input string, offset int) (pathSegment, int, error) {
	fieldPath, end, err := parseFieldPath(input, offset+1)
	if err != nil {
		return pathSegment{}, 0, err
	}
	offset = end
	if offset == len(input) {
		return pathSegment{}, 0, makePathParseError(input, offset, " closing brace")
	}
	if input[offset] == '}' {
		return pathSegment{
			Kind:      pathSegmentVariable,
			FieldPath: fieldPath,
		}, offset + 1, nil
	}
	if input[offset] != '=' {
		return pathSegment{}, 0, makePathParseError(input, offset, " `=` or `}`")
	}
	subSegments, end, err := parseTemplateSegments(input, offset+1, parsePlainSegment)
	if err != nil {
		return pathSegment{}, 0, err
	}
	offset = end
	if offset == len(input) || input[offset] != '}' {
		return pathSegment{}, 0, makePathParseError(input, offset, " closing brace")
	}
	return pathSegment{
		Kind:      pathSegmentVariable,
		FieldPath: fieldPath,
		Segments:  subSegments,
	}, offset + 1, nil
}

func makePathParseError(input string, offset int, expected string) error {
	return fmt.Errorf("%w: expected%s at offset %d in %q", errInvalidPathTemplate, expected, offset, input)
}

func urlEncode(value string) string {
	const hexDigits = "0123456789ABCDEF"
	var out strings.Builder
	out.Grow(len(value))
	for i := range len(value) {
		c := value[i]
		if isURLUnreserved(c) {
			out.WriteByte(c)
		} else {
			out.WriteByte('%')
			out.WriteByte(hexDigits[(c>>4)&0xf])
			out.WriteByte(hexDigits[c&0xf])
		}
	}
	return out.String()
}

func isURLUnreserved(c byte) bool {
	return isUpperASCII(c) || isLowerASCII(c) || isDigitASCII(c) ||
		c == '-' || c == '.' || c == '_' || c == '~'
}

func apiVersionFromURLPattern(urlPattern string) string {
	for part := range strings.SplitSeq(urlPattern, "/") {
		if apiVersionPattern.MatchString(part) {
			return part
		}
	}
	return ""
}

func resolveFieldAccessorChain(msg *api.Message, fieldPath string) []string {
	if fieldPath == "" {
		return nil
	}
	parts := strings.Split(fieldPath, ".")
	chain := make([]string, 0, len(parts))
	cur := msg
	for _, part := range parts {
		if cur != nil {
			if field := findFieldByName(cur, part); field != nil {
				chain = append(chain, fieldAccessorName(field.Name()))
				cur = field.MessageType()
				continue
			}
			cur = nil
		}
		chain = append(chain, fieldAccessorName(part))
	}
	return chain
}

func isMultiSegmentVariable(seg pathSegment) bool {
	if len(seg.Segments) == 0 {
		return false
	}
	if len(seg.Segments) > 1 {
		return true
	}
	return seg.Segments[0].Kind == pathSegmentMatchRecursive
}

func formatPlainSegmentString(seg pathSegment) string {
	switch seg.Kind {
	case pathSegmentMatch:
		return "*"
	case pathSegmentMatchRecursive:
		return "**"
	case pathSegmentLiteral:
		return seg.Literal
	default:
		return ""
	}
}

func parseHTTPExtension(rule *api.RawHTTPRule, inputType *api.Message) (*httpExtensionInfo, error) {
	if rule == nil {
		return nil, nil
	}
	verb, err := normalizeHTTPVerb(rule.Verb)
	if err != nil {
		return nil, err
	}
	parsed, err := parsePathTemplate(rule.Path)
	if err != nil {
		return nil, err
	}
	info := &httpExtensionInfo{
		Verb:         verb,
		URLPath:      rule.Path,
		Body:         rule.Body,
		RestPathVerb: parsed.Verb,
	}
	apiVersion := apiVersionFromURLPattern(info.URLPath)
	for _, seg := range parsed.Segments {
		switch seg.Kind {
		case pathSegmentLiteral:
			kind := restPathLiteral
			if apiVersion != "" && seg.Literal == apiVersion {
				kind = restPathAPIVersion
			}
			info.RestPathPieces = append(info.RestPathPieces, restPathPiece{
				Kind:    kind,
				Literal: seg.Literal,
			})
		case pathSegmentVariable:
			pattern := seg.FieldPath
			if len(seg.Segments) > 0 {
				parts := make([]string, len(seg.Segments))
				for i, sub := range seg.Segments {
					parts[i] = formatPlainSegmentString(sub)
				}
				pattern = strings.Join(parts, "/")
			}
			chain := resolveFieldAccessorChain(inputType, seg.FieldPath)
			info.FieldSubstitutions = append(info.FieldSubstitutions, httpFieldSubstitution{
				FieldPath:        seg.FieldPath,
				EncodedFieldPath: urlEncode(seg.FieldPath),
				Pattern:          pattern,
				AccessorChain:    chain,
			})
			pieceKind := restPathSingleSegmentVar
			if isMultiSegmentVariable(seg) {
				pieceKind = restPathMultiSegmentVar
			}
			info.RestPathPieces = append(info.RestPathPieces, restPathPiece{
				Kind:          pieceKind,
				FieldPath:     seg.FieldPath,
				AccessorChain: chain,
			})
		}
	}
	return info, nil
}

func normalizeHTTPVerb(raw string) (string, error) {
	switch strings.ToLower(raw) {
	case "get":
		return "Get", nil
	case "put":
		return "Put", nil
	case "post":
		return "Post", nil
	case "delete":
		return "Delete", nil
	case "patch":
		return "Patch", nil
	default:
		return "", fmt.Errorf("%w: %q", errUnsupportedHTTPVerb, raw)
	}
}

func determineQueryParameter(field *api.Field) *queryParameter {
	if field == nil || field.Repeated() || field.Map() || field.Deprecated() {
		return nil
	}
	// Matches http_option_utils.cc: skip return_partial_success on
	// google.longrunning.ListOperationsRequest for REST transport.
	if field.Name() == "return_partial_success" &&
		field.Parent() != nil &&
		protoFullName(field.Parent().ID()) == "google.longrunning.ListOperationsRequest" {
		return nil
	}
	switch field.Typez() {
	case api.TypezMessage, api.TypezGroup:
		msgFullName := ""
		if field.MessageType() != nil {
			msgFullName = protoFullName(field.MessageType().ID())
		} else {
			msgFullName = protoFullName(field.TypezID())
		}
		kind, ok := supportedWrapperQueryParamKinds[msgFullName]
		if !ok {
			return nil
		}
		return &queryParameter{
			Name:          field.Name(),
			AccessorName:  fieldAccessorName(field.Name()),
			Kind:          kind,
			CheckPresence: true,
			IsWrapper:     true,
		}
	case api.TypezString, api.TypezBytes:
		return &queryParameter{
			Name:         field.Name(),
			AccessorName: fieldAccessorName(field.Name()),
			Kind:         queryParamString,
		}
	case api.TypezBool:
		return &queryParameter{
			Name:         field.Name(),
			AccessorName: fieldAccessorName(field.Name()),
			Kind:         queryParamBool,
		}
	default:
		return &queryParameter{
			Name:         field.Name(),
			AccessorName: fieldAccessorName(field.Name()),
			Kind:         queryParamNumeric,
		}
	}
}

func determineQueryParameters(method *api.Method, info *httpExtensionInfo) []queryParameter {
	if method == nil || method.InputType() == nil || info == nil || info.Body == "*" {
		return nil
	}
	excluded := make(map[string]bool, len(info.FieldSubstitutions))
	for _, sub := range info.FieldSubstitutions {
		if sub.FieldPath != "" && !strings.Contains(sub.FieldPath, ".") {
			excluded[sub.FieldPath] = true
		}
	}
	var params []queryParameter
	for _, field := range method.InputType().Fields() {
		if excluded[field.Name()] {
			continue
		}
		if qp := determineQueryParameter(field); qp != nil {
			params = append(params, *qp)
		}
	}
	return params
}

func determineRequestResource(request *api.Message, body string) string {
	if request == nil {
		return ""
	}
	var fieldName string
	if body != "" {
		for _, field := range request.Fields() {
			if field.Name() == body {
				fieldName = fieldAccessorName(field.Name())
			}
		}
	}
	if fieldName == "" {
		for _, field := range request.Fields() {
			if field.JSONName() == "__json_request_body" {
				fieldName = fieldAccessorName(field.Name())
			}
		}
	}
	return fieldName
}

func isKnownIdempotentMethod(method *api.Method) bool {
	if method == nil || method.InputType() == nil || method.OutputType() == nil {
		return false
	}
	inName := protoFullName(method.InputType().ID())
	outName := protoFullName(method.OutputType().ID())
	if method.Name() == "GetIamPolicy" &&
		inName == "google.iam.v1.GetIamPolicyRequest" &&
		outName == "google.iam.v1.Policy" {
		return true
	}
	return method.Name() == "TestIamPermissions" &&
		inName == "google.iam.v1.TestIamPermissionsRequest" &&
		outName == "google.iam.v1.TestIamPermissionsResponse"
}

func effectiveHTTPRule(method *api.Method) *api.RawHTTPRule {
	if method == nil {
		return nil
	}
	if rule := method.RawHTTP(); rule != nil {
		return rule
	}
	return method.ProtoRawHTTP()
}

func defaultIdempotency(method *api.Method) string {
	if isKnownIdempotentMethod(method) {
		return "kIdempotent"
	}
	if rule := effectiveHTTPRule(method); rule != nil {
		switch strings.ToLower(rule.Verb) {
		case "get", "put":
			return "kIdempotent"
		}
	}
	return "kNonIdempotent"
}
