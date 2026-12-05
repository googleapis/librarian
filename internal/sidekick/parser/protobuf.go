// Copyright 2024 Google LLC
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

package parser

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/parser/httprule"
	"github.com/googleapis/librarian/internal/sidekick/parser/svcconfig"
	"github.com/googleapis/librarian/internal/sidekick/protobuf"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/tool/protoc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

var (
	// ErrNoExplicitProtoFiles indicates that ModelConfig.ExplicitProtoFiles
	// contained no valid non-empty proto file paths.
	ErrNoExplicitProtoFiles = errors.New("explicit proto files list contains no valid file paths")
	// ErrExplicitProtoFileNotFound indicates that an explicit proto file path
	// was not found by exact path match in the protoc FileDescriptorSet output.
	ErrExplicitProtoFileNotFound = errors.New("explicit proto file not found in protoc descriptor output")
)

// ParseProtobuf reads Protobuf specifications and converts them into
// the `api.API` model.
func ParseProtobuf(cfg *ModelConfig) (*api.API, error) {
	var request *pluginpb.CodeGeneratorRequest
	var err error

	if cfg.DescriptorFiles != "" {
		if cfg.DescriptorFilesToGenerate == "" {
			return nil, fmt.Errorf("descriptorFilesToGenerate must be specified when using descriptorFiles")
		}
		request, err = codeGeneratorRequestFromDescriptors(cfg.DescriptorFiles, cfg.DescriptorFilesToGenerate)
		if err != nil {
			return nil, err
		}
	} else {
		request, err = codeGeneratorRequestFromConfig(cfg)
		if err != nil {
			return nil, err
		}
	}

	serviceConfig, err := loadServiceConfig(cfg)
	if err != nil {
		return nil, err
	}
	return makeAPIForProtobufWithOptions(serviceConfig, request, cfg.DescriptorFiles == "" && len(cfg.ExplicitProtoFiles) > 0)
}

func codeGeneratorRequestFromDescriptors(descriptorFiles, generateFiles string) (*pluginpb.CodeGeneratorRequest, error) {
	allFiles, err := loadDescriptorSet(descriptorFiles)
	if err != nil {
		return nil, err
	}

	generateList := parseCommaSeparatedList(generateFiles)
	target, err := filterTargetDescriptors(allFiles, generateList)
	if err != nil {
		return nil, err
	}

	return &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        generateList,
		SourceFileDescriptors: target,
		ProtoFile:             allFiles,
		CompilerVersion:       newCompilerVersion(),
	}, nil
}

// Create a temporary file to store `protoc`'s output.
func codeGeneratorRequestFromSource(source string, sourceCfg *sources.SourceConfig, pc *config.Protoc) (*pluginpb.CodeGeneratorRequest, error) {
	return codeGeneratorRequestFromConfig(&ModelConfig{
		SpecificationSource: source,
		Source:              sourceCfg,
		Protoc:              pc,
	})
}

func codeGeneratorRequestFromConfig(cfg *ModelConfig) (*pluginpb.CodeGeneratorRequest, error) {
	var (
		files []string
		exact bool
		err   error
	)
	if len(cfg.ExplicitProtoFiles) > 0 {
		exact = true
		files = make([]string, 0, len(cfg.ExplicitProtoFiles))
		seenExplicit := make(map[string]bool, len(cfg.ExplicitProtoFiles))
		for _, f := range cfg.ExplicitProtoFiles {
			nf := normalizeProtoPath(f)
			if nf == "" || seenExplicit[nf] {
				continue
			}
			seenExplicit[nf] = true
			files = append(files, nf)
		}
		if len(files) == 0 {
			return nil, ErrNoExplicitProtoFiles
		}
	} else {
		files, err = protobuf.DetermineInputFiles(cfg.SpecificationSource, cfg.Source)
		if err != nil {
			return nil, err
		}
	}

	protocFiles := slices.Clone(files)
	seen := make(map[string]bool, len(protocFiles))
	for _, f := range protocFiles {
		seen[normalizeProtoPath(f)] = true
	}
	for _, extra := range cfg.ExtraProtoFiles {
		nf := normalizeProtoPath(extra)
		if nf == "" || seen[nf] {
			continue
		}
		seen[nf] = true
		protocFiles = append(protocFiles, nf)
	}

	contents, err := runProtoc(protocFiles, cfg.Source, cfg.Protoc, cfg.ExtraImportPaths)
	if err != nil {
		return nil, err
	}

	descriptors := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(contents, descriptors); err != nil {
		return nil, err
	}

	var target []*descriptorpb.FileDescriptorProto
	if exact {
		target, err = matchDescriptorsExact(descriptors.File, files)
		if err != nil {
			return nil, err
		}
	} else {
		target = matchDescriptorsToFiles(descriptors.File, files)
	}

	return &pluginpb.CodeGeneratorRequest{
		FileToGenerate:        files,
		SourceFileDescriptors: target,
		ProtoFile:             descriptors.File,
		CompilerVersion:       newCompilerVersion(),
	}, nil
}

func normalizeProtoPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	cleaned := filepath.ToSlash(filepath.Clean(p))
	if cleaned == "." {
		return ""
	}
	return cleaned
}

func loadDescriptorSet(descriptorFiles string) ([]*descriptorpb.FileDescriptorProto, error) {
	var allFiles []*descriptorpb.FileDescriptorProto
	for _, f := range parseCommaSeparatedList(descriptorFiles) {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("failed to read descriptor file %q: %w", f, err)
		}
		set := &descriptorpb.FileDescriptorSet{}
		if err := proto.Unmarshal(data, set); err != nil {
			return nil, fmt.Errorf("failed to unmarshal descriptor file %q: %w", f, err)
		}
		allFiles = append(allFiles, set.File...)
	}
	return allFiles, nil
}

func parseCommaSeparatedList(s string) []string {
	var list []string
	for f := range strings.SplitSeq(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			list = append(list, f)
		}
	}
	return list
}

