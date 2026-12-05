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
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

const maxParameterCommentNewlines = 20

var commentReferencePattern = regexp.MustCompile(`\]\[([a-z_]+\.[a-zA-Z0-9_\.]+)\]`)

type commentReference struct {
	Symbol      string
	File        string
	Line        int
	IsDiscovery bool
}

type classComments struct {
	Lines      []string
	References []commentReference
}

type parameterComment struct {
	Name              string
	FirstLine         string
	ContinuationLines []string
	Truncated         bool
	InputTypeName     string
	InputTypeFullName string
	RawText           string
}

type methodComments struct {
	Deprecated bool
	Lines      []string
	Parameters []parameterComment
	References []commentReference
}

func applyCommentSubstitutions(text string, subs []*config.CppCommentSubstitution) string {
	for _, sub := range subs {
		if sub == nil || sub.Target == "" {
			continue
		}
		text = strings.ReplaceAll(text, sub.Target, sub.Replacement)
	}
	return text
}

func formatDoxygenLink(fullName, sourceFile string, sourceLine int) string {
	return "@googleapis_link{" + protoNameToCppName(fullName) + "," + sourceFile + "#L" + strconv.Itoa(sourceLine) + "}"
}

func lookupSymbolLocation(model *api.API, name string) (string, int, bool) {
	if model == nil || name == "" {
		return "", 0, false
	}
	if file, line, ok := model.SourceLocation(name); ok {
		return file, line, true
	}
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return "", 0, false
	}
	alt := strings.Join(slices.Delete(parts, len(parts)-2, len(parts)-1), ".")
	return model.SourceLocation(alt)
}

func sourceLocationForMessage(model *api.API, msg *api.Message) (string, int, bool) {
	if msg == nil {
		return "", 0, false
	}
	fullName := protoFullName(msg.ID())
	if model != nil {
		if file, line, ok := model.SourceLocation(fullName); ok {
			return file, line, true
		}
	}
	if msg.SourceFile() != "" {
		return msg.SourceFile(), msg.SourceLine(), true
	}
	return "", 0, false
}

func resolveCommentReferences(comment string, model *api.API, isDiscovery bool) []commentReference {
	if model == nil || comment == "" {
		return nil
	}
	matches := commentReferencePattern.FindAllStringSubmatch(comment, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]commentReference)
	for _, match := range matches {
		if len(match) != 2 {
			continue
		}
		symbol := match[1]
		if _, exists := seen[symbol]; exists {
			continue
		}
		file, line, ok := lookupSymbolLocation(model, symbol)
		if !ok {
			continue
		}
		seen[symbol] = commentReference{
			Symbol:      symbol,
			File:        file,
			Line:        line,
			IsDiscovery: isDiscovery,
		}
	}
	return sortedCommentReferences(seen)
}

func mergeCommentReferences(sets ...[]commentReference) []commentReference {
	merged := make(map[string]commentReference)
	for _, refs := range sets {
		for _, ref := range refs {
			if _, exists := merged[ref.Symbol]; !exists {
				merged[ref.Symbol] = ref
			}
		}
	}
	return sortedCommentReferences(merged)
}

func sortedCommentReferences(refs map[string]commentReference) []commentReference {
	if len(refs) == 0 {
		return nil
	}
	out := make([]commentReference, 0, len(refs))
	for _, ref := range refs {
		out = append(out, ref)
	}
	slices.SortFunc(out, func(a, b commentReference) int {
		return cmp.Compare(a.Symbol, b.Symbol)
	})
	return out
}

func resolveMethodReturn(method *api.Method, model *api.API, isDiscovery bool) *commentReference {
	if method == nil || method.OutputType() == nil {
		return nil
	}
	if isResponseTypeEmpty(method) {
		return nil
	}
	if pageInfo, err := determinePagination(method, model); err == nil && pageInfo != nil {
		if pageInfo.IsString || pageInfo.ItemMessage == nil {
			return nil
		}
		return messageCommentReference(model, pageInfo.ItemMessage, isDiscovery)
	}
	if isLongrunningOperation(method) {
		return resolveLongrunningReturn(method, model, isDiscovery)
	}
	return messageCommentReference(model, method.OutputType(), isDiscovery)
}