func filterTargetDescriptors(allFiles []*descriptorpb.FileDescriptorProto, generateList []string) ([]*descriptorpb.FileDescriptorProto, error) {
	var target []*descriptorpb.FileDescriptorProto
	for _, name := range generateList {
		found := false
		for _, pb := range allFiles {
			// Protobuf descriptor names always use forward slashes "/" regardless of the operating system.
			if pb.GetName() == name || strings.HasSuffix(pb.GetName(), "/"+name) {
				target = append(target, pb)
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("file to generate %q not found in descriptor files", name)
		}
	}
	return target, nil
}

func runProtoc(files []string, sourceCfg *sources.SourceConfig, pc *config.Protoc, extraImportPaths []string) ([]byte, error) {
	tempFile, err := os.CreateTemp("", "protoc-out-")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tempFile.Close()
		_ = os.Remove(tempFile.Name())
	}()

	args := []string{
		"--include_imports",
		"--include_source_info",
		"--retain_options",
		"--descriptor_set_out", tempFile.Name(),
	}
	seenRoots := map[string]bool{}
	addProtoPath := func(dir string) {
		if dir == "" || seenRoots[dir] {
			return
		}
		seenRoots[dir] = true
		args = append(args, "--proto_path", dir)
	}
	if sourceCfg != nil {
		for _, root := range sourceCfg.ActiveRoots {
			addProtoPath(sourceCfg.Root(root))
		}
	}
	for _, dir := range extraImportPaths {
		addProtoPath(dir)
	}

	args = append(args, files...)

	protocPath, err := protoc.BinaryPathOrSystem(pc)
	if err != nil {
		return nil, fmt.Errorf("failed to find protoc: %w", err)
	}

	var stderr, stdout bytes.Buffer
	cmd := exec.Command(protocPath, args...)
	cmd.Stderr = &stderr
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("error calling protoc\ndetails:\n%s\nargs:\n%v\n: %w", stderr.String(), args, err)
	}

	return os.ReadFile(tempFile.Name())
}

func matchDescriptorsExact(descriptors []*descriptorpb.FileDescriptorProto, files []string) ([]*descriptorpb.FileDescriptorProto, error) {
	byName := make(map[string]*descriptorpb.FileDescriptorProto, len(descriptors))
	for _, pb := range descriptors {
		byName[pb.GetName()] = pb
	}
	target := make([]*descriptorpb.FileDescriptorProto, 0, len(files))
	for _, filename := range files {
		pb, ok := byName[filename]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrExplicitProtoFileNotFound, filename)
		}
		target = append(target, pb)
	}
	return target, nil
}

func matchDescriptorsToFiles(descriptors []*descriptorpb.FileDescriptorProto, files []string) []*descriptorpb.FileDescriptorProto {
	var target []*descriptorpb.FileDescriptorProto
	for _, filename := range files {
		for _, pb := range descriptors {
			if strings.HasSuffix(filename, *pb.Name) {
				target = append(target, pb)
			}
		}
	}
	return target
}

func newCompilerVersion() *pluginpb.Version {
	var (
		i int32
		s = "test"
	)
	return &pluginpb.Version{
		Major:  &i,
		Minor:  &i,
		Patch:  &i,
		Suffix: &s,
	}
}

const (
	// From https://pkg.go.dev/google.golang.org/protobuf/types/descriptorpb#FileDescriptorProto

	fileDescriptorName             = 1
	fileDescriptorPackage          = 2
	fileDescriptorDependency       = 3
	fileDescriptorMessageType      = 4
	fileDescriptorEnumType         = 5
	fileDescriptorService          = 6
	fileDescriptorExtension        = 7
	fileDescriptorOptions          = 8
	fileDescriptorSourceCodeInfo   = 9
	fileDescriptorPublicDependency = 10
	fileDescriptorWeakDependency   = 11
	fileDescriptorSyntax           = 12
	fileDescriptorEdition          = 14

	// From https://pkg.go.dev/google.golang.org/protobuf/types/descriptorpb#ServiceDescriptorProto

	serviceDescriptorProtoMethod = 2
	serviceDescriptorProtoOption = 3

	// From https://pkg.go.dev/google.golang.org/protobuf/types/descriptorpb#DescriptorProto

	messageDescriptorField          = 2
	messageDescriptorNestedType     = 3
	messageDescriptorEnum           = 4
	messageDescriptorExtensionRange = 5
	messageDescriptorExtension      = 6
	messageDescriptorOptions        = 7
	messageDescriptorOneOf          = 8
	messageDescriptorReservedRange  = 9
	messageDescriptorReservedName   = 10

	// From https://pkg.go.dev/google.golang.org/protobuf/types/descriptorpb#EnumDescriptorProto

	enumDescriptorName          = 1
	enumDescriptorValue         = 2
	enumDescriptorOptions       = 3
	enumDescriptorReservedRange = 4
	enumDescriptorReservedName  = 5
	enumDescriptorVisibility    = 6
)

type protoSourceLocation struct {
	line        int
	rawComments string
}

func makeAPIForProtobuf(serviceConfig *serviceconfig.Service, req *pluginpb.CodeGeneratorRequest) (*api.API, error) {
	return makeAPIForProtobufWithOptions(serviceConfig, req, false)
}

func makeAPIForProtobufWithOptions(serviceConfig *serviceconfig.Service, req *pluginpb.CodeGeneratorRequest, preferSourcePackage bool) (*api.API, error) {
	var (
		mixinFileDesc        []*descriptorpb.FileDescriptorProto
		enabledMixinMethods  mixinMethods = make(map[string]bool)
		httpRuleMixinMethods mixinMethods = make(map[string]bool)
		declaredMixinAPIs                 = make(map[string]bool)
		serviceConfigPkg     string
	)
	result := api.NewAPIBuilder()
	if serviceConfig != nil {
		result.WithTitle(serviceConfig.Title)
		if serviceConfig.Documentation != nil {
			result.WithDescription(serviceConfig.Documentation.Summary)
		}
		withLongrunning := requiresLongrunningMixin(req)
		enabledMixinMethods, httpRuleMixinMethods, mixinFileDesc = loadMixinsForRequest(serviceConfig, req, withLongrunning)
		declaredMixinAPIs = declaredServiceConfigAPIs(serviceConfig)
		names := svcconfig.ExtractPackageName(serviceConfig)
		if names != nil {
			serviceConfigPkg = names.PackageName
			if !preferSourcePackage {
				result.WithPackageName(serviceConfigPkg)
			}
		}
	}

	// Record primary proto filenames targeted for generation.
	if srcFiles := req.GetSourceFileDescriptors(); len(srcFiles) > 0 {
		serviceProtoFiles := make([]string, 0, len(srcFiles))
		for _, f := range srcFiles {
			if name := f.GetName(); name != "" {
				serviceProtoFiles = append(serviceProtoFiles, name)
			}
		}
		if len(serviceProtoFiles) > 0 {
			result.WithServiceProtoFiles(serviceProtoFiles...)
		}
	} else if len(req.GetFileToGenerate()) > 0 {
		result.WithServiceProtoFiles(req.GetFileToGenerate()...)
	}

	// First we need to add all the message and enums types to the
	// `state.MessageByID` and `state.EnumByID` symbol tables. We may not need
	// to generate these elements, but we need them to be available to generate
	// any RPC that uses them.
	//
	// Keep trimmed Documentation() extraction scoped to SourceFileDescriptors
	// for backward compatibility with existing codecs, while extracting
	// SourceLine and untrimmed RawDocumentation across ALL req.GetProtoFile().
	fileComments := map[*descriptorpb.FileDescriptorProto]map[string]string{}
	for _, f := range req.GetSourceFileDescriptors() {
		fileComments[f] = extractSourceComments(f)
	}

	protoFileByName := make(map[string]*descriptorpb.FileDescriptorProto, len(req.GetProtoFile()))
	fileLocations := make(map[string]map[string]protoSourceLocation, len(req.GetProtoFile()))
	allFiles := make([]*descriptorpb.FileDescriptorProto, 0, len(req.GetProtoFile())+len(mixinFileDesc))
	for _, f := range req.GetProtoFile() {
		protoFileByName[f.GetName()] = f
		fileLocations[f.GetName()] = extractSourceLocations(f)
		allFiles = append(allFiles, f)
	}
	// Deduplicate mixinFileDesc against req.GetProtoFile() so protoc-compiled
	// descriptors with full SourceCodeInfo always win over compiled Go descriptors.
	for _, mf := range mixinFileDesc {
		if _, exists := protoFileByName[mf.GetName()]; exists {
			continue
		}
		allFiles = append(allFiles, mf)
	}

	var resourceDefs []*api.Resource
	for _, f := range allFiles {
		fFQN := "." + f.GetPackage()
		comments := fileComments[f]
		locs := fileLocations[f.GetName()]
		if name := f.GetName(); name != "" && len(f.GetDependency()) > 0 {
			result.AddFileDependencies(name, f.GetDependency()...)
		}
		indexFileSourceLocations(result, f, locs)
		for i, m := range f.MessageType {
			mFQN := fFQN + "." + m.GetName()
			if _, err := processMessage(result, m, mFQN, f.GetPackage(), f.GetName(), isProto2(f), nil, comments, locs, []int32{fileDescriptorMessageType, int32(i)}); err != nil {
				return nil, err
			}
		}

		for i, e := range f.EnumType {
			eFQN := fFQN + "." + e.GetName()
			_ = processEnum(result, e, eFQN, f.GetPackage(), f.GetName(), nil, comments, locs, []int32{fileDescriptorEnumType, int32(i)})
		}
		resources, err := processFileResourceDefinitions(f)
		if err != nil {
			return nil, err
		}
		resourceDefs = append(resourceDefs, resources...)
	}

	// Consolidate resources.
	// Message-level resources (in result.AllResources take precedence over
	// file-level resources (already in resourceDefs).
	seen := map[string]int{}
	for i, r := range resourceDefs {
		seen[r.Type()] = i
	}
	for r := range result.AllResources() {
		if i, found := seen[r.Type()]; found {
			resourceDefs[i] = r
		} else {
			seen[r.Type()] = len(resourceDefs)
			resourceDefs = append(resourceDefs, r)
		}
	}

	// Sort to ensure deterministic output.
	slices.SortFunc(resourceDefs, func(a, b *api.Resource) int {
		return strings.Compare(a.Type(), b.Type())
	})
	result.WithResourceDefinitions(resourceDefs...)

	// Collect all mixin methods enabled for services in this API, preferring
	// protoc-compiled descriptors from req.GetProtoFile() when available so
	// SourceCodeInfo (raw comments and line numbers) is preserved.
	type mixinMethodSpec struct {
		proto               *descriptorpb.MethodDescriptorProto
		mixin               *api.Service
		serviceID           string
		apiVersion          string
		sourceFile          string
		sourceLine          int
		rawDoc              string
		fromHTTPRules       bool
		inServiceConfigAPIs bool
	}
	var mixinSpecs []mixinMethodSpec
	for _, mf := range mixinFileDesc {
		f := mf
		if pf, exists := protoFileByName[mf.GetName()]; exists {
			f = pf
		}
		locs := fileLocations[f.GetName()]
		fFQN := "." + f.GetPackage()
		for si, mixinProto := range f.Service {
			sFQN := fFQN + "." + mixinProto.GetName()
			sPath := []int32{fileDescriptorService, int32(si)}
			sLoc := lookupLocation(locs, sPath)
			apiVersion := parseAPIVersion(sFQN, mixinProto.GetOptions())
			mixin := processService(result, mixinProto, sFQN, f.GetPackage(), f.GetName(), sLoc.line, "", sLoc.rawComments, apiVersion, nil)
			for mi, m := range mixinProto.Method {
				originalFQN := sFQN + "." + m.GetName()
				if !enabledMixinMethods[originalFQN] {
					continue
				}
				mLoc := lookupLocation(locs, append(slices.Clip(sPath), serviceDescriptorProtoMethod, int32(mi)))
				mixinSpecs = append(mixinSpecs, mixinMethodSpec{
					proto:               m,
					mixin:               mixin,
					serviceID:           sFQN,
					apiVersion:          apiVersion,
					sourceFile:          f.GetName(),
					sourceLine:          mLoc.line,
					rawDoc:              mLoc.rawComments,
					fromHTTPRules:       httpRuleMixinMethods[originalFQN],
					inServiceConfigAPIs: declaredMixinAPIs[sFQN],
				})
			}
		}
	}

	configuredAutoPopulated := autoPopulatedFields(serviceConfig)

	// Then we need to add the messages, enums and services to the list of
	// elements to be generated.
	for _, f := range req.GetSourceFileDescriptors() {
		var fileServices []*api.Service
		fFQN := "." + f.GetPackage()
		comments := fileComments[f]
		locs := fileLocations[f.GetName()]

		opts := f.GetOptions()
		value, err := protobufUpdateFileOption(result.CsharpNamespace(), opts.GetCsharpNamespace())
		if err != nil {
			return nil, err
		}
		result.WithCsharpNamespace(value)
		value, err = protobufUpdateFileOption(result.PhpNamespace(), opts.GetPhpNamespace())
		if err != nil {
			return nil, err
		}
		result.WithPhpNamespace(value)
		value, err = protobufUpdateFileOption(result.GoPackage(), opts.GetGoPackage())
		if err != nil {
			return nil, err
		}
		result.WithGoPackage(value)
		// TODO(https://github.com/googleapis/librarian/issues/7091) - also use protobufUpdateFileOption() for Ruby
		if result.RubyPackage() == "" {
			result.WithRubyPackage(opts.GetRubyPackage())
		}

		// Messages
		for _, m := range f.MessageType {
			mFQN := fFQN + "." + m.GetName()
			if msg := result.Message(mFQN); msg != nil {
				result.AppendMessage(msg)
			} else {
				slog.Warn("missing message in symbol table", "message", mFQN)
			}
		}

		// Enums
		for _, e := range f.EnumType {
			eFQN := fFQN + "." + e.GetName()
			if e := result.Enum(eFQN); e != nil {
				result.AppendEnum(e)
			} else {
				slog.Warn("missing enum in symbol table", "message", eFQN)
			}
		}

		// Services
		for si, s := range f.Service {
			sFQN := fFQN + "." + s.GetName()
			sPath := []int32{fileDescriptorService, int32(si)}
			sLoc := lookupLocation(locs, sPath)
			apiVersion := parseAPIVersion(sFQN, s.GetOptions())
			var methods []*api.Method
			for mi, m := range s.Method {
				mFQN := sFQN + "." + m.GetName()
				mPath := append(slices.Clip(sPath), serviceDescriptorProtoMethod, int32(mi))
				mDoc := lookupComment(comments, mPath)
				mLoc := lookupLocation(locs, mPath)
				method, err := processMethod(result, m, mFQN, f.GetPackage(), sFQN, apiVersion, mDoc, f.GetName(), mLoc.line, mLoc.rawComments, configuredAutoPopulated[mFQN])
				if err != nil {
					return nil, err
				}
				methods = append(methods, method)
			}
			for _, spec := range mixinSpecs {
				if spec.serviceID == sFQN {
					// Never mix a service into itself (e.g. standalone
					// google.longrunning.Operations or google.iam.v1.IAMPolicy).
					continue
				}
				mFQN := sFQN + "." + spec.proto.GetName()
				if result.Method(mFQN) != nil {
					// The method already exists. This happens when services
					// require a mixin in the service config yaml *and* also
					// define the mixin method in the code.
					continue
				}
				originalFQN := spec.serviceID + "." + spec.proto.GetName()
				autoPopNames := configuredAutoPopulated[originalFQN]
				if len(autoPopNames) == 0 {
					autoPopNames = configuredAutoPopulated[mFQN]
				}
				method, err := processMixinMethod(result, spec.proto, mFQN, originalFQN, f.GetPackage(), spec.serviceID, spec.apiVersion, spec.sourceFile, spec.sourceLine, spec.rawDoc, spec.fromHTTPRules, spec.inServiceConfigAPIs, autoPopNames, spec.mixin, serviceConfig)
				if err != nil {
					return nil, err
				}
				methods = append(methods, method)
			}
			service := processService(result, s, sFQN, f.GetPackage(), f.GetName(), sLoc.line, lookupComment(comments, sPath), sLoc.rawComments, apiVersion, methods)
			fileServices = append(fileServices, service)
		}
		result.AppendService(fileServices...)
	}

	if result.Name() == "" && serviceConfig != nil {
		result.WithName(strings.TrimSuffix(serviceConfig.Name, ".googleapis.com"))
	}
	updatePackageName(result)
	if result.PackageName() == "" && serviceConfigPkg != "" {
		result.WithPackageName(serviceConfigPkg)
	}
	return result.BuildWithoutValidations(), nil
}