func messageCommentReference(model *api.API, msg *api.Message, isDiscovery bool) *commentReference {
	if msg == nil {
		return nil
	}
	file, line, ok := sourceLocationForMessage(model, msg)
	if !ok {
		return nil
	}
	return &commentReference{
		Symbol:      protoFullName(msg.ID()),
		File:        file,
		Line:        line,
		IsDiscovery: isDiscovery,
	}
}

func resolveLongrunningReturn(method *api.Method, model *api.API, isDiscovery bool) *commentReference {
	opInfo := method.OperationInfo()
	if opInfo == nil {
		// Matches resolve_method_return.cc: Compute HTTP LROs do not carry
		// google.longrunning.operation_info, so no return-type reference link
		// is added.
		return nil
	}
	target := protoFullName(opInfo.ResponseTypeID())
	if target == "google.protobuf.Empty" {
		target = protoFullName(opInfo.MetadataTypeID())
	}
	if target == "" {
		return nil
	}
	if ref := lookupMessageOrLocation(model, target, isDiscovery); ref != nil {
		return ref
	}
	pkg := methodPackage(method)
	if pkg == "" || strings.Contains(target, ".") {
		return nil
	}
	return lookupMessageOrLocation(model, pkg+"."+target, isDiscovery)
}

func lookupMessageOrLocation(model *api.API, fullName string, isDiscovery bool) *commentReference {
	if model == nil || fullName == "" {
		return nil
	}
	if msg := model.Message("." + fullName); msg != nil {
		if ref := messageCommentReference(model, msg, isDiscovery); ref != nil {
			return ref
		}
	}
	if file, line, ok := model.SourceLocation(fullName); ok {
		return &commentReference{
			Symbol:      fullName,
			File:        file,
			Line:        line,
			IsDiscovery: isDiscovery,
		}
	}
	return nil
}

func methodPackage(method *api.Method) string {
	if method == nil {
		return ""
	}
	if method.Service() != nil && method.Service().Package() != "" {
		return method.Service().Package()
	}
	if method.InputType() != nil && method.InputType().Package() != "" {
		return method.InputType().Package()
	}
	trimmed := protoFullName(method.ID())
	parts := strings.Split(trimmed, ".")
	if len(parts) > 2 {
		return strings.Join(parts[:len(parts)-2], ".")
	}
	return ""
}

func findFieldByName(msg *api.Message, name string) *api.Field {
	if msg == nil {
		return nil
	}
	for _, f := range msg.Fields() {
		if f.Name() == name {
			return f
		}
	}
	return nil
}

func hasFieldOfType(msg *api.Message, name string, wantType api.Typez) bool {
	f := findFieldByName(msg, name)
	return f != nil && f.Typez() == wantType
}

func formatClassComments(
	svc *api.Service,
	effectiveName string,
	replacementComment string,
	subs []*config.CppCommentSubstitution,
	model *api.API,
) classComments {
	if svc == nil {
		return classComments{}
	}
	if effectiveName == "" {
		effectiveName = svc.Name()
	}
	var lines []string
	rawDoc := svc.RawDocumentation()
	if rawDoc == "" {
		lines = []string{" " + effectiveName + "Client"}
	} else {
		doc := rawDoc
		if replacementComment != "" {
			doc = replacementComment
		}
		doc = strings.TrimSuffix(doc, "\n")
		doc = applyCommentSubstitutions(doc, subs)
		if svc.Name() != "" && svc.Name() != effectiveName {
			doc = strings.ReplaceAll(doc, svc.Name(), effectiveName)
		}
		lines = splitClassCommentLines(doc)
	}
	if apiVersion := svc.APIVersion(); apiVersion != "" {
		lines = append(lines, "", " This client uses "+effectiveName+" version "+apiVersion+".")
	}
	// Matches format_class_comments.cc: class comment links always use
	// @googleapis_reference_link regardless of proto_file_source.
	refs := resolveCommentReferences(strings.Join(lines, "\n"), model, false)
	return classComments{
		Lines:      lines,
		References: refs,
	}
}