// requiresLongrunningMixin finds out if any method returns a LRO. This is used
// to forcibly load the longrunning mixin. It needs to happen before the proto
// descriptors are converted to the `api.*`, as that conversion requires the
// mixin.
func requiresLongrunningMixin(req *pluginpb.CodeGeneratorRequest) bool {
	for _, f := range req.GetSourceFileDescriptors() {
		for _, s := range f.Service {
			for _, m := range s.Method {
				info := parseOperationInfo(f.GetPackage(), m)
				if info != nil && m.GetOutputType() == ".google.longrunning.Operation" {
					return true
				}
			}
		}
	}
	return false
}

var descriptorpbToTypez = map[descriptorpb.FieldDescriptorProto_Type]api.Typez{
	descriptorpb.FieldDescriptorProto_TYPE_DOUBLE:   api.TypezDouble,
	descriptorpb.FieldDescriptorProto_TYPE_FLOAT:    api.TypezFloat,
	descriptorpb.FieldDescriptorProto_TYPE_INT64:    api.TypezInt64,
	descriptorpb.FieldDescriptorProto_TYPE_UINT64:   api.TypezUint64,
	descriptorpb.FieldDescriptorProto_TYPE_INT32:    api.TypezInt32,
	descriptorpb.FieldDescriptorProto_TYPE_FIXED64:  api.TypezFixed64,
	descriptorpb.FieldDescriptorProto_TYPE_FIXED32:  api.TypezFixed32,
	descriptorpb.FieldDescriptorProto_TYPE_BOOL:     api.TypezBool,
	descriptorpb.FieldDescriptorProto_TYPE_STRING:   api.TypezString,
	descriptorpb.FieldDescriptorProto_TYPE_BYTES:    api.TypezBytes,
	descriptorpb.FieldDescriptorProto_TYPE_UINT32:   api.TypezUint32,
	descriptorpb.FieldDescriptorProto_TYPE_SFIXED32: api.TypezSfixed32,
	descriptorpb.FieldDescriptorProto_TYPE_SFIXED64: api.TypezSfixed64,
	descriptorpb.FieldDescriptorProto_TYPE_SINT32:   api.TypezSint32,
	descriptorpb.FieldDescriptorProto_TYPE_SINT64:   api.TypezSint64,
	descriptorpb.FieldDescriptorProto_TYPE_GROUP:    api.TypezGroup,
	descriptorpb.FieldDescriptorProto_TYPE_MESSAGE:  api.TypezMessage,
	descriptorpb.FieldDescriptorProto_TYPE_ENUM:     api.TypezEnum,
}

// protobufUpdateFileOption validates an update of `current` to `got`.
//
// This returns an error if `current` and `got` are conflicting non-ignored values.
func protobufUpdateFileOption(current, got string) (string, error) {
	if current == "" || current == got {
		return got, nil
	}
	// The Well-Known Types and legacy genproto common packages split a single
	// Protobuf package across multiple Go or C# packages. Prefer canonical
	// package options regardless of file descriptor order.
	if got == "" || isIgnoredFileOption(got) {
		return current, nil
	}
	if isIgnoredFileOption(current) {
		return got, nil
	}
	return "", fmt.Errorf("mismatched file option value, want=%s got=%s", current, got)
}

func isIgnoredFileOption(v string) bool {
	return strings.HasPrefix(v, "Google.Protobuf.") ||
		strings.HasPrefix(v, "google.golang.org/protobuf/") ||
		strings.HasPrefix(v, "google.golang.org/genproto/googleapis/api/") ||
		strings.HasPrefix(v, "google.golang.org/genproto/googleapis/api;") ||
		strings.HasPrefix(v, "google.golang.org/genproto/googleapis/rpc/") ||
		strings.HasPrefix(v, "google.golang.org/genproto/googleapis/type/")
}

func normalizeTypes(model *api.APIBuilder, in *descriptorpb.FieldDescriptorProto, isOneOf bool, fb *api.FieldBuilder) {
	typezID := in.GetTypeName()
	repeated := in.Label != nil && *in.Label == descriptorpb.FieldDescriptorProto_LABEL_REPEATED
	fb.WithTypez(descriptorpbToTypez[in.GetType()]).
		WithTypezID(typezID).
		WithRepeated(repeated)

	switch in.GetType() {
	case descriptorpb.FieldDescriptorProto_TYPE_GROUP:
		fb.WithTypezID(in.GetTypeName())
	case descriptorpb.FieldDescriptorProto_TYPE_MESSAGE:
		fb.WithTypezID(typezID)
		// Repeated fields are not optional, they can be empty, but always have
		// presence. Oneof fields are also not optional because presence is
		// managed by the oneof itself.
		fb.WithOptional(!repeated && !isOneOf)
		if model.Map(typezID) != nil {
			// Map fields appear as repeated in Protobuf. This is confusing,
			// as they typically are represented by a single `map<k, v>`-like
			// datatype. Protobuf leaks the wire-representation of maps, i.e.,
			// repeated pairs.
			fb.WithTypez(api.TypezMap).
				WithMap(true).
				WithRepeated(false).
				WithOptional(false)
		}
	case descriptorpb.FieldDescriptorProto_TYPE_ENUM:
		fb.WithTypezID(in.GetTypeName())

	case
		descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
		descriptorpb.FieldDescriptorProto_TYPE_FLOAT,
		descriptorpb.FieldDescriptorProto_TYPE_INT64,
		descriptorpb.FieldDescriptorProto_TYPE_UINT64,
		descriptorpb.FieldDescriptorProto_TYPE_INT32,
		descriptorpb.FieldDescriptorProto_TYPE_FIXED64,
		descriptorpb.FieldDescriptorProto_TYPE_FIXED32,
		descriptorpb.FieldDescriptorProto_TYPE_BOOL,
		descriptorpb.FieldDescriptorProto_TYPE_STRING,
		descriptorpb.FieldDescriptorProto_TYPE_BYTES,
		descriptorpb.FieldDescriptorProto_TYPE_UINT32,
		descriptorpb.FieldDescriptorProto_TYPE_SFIXED32,
		descriptorpb.FieldDescriptorProto_TYPE_SFIXED64,
		descriptorpb.FieldDescriptorProto_TYPE_SINT32,
		descriptorpb.FieldDescriptorProto_TYPE_SINT64:
		// These do not need normalization
		return

	default:
		slog.Warn("found undefined field", "field", in.GetName())
	}
}

func processService(model *api.APIBuilder, s *descriptorpb.ServiceDescriptorProto, sFQN, packagez, sourceFile string, sourceLine int, doc, rawDoc, apiVersion string, methods []*api.Method) *api.Service {
	service := api.NewServiceBuilder().
		WithName(s.GetName()).
		WithID(sFQN).
		WithPackage(packagez).
		WithDocumentation(doc).
		WithDefaultHost(parseDefaultHost(s.GetOptions())).
		WithOAuthScopes(parseOAuthScopes(s.GetOptions())...).
		WithAPIVersion(apiVersion).
		WithDeprecated(s.GetOptions().GetDeprecated()).
		WithSourceFile(sourceFile).
		WithSourceLine(sourceLine).
		WithRawDocumentation(rawDoc).
		WithMethods(methods...).
		Build()
	model.AddService(service)
	return service
}

func processMethod(model *api.APIBuilder, m *descriptorpb.MethodDescriptorProto, mFQN, packagez, serviceID, apiVersion, doc, sourceFile string, sourceLine int, rawDoc string, configuredAutoPopulated []string) (*api.Method, error) {
	pathInfo, err := parsePathInfo(m, model)
	if err != nil {
		return nil, fmt.Errorf("unsupported http method for %q: %w", mFQN, err)
	}
	rawHTTP := parseMethodRawHTTP(m)
	return buildProtobufMethod(model, m, mFQN, packagez, serviceID, apiVersion, doc, sourceFile, sourceLine, rawDoc, pathInfo, rawHTTP, rawHTTP, false, false, configuredAutoPopulated)
}

func processMixinMethod(model *api.APIBuilder, m *descriptorpb.MethodDescriptorProto, mFQN, originalFQN, packagez, serviceID, apiVersion, sourceFile string, sourceLine int, rawDoc string, fromHTTPRules, inServiceConfigAPIs bool, configuredAutoPopulated []string, mixin *api.Service, serviceConfig *serviceconfig.Service) (*api.Method, error) {
	defaultPathInfo, err := parsePathInfo(m, model)
	if err != nil {
		return nil, fmt.Errorf("unsupported http method for %q: %w", mFQN, err)
	}
	defaultRawHTTP := parseMethodRawHTTP(m)
	pathInfo, rawHTTP, doc, err := serviceConfigMethodOverrides(mFQN, originalFQN, m.GetInputType(), defaultPathInfo, defaultRawHTTP, serviceConfig, model, mixin)
	if err != nil {
		return nil, err
	}
	return buildProtobufMethod(model, m, mFQN, packagez, serviceID, apiVersion, doc, sourceFile, sourceLine, rawDoc, pathInfo, rawHTTP, defaultRawHTTP, fromHTTPRules, inServiceConfigAPIs, configuredAutoPopulated)
}

func buildProtobufMethod(model *api.APIBuilder, m *descriptorpb.MethodDescriptorProto, mFQN, packagez, serviceID, apiVersion, doc, sourceFile string, sourceLine int, rawDoc string, pathInfo *api.PathInfo, rawHTTP, protoRawHTTP *api.RawHTTPRule, fromHTTPRules, inServiceConfigAPIs bool, configuredAutoPopulated []string) (*api.Method, error) {
	routing, err := parseRoutingAnnotations(mFQN, m)
	if err != nil {
		return nil, fmt.Errorf("cannot parse routing annotations for %q: %w", mFQN, err)
	}
	inputTypeID := m.GetInputType()
	outputTypeID := m.GetOutputType()
	signatures, err := protobufMethodSignatures(m)
	if err != nil {
		return nil, err
	}
	rawSignatures, err := protobufRawMethodSignatures(m)
	if err != nil {
		return nil, err
	}
	method := api.NewMethodBuilder().
		WithID(mFQN).
		WithPathInfo(pathInfo).
		WithName(m.GetName()).
		WithDocumentation(doc).
		WithDeprecated(m.GetOptions().GetDeprecated()).
		WithInputTypeID(inputTypeID).
		WithOutputTypeID(outputTypeID).
		WithClientSideStreaming(m.GetClientStreaming()).
		WithServerSideStreaming(m.GetServerStreaming()).
		WithOperationInfo(parseOperationInfo(packagez, m)).
		WithOperationService(parseOperationService(m)).
		WithRouting(routing).
		WithRawRoutingParameters(parseRawRoutingParameters(m)...).
		WithRawHTTP(rawHTTP).
		WithProtoRawHTTP(protoRawHTTP).
		WithMixinFromHTTPRules(fromHTTPRules).
		WithMixinInServiceConfigAPIs(inServiceConfigAPIs).
		WithReturnsEmpty(outputTypeID == ".google.protobuf.Empty").
		WithSourceServiceID(serviceID).
		WithAPIVersion(apiVersion).
		WithSignatures(signatures).
		WithRawMethodSignatures(rawSignatures...).
		WithConfiguredAutoPopulatedFieldNames(configuredAutoPopulated...).
		WithIdempotencyLevel(int32(m.GetOptions().GetIdempotencyLevel())).
		WithSourceFile(sourceFile).
		WithSourceLine(sourceLine).
		WithRawDocumentation(rawDoc).
		Build()
	model.AddMethod(method)
	return method, nil
}