func splitClassCommentLines(doc string) []string {
	var lines []string
	prependSpace := false
	for i := 0; ; {
		nl := strings.IndexByte(doc[i:], '\n')
		var line string
		if nl < 0 {
			line = doc[i:]
		} else {
			line = doc[i : i+nl]
		}
		if prependSpace {
			line = " " + line
		}
		if strings.HasPrefix(line, "  ") {
			line = line[1:]
		}
		lines = append(lines, line)
		if nl < 0 {
			break
		}
		pos := i + nl
		if pos+1 < len(doc) && doc[pos+1] == '\n' {
			lines = append(lines, "")
			i = pos + 2
			prependSpace = true
		} else {
			i = pos + 1
			prependSpace = true
		}
	}
	return lines
}

func formatParameterComment(
	field *api.Field,
	inputType *api.Message,
	subs []*config.CppCommentSubstitution,
) parameterComment {
	if field == nil {
		return parameterComment{}
	}
	raw := strings.TrimSuffix(field.RawDocumentation(), "\n")
	truncated := strings.Count(raw, "\n") > maxParameterCommentNewlines
	if truncated {
		raw, _, _ = strings.Cut(raw, "\n\n")
	}
	raw = strings.TrimSuffix(raw, "\n .")
	raw = applyCommentSubstitutions(raw, subs)
	raw = strings.ReplaceAll(raw, "\n\n\n", "\n @n\n")
	raw = strings.ReplaceAll(raw, "\n\n", "\n @n\n")

	lines := strings.Split(raw, "\n")
	var continuation []string
	if len(lines) > 1 {
		continuation = lines[1:]
	}
	pc := parameterComment{
		Name:              fieldAccessorName(field.Name()),
		FirstLine:         lines[0],
		ContinuationLines: continuation,
		Truncated:         truncated,
		RawText:           raw,
	}
	if truncated && inputType != nil {
		pc.InputTypeName = inputType.Name()
		pc.InputTypeFullName = protoFullName(inputType.ID())
		pc.RawText += "\nFor more information, see [" + pc.InputTypeName + "][" + pc.InputTypeFullName + "]."
	}
	return pc
}

func formatMethodComments(
	method *api.Method,
	params []*api.Field,
	methodSubs []*config.CppCommentSubstitution,
	paramSubs []*config.CppCommentSubstitution,
	model *api.API,
	isDiscovery bool,
) methodComments {
	if method == nil {
		return methodComments{}
	}
	rawDoc := method.RawDocumentation()
	var lines []string
	if rawDoc != "" {
		text := applyCommentSubstitutions(rawDoc, methodSubs)
		text = strings.ReplaceAll(text, "---", "-")
		text = strings.ReplaceAll(text, "\\\n", "\n")
		lines = strings.Split(text, "\n")
	}

	var paramComments []parameterComment
	var refSets [][]commentReference
	refSets = append(refSets, resolveCommentReferences(rawDoc, model, isDiscovery))

	if len(params) > 0 {
		paramComments = make([]parameterComment, 0, len(params))
		for _, p := range params {
			pc := formatParameterComment(p, method.InputType(), paramSubs)
			paramComments = append(paramComments, pc)
			refSets = append(refSets, resolveCommentReferences(pc.RawText, model, isDiscovery))
		}
	}
	if inRef := messageCommentReference(model, method.InputType(), isDiscovery); inRef != nil {
		refSets = append(refSets, []commentReference{*inRef})
	}
	if retRef := resolveMethodReturn(method, model, isDiscovery); retRef != nil {
		refSets = append(refSets, []commentReference{*retRef})
	}

	return methodComments{
		Deprecated: method.Deprecated(),
		Lines:      lines,
		Parameters: paramComments,
		References: mergeCommentReferences(refSets...),
	}
}