func isProto2(f *descriptorpb.FileDescriptorProto) bool {
	// protoc leaves the syntax field empty for proto2 files.
	return f.GetSyntax() == "" || f.GetSyntax() == "proto2"
}

func fieldHasPresence(mf *descriptorpb.FieldDescriptorProto, proto2 bool) bool {
	if mf.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_REPEATED {
		return false
	}
	if mf.GetType() == descriptorpb.FieldDescriptorProto_TYPE_MESSAGE ||
		mf.GetType() == descriptorpb.FieldDescriptorProto_TYPE_GROUP {
		return true
	}
	if mf.OneofIndex != nil || mf.GetProto3Optional() {
		return true
	}
	return proto2
}

func processMessage(model *api.APIBuilder, m *descriptorpb.DescriptorProto, mFQN, packagez, sourceFile string, proto2 bool, parent *api.Message, comments map[string]string, locs map[string]protoSourceLocation, pathPrefix []int32) (*api.Message, error) {
	mLoc := lookupLocation(locs, pathPrefix)
	mb := api.NewMessageBuilder().
		WithName(m.GetName()).
		WithID(mFQN).
		WithParent(parent).
		WithPackage(packagez).
		WithDocumentation(lookupComment(comments, pathPrefix)).
		WithDeprecated(m.GetOptions().GetDeprecated()).
		WithSourceFile(sourceFile).
		WithSourceLine(mLoc.line).
		WithRawDocumentation(mLoc.rawComments)
	message := mb.Build()
	model.AddMessage(message)

	if opts := m.GetOptions(); opts != nil {
		if err := processResourceAnnotation(opts, mb, model); err != nil {
			return nil, err
		}
	}
	if len(m.GetNestedType()) > 0 {
		for i, nm := range m.GetNestedType() {
			nmFQN := mFQN + "." + nm.GetName()
			nPath := append(slices.Clip(pathPrefix), messageDescriptorNestedType, int32(i))
			if nm.GetOptions().GetMapEntry() {
				if err := processMapEntry(model, nm, nmFQN, sourceFile, locs, nPath); err != nil {
					return nil, err
				}
				continue
			}
			nmsg, err := processMessage(model, nm, nmFQN, packagez, sourceFile, proto2, message, comments, locs, nPath)
			if err != nil {
				return nil, err
			}
			mb.AddMessage(nmsg)
		}
	}
	for i, e := range m.GetEnumType() {
		eFQN := mFQN + "." + e.GetName()
		e := processEnum(model, e, eFQN, packagez, sourceFile, message, comments, locs, append(slices.Clip(pathPrefix), messageDescriptorEnum, int32(i)))
		mb.AddEnum(e)
	}
	oneOfBuilders := make([]*api.OneOfBuilder, len(m.OneofDecl))
	for i, oneof := range m.OneofDecl {
		oPath := append(slices.Clip(pathPrefix), messageDescriptorOneOf, int32(i))
		oLoc := lookupLocation(locs, oPath)
		oneOfBuilders[i] = api.NewOneOfBuilder().
			WithName(oneof.GetName()).
			WithID(mFQN + "." + oneof.GetName()).
			WithDocumentation(lookupComment(comments, oPath)).
			WithSourceFile(sourceFile).
			WithSourceLine(oLoc.line).
			WithRawDocumentation(oLoc.rawComments)
	}
	for i, mf := range m.Field {
		fPath := append(slices.Clip(pathPrefix), messageDescriptorField, int32(i))
		fLoc := lookupLocation(locs, fPath)
		field, err := processField(model, mf, mFQN, sourceFile, proto2, lookupComment(comments, fPath), fLoc)
		if err != nil {
			return nil, err
		}
		mb.AddField(field)
		if field.IsOneOf() {
			oneOfBuilders[*mf.OneofIndex].AddField(field)
		}
	}

	// Remove proto3 optionals from one-of
	for _, ob := range oneOfBuilders {
		oneof := ob.Build()
		if len(oneof.Fields()) > 0 {
			mb.AddOneOf(oneof)
		}
	}

	return message, nil
}

func processField(model *api.APIBuilder, mf *descriptorpb.FieldDescriptorProto, mFQN, sourceFile string, proto2 bool, doc string, loc protoSourceLocation) (*api.Field, error) {
	isProtoOptional := mf.Proto3Optional != nil && *mf.Proto3Optional
	isOneOf := mf.OneofIndex != nil && !isProtoOptional
	fieldID := mFQN + "." + mf.GetName()
	fb := api.NewFieldBuilder().
		WithName(mf.GetName()).
		WithID(fieldID).
		WithJSONName(mf.GetJsonName()).
		WithDocumentation(doc).
		WithDeprecated(mf.GetOptions().GetDeprecated()).
		WithOptional(isProtoOptional).
		WithIsOneOf(isOneOf).
		WithAutoPopulated(protobufIsAutoPopulated(mf)).
		WithFormatUUID4(protobufFieldFormatUUID4(mf)).
		WithNumber(mf.GetNumber()).
		WithHasPresence(fieldHasPresence(mf, proto2)).
		WithSourceFile(sourceFile).
		WithSourceLine(loc.line).
		WithRawDocumentation(loc.rawComments).
		WithBehavior(protobufFieldBehavior(mf)...)
	if err := processResourceReference(mf, fieldID, fb); err != nil {
		return nil, err
	}
	normalizeTypes(model, mf, isOneOf, fb)
	fieldTypez := descriptorpbToTypez[mf.GetType()]
	fb.WithProto2Optional(proto2 && !isOneOf &&
		mf.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL &&
		fieldTypez != api.TypezMessage && fieldTypez != api.TypezGroup)
	return fb.Build(), nil
}

func processMapEntry(model *api.APIBuilder, nm *descriptorpb.DescriptorProto, nmFQN, sourceFile string, locs map[string]protoSourceLocation, pathPrefix []int32) error {
	var keyField, valueField *api.Field
	for i, mf := range nm.Field {
		fLoc := lookupLocation(locs, append(slices.Clip(pathPrefix), messageDescriptorField, int32(i)))
		field, err := processField(model, mf, nmFQN, sourceFile, false, "", fLoc)
		if err != nil {
			return err
		}
		switch field.Name() {
		case "key":
			keyField = field
		case "value":
			valueField = field
		}
	}
	model.AddMap(api.NewMapBuilder().
		WithID(nmFQN).
		WithKey(keyField).
		WithValue(valueField).
		Build())
	return nil
}

func processResourceAnnotation(opts *descriptorpb.MessageOptions, mb *api.MessageBuilder, model *api.APIBuilder) error {
	if !proto.HasExtension(opts, eResource) {
		return nil
	}
	message := mb.Build()
	ext := proto.GetExtension(opts, eResource)
	res, ok := ext.(*resourceDescriptor)
	if !ok {
		return fmt.Errorf("in message %q: unexpected type for eResource extension: %T", message.ID(), ext)
	}

	patterns, err := parseResourcePatterns(res.GetPattern())
	if err != nil {
		return fmt.Errorf("in message %q: %w", message.ID(), err)
	}

	resource := api.NewResourceBuilder().
		WithType(res.GetType()).
		WithPatterns(patterns...).
		WithPlural(res.GetPlural()).
		WithSingular(res.GetSingular()).
		WithSelf(message).
		Build()
	mb.WithResource(resource)
	model.AddResource(resource)
	return nil
}

// processFileResourceDefinitions extracts resource definitions from file-level options.
// This must be called for all files (including dependencies) to ensure that
// resources referenced but not defined in the source files are available.
func processFileResourceDefinitions(f *descriptorpb.FileDescriptorProto) ([]*api.Resource, error) {
	if f.Options == nil || !proto.HasExtension(f.Options, eResourceDefinition) {
		return nil, nil
	}

	ext := proto.GetExtension(f.Options, eResourceDefinition)
	res, ok := ext.([]*resourceDescriptor)
	if !ok {
		return nil, fmt.Errorf("unexpected type for eResourceDefinition extension: %T", ext)
	}

	var resources []*api.Resource
	for _, r := range res {
		patterns, err := parseResourcePatterns(r.GetPattern())
		if err != nil {
			return nil, fmt.Errorf("in file %q: %w", f.GetName(), err)
		}

		resources = append(resources, api.NewResourceBuilder().
			WithType(r.GetType()).
			WithPatterns(patterns...).
			WithPlural(r.GetPlural()).
			WithSingular(r.GetSingular()).
			Build())
	}
	return resources, nil
}

// TODO(https://github.com/googleapis/librarian/issues/3036): This function needs
// to be made more robust. For methods that operate on
//
// collections (e.g., a `List` method), the `(google.api.resource_reference)`
// annotation often uses the `type` field to refer to the *parent* resource
// (e.g., `cloudresourcemanager.googleapis.com/Project`). The actual resource
// that the method returns is specified in the `child_type` field.
//
// The current implementation correctly captures both fields, but the logic in
// the gcloud generator that *uses* this information does not yet handle this
// distinction correctly. Future work should involve creating a more robust
// model that correctly determines the primary resource for a method, using
// `child_type` when it is present for collection-based methods.
func processResourceReference(f *descriptorpb.FieldDescriptorProto, fieldID string, fb *api.FieldBuilder) error {
	if f.Options == nil {
		return nil
	}
	if !proto.HasExtension(f.Options, eResourceReference) {
		return nil
	}
	ext := proto.GetExtension(f.Options, eResourceReference)
	ref, ok := ext.(*resourceReference)
	if !ok {
		return fmt.Errorf("in field %q: unexpected type for eResourceReference extension: %T", fieldID, ext)
	}
	fb.WithResourceReference(api.NewResourceReferenceBuilder().
		WithType(ref.Type).
		WithChildType(ref.ChildType).
		Build())
	return nil
}

func processEnum(model *api.APIBuilder, e *descriptorpb.EnumDescriptorProto, eFQN, packagez, sourceFile string, parent *api.Message, comments map[string]string, locs map[string]protoSourceLocation, pathPrefix []int32) *api.Enum {
	var values []*api.EnumValue
	for i, ev := range e.Value {
		evPath := append(slices.Clip(pathPrefix), enumDescriptorValue, int32(i))
		evLoc := lookupLocation(locs, evPath)
		enumValue := api.NewEnumValueBuilder().
			WithName(ev.GetName()).
			WithNumber(ev.GetNumber()).
			WithDocumentation(lookupComment(comments, evPath)).
			WithDeprecated(ev.GetOptions().GetDeprecated()).
			WithSourceFile(sourceFile).
			WithSourceLine(evLoc.line).
			WithRawDocumentation(evLoc.rawComments).
			Build()
		values = append(values, enumValue)
	}
	numbers := map[int32]*api.EnumValue{}
	for _, v := range values {
		matchesStyle := func(v *api.EnumValue) bool {
			return strings.ToUpper(v.Name()) == v.Name()
		}
		if ev, ok := numbers[v.Number()]; ok {
			if len(ev.Name()) > len(v.Name()) || (matchesStyle(v) && !matchesStyle(ev)) {
				numbers[v.Number()] = v
			}
		} else {
			numbers[v.Number()] = v
		}
	}
	unique := slices.Collect(maps.Values(numbers))
	slices.SortFunc(unique, func(a, b *api.EnumValue) int { return int(a.Number() - b.Number()) })
	eLoc := lookupLocation(locs, pathPrefix)
	enum := api.NewEnumBuilder().
		WithName(e.GetName()).
		WithID(eFQN).
		WithParent(parent).
		WithPackage(packagez).
		WithDocumentation(lookupComment(comments, pathPrefix)).
		WithDeprecated(e.GetOptions().GetDeprecated()).
		WithSourceFile(sourceFile).
		WithSourceLine(eLoc.line).
		WithRawDocumentation(eLoc.rawComments).
		WithValues(values...).
		WithUniqueNumberValues(unique...).
		Build()
	model.AddEnum(enum)
	return enum
}

func extractSourceComments(f *descriptorpb.FileDescriptorProto) map[string]string {
	comments := map[string]string{}
	for _, loc := range f.GetSourceCodeInfo().GetLocation() {
		p := loc.GetPath()
		if loc.GetLeadingComments() == "" || len(p) == 0 {
			continue
		}
		comments[commentPathKey(p)] = trimLeadingSpacesInDocumentation(loc.GetLeadingComments())
	}
	return comments
}

func extractSourceLocations(f *descriptorpb.FileDescriptorProto) map[string]protoSourceLocation {
	locations := map[string]protoSourceLocation{}
	for _, loc := range f.GetSourceCodeInfo().GetLocation() {
		p := loc.GetPath()
		if len(p) == 0 {
			continue
		}
		key := commentPathKey(p)
		entry := locations[key]
		if span := loc.GetSpan(); len(span) > 0 && entry.line == 0 {
			entry.line = int(span[0]) + 1
		}
		if c := loc.GetLeadingComments(); c != "" && entry.rawComments == "" {
			entry.rawComments = c
		}
		locations[key] = entry
	}
	return locations
}

func lookupLocation(locs map[string]protoSourceLocation, path []int32) protoSourceLocation {
	if len(locs) == 0 {
		return protoSourceLocation{}
	}
	return locs[commentPathKey(path)]
}

func qualifiedProtoName(scope, name string) string {
	if scope == "" {
		return name
	}
	return scope + "." + name
}

func indexFileSourceLocations(model *api.APIBuilder, f *descriptorpb.FileDescriptorProto, locs map[string]protoSourceLocation) {
	fileName := f.GetName()
	if fileName == "" {
		return
	}
	pkg := f.GetPackage()
	for i, m := range f.MessageType {
		indexMessageSourceLocations(model, fileName, pkg, m, []int32{fileDescriptorMessageType, int32(i)}, locs)
	}
	for i, e := range f.EnumType {
		indexEnumSourceLocations(model, fileName, pkg, e, []int32{fileDescriptorEnumType, int32(i)}, locs)
	}
	for i, ext := range f.Extension {
		extLoc := lookupLocation(locs, []int32{fileDescriptorExtension, int32(i)})
		model.AddSourceLocation(qualifiedProtoName(pkg, ext.GetName()), api.SourceLocation{
			File: fileName,
			Line: extLoc.line,
		})
	}
	for si, s := range f.Service {
		sPath := []int32{fileDescriptorService, int32(si)}
		sFullName := qualifiedProtoName(pkg, s.GetName())
		sLoc := lookupLocation(locs, sPath)
		model.AddSourceLocation(sFullName, api.SourceLocation{
			File: fileName,
			Line: sLoc.line,
		})
		for mi, m := range s.Method {
			mPath := append(slices.Clip(sPath), serviceDescriptorProtoMethod, int32(mi))
			mLoc := lookupLocation(locs, mPath)
			model.AddSourceLocation(sFullName+"."+m.GetName(), api.SourceLocation{
				File: fileName,
				Line: mLoc.line,
			})
		}
	}
}

func indexMessageSourceLocations(model *api.APIBuilder, fileName, scope string, m *descriptorpb.DescriptorProto, pathPrefix []int32, locs map[string]protoSourceLocation) {
	mFullName := qualifiedProtoName(scope, m.GetName())
	mLoc := lookupLocation(locs, pathPrefix)
	model.AddSourceLocation(mFullName, api.SourceLocation{
		File: fileName,
		Line: mLoc.line,
	})
	for i, mf := range m.Field {
		fLoc := lookupLocation(locs, append(slices.Clip(pathPrefix), messageDescriptorField, int32(i)))
		model.AddSourceLocation(mFullName+"."+mf.GetName(), api.SourceLocation{
			File: fileName,
			Line: fLoc.line,
		})
	}
	for i, o := range m.OneofDecl {
		oLoc := lookupLocation(locs, append(slices.Clip(pathPrefix), messageDescriptorOneOf, int32(i)))
		model.AddSourceLocation(mFullName+"."+o.GetName(), api.SourceLocation{
			File: fileName,
			Line: oLoc.line,
		})
	}
	for i, e := range m.EnumType {
		indexEnumSourceLocations(model, fileName, mFullName, e, append(slices.Clip(pathPrefix), messageDescriptorEnum, int32(i)), locs)
	}
	for i, ext := range m.Extension {
		extLoc := lookupLocation(locs, append(slices.Clip(pathPrefix), messageDescriptorExtension, int32(i)))
		model.AddSourceLocation(mFullName+"."+ext.GetName(), api.SourceLocation{
			File: fileName,
			Line: extLoc.line,
		})
	}
	for i, nm := range m.NestedType {
		indexMessageSourceLocations(model, fileName, mFullName, nm, append(slices.Clip(pathPrefix), messageDescriptorNestedType, int32(i)), locs)
	}
}

func indexEnumSourceLocations(model *api.APIBuilder, fileName, scope string, e *descriptorpb.EnumDescriptorProto, pathPrefix []int32, locs map[string]protoSourceLocation) {
	eFullName := qualifiedProtoName(scope, e.GetName())
	eLoc := lookupLocation(locs, pathPrefix)
	model.AddSourceLocation(eFullName, api.SourceLocation{
		File: fileName,
		Line: eLoc.line,
	})
	for i, ev := range e.Value {
		evLoc := lookupLocation(locs, append(slices.Clip(pathPrefix), enumDescriptorValue, int32(i)))
		loc := api.SourceLocation{
			File: fileName,
			Line: evLoc.line,
		}
		// Index both the canonical protobuf enum value full name (scoped to the
		// enclosing package or message) and the enum-qualified name.
		model.AddSourceLocation(qualifiedProtoName(scope, ev.GetName()), loc)
		model.AddSourceLocation(eFullName+"."+ev.GetName(), loc)
	}
}

func lookupComment(comments map[string]string, path []int32) string {
	if len(comments) == 0 {
		return ""
	}
	return comments[commentPathKey(path)]
}

func commentPathKey(path []int32) string {
	var b strings.Builder
	for i, v := range path {
		if i > 0 {
			b.WriteByte('.')
		}
		fmt.Fprintf(&b, "%d", v)
	}
	return b.String()
}

func parseResourcePatterns(patterns []string) ([]api.ResourcePattern, error) {
	var parsedPatterns []api.ResourcePattern
	for _, p := range patterns {
		tmpl, err := httprule.ParseResourcePattern(p)
		if err != nil {
			return nil, fmt.Errorf("failed to parse resource pattern %q: %w", p, err)
		}
		parsedPatterns = append(parsedPatterns, tmpl.Segments())
	}
	return parsedPatterns, nil
}

// trimLeadingSpacesInDocumentation removes the leading spaces from each line in the documentation.
// Protobuf removes the `//` leading characters, but leaves the leading
// whitespace. It is easier to reason about the comments in the rest of the
// generator if they are better normalized.
func trimLeadingSpacesInDocumentation(doc string) string {
	lines := strings.Split(doc, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimPrefix(line, " ")
	}
	return strings.TrimSuffix(strings.Join(lines, "\n"), "\n")
}
