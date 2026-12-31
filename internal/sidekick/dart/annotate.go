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

package dart

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
	"github.com/googleapis/librarian/internal/yaml"
	"github.com/iancoleman/strcase"
)

var omitGeneration = map[string]string{
	".google.longrunning.Operation": "",
	".google.protobuf.Value":        "",
}

var defaultValues = map[api.Typez]struct {
	Value   string
	IsConst bool
}{
	api.TypezBool:     {"false", true},
	api.TypezBytes:    {"Uint8List(0)", false},
	api.TypezDouble:   {"0", true},
	api.TypezFixed32:  {"0", true},
	api.TypezFixed64:  {"BigInt.zero", false},
	api.TypezFloat:    {"0", true},
	api.TypezInt32:    {"0", true},
	api.TypezInt64:    {"0", true},
	api.TypezSfixed32: {"0", true},
	api.TypezSfixed64: {"0", true},
	api.TypezSint32:   {"0", true},
	api.TypezSint64:   {"0", true},
	api.TypezString:   {"''", true},
	api.TypezUint32:   {"0", true},
	api.TypezUint64:   {"BigInt.zero", false},
}

type skillFile struct {
	templatePath string
	suffix       string
	// Whether the skill is relevant for the current API.
	relevant func(codec *modelAnnotations) bool
}

var skillFiles = []skillFile{
	{
		templatePath: "skills/tests.md.gotmpl",
		suffix:       "-tests",
		relevant: func(codec *modelAnnotations) bool {
			// The test skill is not meaningful if there are no fakes to test with
			// or if there are no methods on those fakes.
			return codec.FakeList != "" && codec.ExampleMethodName != ""
		},
	},
	{
		templatePath: "skills/setup.md.gotmpl",
		suffix:       "-setup",
		relevant: func(codec *modelAnnotations) bool {
			// The setup skill is not meaningful if there are no methods to call.
			return codec.ExampleMethodName != ""
		},
	},
}

type modelAnnotations struct {
	Parent *api.API
	// The Dart package name (e.g. google_cloud_secretmanager).
	PackageName string
	// The package name as a valid prefix for an Agent skill name.
	// See https://agentskills.io/specification
	PackageSkillName string
	// The version of the generated package.
	PackageVersion string
	// The Dart SDK version constraint formatted as a YAML scalar, e.g. ^3.9.0 or '>=3.9.0 <4.0.0'.
	SDKVersion string
	// Name of the API in snake_format (e.g. secretmanager).
	MainFileNameWithExtension string
	SourcePackageName         string
	CopyrightYear             string
	BoilerPlate               []string
	DefaultHost               string
	DocLines                  []string
	// A reference to an optional hand-written part file.
	PartFileReference          string
	PackageDependencies        []packageDependency
	Imports                    []string
	DevDependencies            []string
	DoNotPublish               bool
	RepositoryURL              string
	ReadMeAfterTitleText       string
	ReadMeQuickstartText       string
	IssueTrackerURL            string
	ApiKeyEnvironmentVariables []string
	// Dart `export` statements e.g.
	// ["export 'package:google_cloud_gax/gax.dart' show Any", "export 'package:google_cloud_gax/gax.dart' show Status"]
	Exports []string
	// A comma-separated list of service fakes, e.g. "FakeCacheService, FakeGenaiService".
	FakeList    string
	ProtoPrefix string
	// UseWorkspace whether to include the resolution: workspace line in the generated pubspec.yaml.
	UseWorkspace bool
	// The Dart name of a service to be used in documentation examples, e.g. "CacheService".
	ExampleServiceName string
	// The Dart name of a method of `ExampleServiceName` to use in documentation examples, e.g. "CreateCache"
	ExampleMethodName string
	// The Dart type name of a request message for `ExampleMethodName`, e.g. "CreateCacheRequest".
	ExampleMethodRequestType string
	// The Dart type name of a response message for `ExampleMethodName`, e.g. "Cache".
	ExampleMethodResponseType string
	// Whether `ExampleMethodName` returns a value (i.e. is not void).
	ExampleMethodReturnsValue bool
}

// HasDocLines returns true if the generated package has doc comments.
func (m *modelAnnotations) HasDocLines() bool {
	return len(m.DocLines) > 0
}

// HasServices returns true if the model has services.
func (m *modelAnnotations) HasServices() bool {
	return len(m.Parent.Services()) > 0
}

// HasDependencies returns true if the model has package dependencies.
func (m *modelAnnotations) HasDependencies() bool {
	return len(m.PackageDependencies) > 0
}

// HasDevDependencies returns whether the generated package specified any dev_dependencies.
func (m *modelAnnotations) HasDevDependencies() bool {
	return len(m.DevDependencies) > 0
}

// HasSkills returns true if the package generates any agent skills.
func (m *modelAnnotations) HasSkills() bool {
	for _, skill := range skillFiles {
		if skill.relevant(m) {
			return true
		}
	}
	return false
}

type serviceAnnotations struct {
	// The service name using Dart naming conventions.
	Name        string
	DocLines    []string
	Methods     []*api.Method
	FieldName   string
	StructName  string
	DefaultHost string
	HasMethods  bool
}

type messageAnnotation struct {
	Parent         *api.Message
	Name           string
	QualifiedName  string
	DocLines       []string
	OmitGeneration bool
	// A custom body for the message's constructor.
	ConstructorBody string
	ToStringLines   []string
	Model           *api.API
}

// HasFields returns true if the message has fields.
func (m *messageAnnotation) HasFields() bool {
	return m.Parent.HasFields()
}

// HasCustomEncoding returns true if the message has custom encoding.
func (m *messageAnnotation) HasCustomEncoding() bool {
	_, hasCustomEncoding := usesCustomEncoding[m.Parent.ID()]
	return hasCustomEncoding
}

// HasToStringLines returns true if the message has toString lines.
func (m *messageAnnotation) HasToStringLines() bool {
	return len(m.ToStringLines) > 0
}

type methodAnnotation struct {
	Parent *api.Method
	// The method name using Dart naming conventions.
	Name                string
	RequestMethod       string
	RequestType         string
	ResponseType        string
	DocLines            []string
	ReturnsValue        bool
	BodyMessageName     string
	QueryLines          []string
	IsLROGetOperation   bool
	ServerSideStreaming bool // Whether the method produces a stream of results (or list if `EnableSSE` is `false`).
	EnableSSE           bool // Whether the target API supports Server-Sent Events (SSE).
	IsLast              bool
}

// HasBody returns true if the method has a body.
func (m *methodAnnotation) HasBody() bool {
	return m.Parent.PathInfo().BodyFieldPath() != ""
}

// HasQueryLines returns true if the method has query lines.
func (m *methodAnnotation) HasQueryLines() bool {
	return len(m.QueryLines) > 0
}

type pathInfoAnnotation struct {
	PathFmt string
}

type oneOfAnnotation struct {
	Name     string
	DocLines []string
}

type operationInfoAnnotation struct {
	ResponseType string
	MetadataType string
}

type fieldAnnotation struct {
	Name                  string
	Type                  string
	DocLines              []string
	Required              bool
	Nullable              bool
	FieldBehaviorRequired bool
	// The default value for the string, e.g. "0" for an integer type.
	DefaultValue string
	// Whether the default value is constant or not, e.g. "0" is constant but "Uint8List(0)" is not.
	ConstDefault bool
	FromJson     string
	ToJson       string
}

type enumAnnotation struct {
	Parent       *api.Enum
	Name         string
	DocLines     []string
	DefaultValue string
	Model        *api.API
}

func (e *enumAnnotation) HasCustomEncoding() bool {
	_, hasCustomEncoding := usesCustomEncoding[e.Parent.ID()]
	return hasCustomEncoding
}

type enumValueAnnotation struct {
	Name     string
	DocLines []string
}

type packageDependency struct {
	Name string
	// The version constraint formatted as a YAML scalar, e.g. ^1.2.3 or '>=1.2.3 <2.0.0'.
	Constraint string
}

type annotateModel struct {
	// The API model we're annotating.
	model *api.API
	// The set of required imports (e.g. "package:google_cloud_type/type.dart" or
	// "package:http/http.dart as http") that have been calculated.
	//
	// The keys of this map are used to determine what imports to include
	// in the generated Dart code and what dependencies to include in
	// pubspec.yaml.
	//
	// Every import must have a corresponding entry in .sidekick.toml to specify
	// its version constraints.
	imports map[string]bool
	// The mapping from protobuf packages to Dart import statements.
	packageMapping map[string]string
	// The protobuf packages that need to be imported with prefixes.
	packagePrefixes map[string]string
	// A mapping from a package name (e.g. "http") to its version constraint (e.g. "^1.3.0").
	dependencyConstraints map[string]string
	// Whether the target API supports Server-Sent Events (SSE).
	supportsSSE bool
}

func newAnnotateModel(model *api.API) *annotateModel {
	return &annotateModel{
		model:                 model,
		imports:               map[string]bool{},
		packageMapping:        map[string]string{},
		packagePrefixes:       map[string]string{},
		dependencyConstraints: map[string]string{},
	}
}

// annotateModel creates a struct used as input for Go templates.
// Fields and methods defined in this struct directly correspond to Go template
// tags. For example, the template tag {{ range .Services }} uses the
// [api.API.Services] field.
func (annotate *annotateModel) annotateModel(options map[string]string) error {
	var (
		packageNameOverride        string
		generationYear             string
		libraryPathOverride        string
		packageVersion             string
		sdkVersion                 string
		partFileReference          string
		doNotPublish               bool
		useWorkspace               = true
		dependencies               = []string{}
		devDependencies            = []string{}
		repositoryURL              string
		readMeAfterTitleText       string
		readMeQuickstartText       string
		issueTrackerURL            string
		apiKeyEnvironmentVariables = []string{}
		exports                    = []string{}
		protobufPrefix             string
		pkgName                    string
	)

	for key, definition := range options {
		switch {
		case key == "api-keys-environment-variables":
			// api-keys-environment-variables = "GOOGLE_API_KEY,GEMINI_API_KEY"
			// A comma-separated list of environment variables to look for searching for
			// a API key.
			apiKeyEnvironmentVariables = strings.Split(definition, ",")
			for i := range apiKeyEnvironmentVariables {
				apiKeyEnvironmentVariables[i] = strings.TrimSpace(apiKeyEnvironmentVariables[i])
			}
		case key == "library-path-override":
			// library-path-override = "src/buffers.dart"
			// The path to use for the generated file, relative to the package's "lib/" directory.
			libraryPathOverride = definition
		case key == "package-name-override":
			packageNameOverride = definition
		case key == "copyright-year":
			generationYear = definition
		case key == "issue-tracker-url":
			// issue-tracker-url = "http://www.example.com/issues"
			// A link to the issue tracker for the service.
			issueTrackerURL = definition
		case key == "version":
			packageVersion = definition
		case key == "sdk-version":
			// sdk-version = "^3.9.0"
			// The Dart SDK version constraint for the generated package.
			sdkVersion = definition
		case key == "part-file":
			partFileReference = definition
		case key == "extra-exports":
			// extra-export = "export 'package:google_cloud_gax/gax.dart' show Any; export 'package:google_cloud_gax/gax.dart' show Status;"
			// Dart `export` statements that should be appended after any imports.
			exports = strings.FieldsFunc(definition, func(c rune) bool { return c == ';' })
			for i := range exports {
				exports[i] = strings.TrimSpace(exports[i])
			}
		case key == "extra-imports":
			// extra-imports = "dart:math;package:my_package/my_file.dart"
			// Dart imports that should be included in the generated file.
			extraImports := strings.FieldsFunc(definition, func(c rune) bool { return c == ';' })
			for _, imp := range extraImports {
				annotate.imports[strings.TrimSpace(imp)] = true
			}
		case key == "dependencies":
			// dependencies = "http, googleapis_auth"
			// A list of dependencies to add to pubspec.yaml. This can be used to add dependencies for hand-written code.
			dependencies = strings.Split(definition, ",")
			for i := range dependencies {
				dependencies[i] = strings.TrimSpace(dependencies[i])
			}
		case key == "dev-dependencies":
			devDependencies = strings.Split(definition, ",")
		case key == "not-for-publication":
			value, err := strconv.ParseBool(definition)
			if err != nil {
				return fmt.Errorf(
					"cannot convert `not-for-publication` value %q to boolean: %w",
					definition,
					err,
				)
			}
			doNotPublish = value
		case key == "supports-sse":
			value, err := strconv.ParseBool(definition)
			if err != nil {
				return fmt.Errorf(
					"cannot convert `supports-sse` value %q to boolean: %w",
					definition,
					err,
				)
			}
			annotate.supportsSSE = value
		case key == "use-workspace":
			value, err := strconv.ParseBool(definition)
			if err != nil {
				return fmt.Errorf(
					"cannot convert `use-workspace` value %q to boolean: %w",
					definition,
					err,
				)
			}
			useWorkspace = value
		case key == "readme-after-title-text":
			// Markdown that will be inserted into the README.md after the title section.
			readMeAfterTitleText = definition
		case key == "readme-quickstart-text":
			// Markdown that will appear as a "Quickstart" section of README.md. Does not include
			// the section title, i.e., you probably want it to start with "## Getting Started"`
			// or similar.
			readMeQuickstartText = definition
		case key == "repository-url":
			repositoryURL = definition
		case strings.HasPrefix(key, "proto:"):
			// "proto:google.protobuf" = "package:google_cloud_protobuf/protobuf.dart"
			keys := strings.Split(key, ":")
			if len(keys) != 2 {
				return fmt.Errorf("key should be in the format proto:<proto-package>, got=%q", key)
			}
			protoPackage := keys[1]
			annotate.packageMapping[protoPackage] = definition
		case strings.HasPrefix(key, "prefix:"):
			// 'prefix:google.protobuf' = 'protobuf'
			keys := strings.Split(key, ":")
			if len(keys) != 2 {
				return fmt.Errorf("key should be in the format prefix:<proto-package>, got=%q", key)
			}
			protoPackage := keys[1]
			annotate.packagePrefixes[protoPackage] = definition
		case strings.HasPrefix(key, "package:"):
			// Version constraints for a package.
			//
			// Expressed as: 'package:<package name>' = '<version constraint>'
			// For example: 'package:http' = '^1.3.0'
			//
			// If the package is needed as a dependency, then this contract is used.
			annotate.dependencyConstraints[strings.TrimPrefix(key, "package:")] = definition
		}
	}

	origModel := annotate.model
	// Register any missing WKTs.
	annotate.registerMissingWkt()

	model := annotate.model

	// Traverse and annotate the enums defined in this API.
	for _, e := range model.Enums() {
		annotate.annotateEnum(e)
	}

	// Traverse and annotate the messages defined in this API.
	for _, m := range model.Messages() {
		annotate.annotateMessage(m)
	}

	services := model.Services()
	for _, s := range services {
		annotate.annotateService(s)
	}

	var fakes []string
	for _, s := range services {
		fakes = append(fakes, "Fake"+s.Name())
	}
	slices.Sort(fakes)

	// Remove our package self-reference.
	delete(annotate.imports, model.PackageName())

	// Add the import for ServiceClient and related functionality.
	if len(services) > 0 {
		annotate.imports[serviceClientImport] = true
		annotate.imports[retryImport] = true
	}

	// `protobuf.dart` defines `JsonEncodable`, which is needed by any API that defines an `enum` or `message`.
	annotate.imports[protobufImport] = true
	// `encoding.dart` defines primitive JSON encoding/decode methods, which are needed by any API that defines
	// an `enum` or `message`.
	annotate.imports[encodingImport] = true

	if len(services) > 0 && len(apiKeyEnvironmentVariables) == 0 {
		return errors.New("all packages that define a service must define 'api-keys-environment-variables'")
	}

	if issueTrackerURL == "" {
		return errors.New("all packages must define 'issue-tracker-url'")
	}

	if sdkVersion == "" {
		return errors.New("all packages must define 'sdk-version'")
	}
	sdkVersion, err := yamlScalar(sdkVersion)
	if err != nil {
		return err
	}

	pkgName = packageName(model, packageNameOverride)
	importedPackages := calculatePubPackages(annotate.imports)
	for _, d := range dependencies {
		importedPackages[d] = true
	}

	packageDependencies, err := calculateDependencies(importedPackages, annotate.dependencyConstraints, pkgName)
	if err != nil {
		return err
	}

	mainFileNameWithExtension := strcase.ToSnake(model.Name()) + ".dart"
	if libraryPathOverride != "" {
		mainFileNameWithExtension = libraryPathOverride
	}

	var exampleServiceName string
	var exampleMethodName string
	var exampleMethodRequestType string
	var exampleMethodResponseType string
	var exampleMethodReturnsValue bool

	if exampleService, exampleMethod := findExampleMethod(services); exampleService != nil && exampleMethod != nil {
		exampleServiceName = exampleService.Codec().(*serviceAnnotations).Name
		mAnn := exampleMethod.Codec().(*methodAnnotation)
		exampleMethodName = mAnn.Name
		exampleMethodRequestType = mAnn.RequestType
		exampleMethodResponseType = mAnn.ResponseType
		exampleMethodReturnsValue = mAnn.ReturnsValue
	}

	slices.Sort(devDependencies)
	docLines := formatDocComments(model.Description(), model)
	ann := &modelAnnotations{
		ExampleServiceName:        exampleServiceName,
		ExampleMethodName:         exampleMethodName,
		ExampleMethodRequestType:  exampleMethodRequestType,
		ExampleMethodResponseType: exampleMethodResponseType,
		ExampleMethodReturnsValue: exampleMethodReturnsValue,
		Parent:                    model,
		PackageName:               pkgName,
		PackageSkillName:          strings.ReplaceAll(pkgName, "_", "-"),
		PackageVersion:            packageVersion,
		SDKVersion:                sdkVersion,
		MainFileNameWithExtension: mainFileNameWithExtension,
		CopyrightYear:             generationYear,
		BoilerPlate: append(license.HeaderBulk(),
			"",
			" Code generated by sidekick. DO NOT EDIT."),
		DefaultHost: func() string {
			if len(services) > 0 {
				return services[0].DefaultHost()
			}
			return ""
		}(),
		DocLines:                   docLines,
		Imports:                    calculateImports(annotate.imports, pkgName, mainFileNameWithExtension),
		PartFileReference:          partFileReference,
		PackageDependencies:        packageDependencies,
		DevDependencies:            devDependencies,
		DoNotPublish:               doNotPublish,
		RepositoryURL:              repositoryURL,
		IssueTrackerURL:            issueTrackerURL,
		ReadMeAfterTitleText:       readMeAfterTitleText,
		ReadMeQuickstartText:       readMeQuickstartText,
		ApiKeyEnvironmentVariables: apiKeyEnvironmentVariables,
		Exports:                    exports,
		FakeList:                   strings.Join(fakes, ", "),
		ProtoPrefix:                protobufPrefix,
		UseWorkspace:               useWorkspace,
	}

	model.SetAnnotations(ann)
	if origModel != model {
		origModel.SetAnnotations(ann)
	}
	return nil
}

// calculatePubPackages returns a set of package names (e.g. "http"), given a
// set of imports (e.g. "package:http/http.dart as http").
func calculatePubPackages(imports map[string]bool) map[string]bool {
	packages := map[string]bool{}
	for imp := range imports {
		if name, hadPrefix := strings.CutPrefix(imp, "package:"); hadPrefix {
			name = strings.Split(name, "/")[0]
			packages[name] = true
		}
	}
	return packages
}

// calculateDependencies calculates package dependencies given a set of
// package names (e.g. "http") and version constraints (e.g. {"http": "^1.2.3"}).
//
// Excludes packages that match the current package.
func calculateDependencies(packages map[string]bool, constraints map[string]string, curPkgName string) ([]packageDependency, error) {
	deps := []packageDependency{}

	for name := range packages {
		constraint := constraints[name]
		if name != curPkgName {
			if len(constraint) == 0 {
				return nil, fmt.Errorf("unknown version constraint for package %q (did you forget to add it to .sidekick.toml?)", name)
			}
			scalar, err := yamlScalar(constraint)
			if err != nil {
				return nil, err
			}
			deps = append(deps, packageDependency{Name: name, Constraint: scalar})
		}
	}
	sort.SliceStable(deps, func(i, j int) bool {
		return deps[i].Name < deps[j].Name
	})

	return deps, nil
}

// yamlScalar formats s as a YAML scalar, quoting it only when YAML requires it,
// e.g. "^3.9.0" is returned as-is but ">=3.9.0 <4.0.0" is quoted.
func yamlScalar(s string) (string, error) {
	b, err := yaml.Marshal(s)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}

// calculateImports generates Dart import statements given a set of imports.
//
// For example:
// `{"dart:io": true, "package:http/http.dart as http": true}` to
// `{"import 'dart:io';", "", "import 'package:http/http.dart' as http;"}`.
func calculateImports(imports map[string]bool, curPkgName string, curMainFileName string) []string {
	var dartImports []string
	var packageImports []string
	var localImports []string

	sortedImports := make([]string, 0, len(imports))
	for imp := range imports {
		sortedImports = append(sortedImports, imp)
	}
	sort.Strings(sortedImports)

	for _, imp := range sortedImports {
		parts := strings.SplitN(imp, ":", 2)
		if len(parts) != 2 {
			continue
		}
		scheme := parts[0]
		body := parts[1]

		if scheme == "dart" {
			dartImports = append(dartImports, formatImport(imp))
			continue
		} else if scheme == "package" {
			if after, ok := strings.CutPrefix(body, curPkgName+"/"); ok {
				pathOnly, _, _ := strings.Cut(after, " ")
				if pathOnly == curMainFileName {
					continue
				}

				// If the package is imported from the "src" directory, then remove
				// the "src/" prefix because the generated file is also in the "src/"
				// directory.
				localImports = append(localImports, formatImport(strings.TrimPrefix(after, "src/")))
			} else {
				packageImports = append(packageImports, formatImport(imp))
			}
		} else {
			panic("unknown import scheme: " + imp)
		}
	}

	var result []string
	if len(dartImports) > 0 {
		result = append(result, dartImports...)
	}

	if len(packageImports) > 0 {
		if len(result) > 0 {
			result = append(result, "")
		}
		result = append(result, packageImports...)
	}

	if len(localImports) > 0 {
		if len(result) > 0 {
			result = append(result, "")
		}
		result = append(result, localImports...)
	}

	return result
}

func formatImport(imp string) string {
	index := strings.IndexAny(imp, " ")
	if index != -1 {
		return fmt.Sprintf("import '%s'%s;", imp[0:index], imp[index:])
	}
	return fmt.Sprintf("import '%s';", imp)
}

func (annotate *annotateModel) annotateService(s *api.Service) {
	// Add a package:http import if we're generating a service.
	annotate.imports[httpImport] = true

	// Some methods are skipped.
	methods := language.FilterSlice(s.Methods(), func(m *api.Method) bool {
		return shouldGenerateMethod(m)
	})

	for i, m := range methods {
		annotate.annotateMethod(m)
		m.Codec().(*methodAnnotation).IsLast = (i == len(methods)-1)
	}
	ann := &serviceAnnotations{
		Name:        s.Name(),
		DocLines:    formatDocComments(s.Documentation(), annotate.model),
		Methods:     methods,
		FieldName:   strcase.ToLowerCamel(s.Name()),
		StructName:  s.Name(),
		DefaultHost: s.DefaultHost(),
		HasMethods:  len(methods) > 0,
	}
	s.SetAnnotations(ann)
}

func (annotate *annotateModel) annotateMessage(m *api.Message) {
	if _, omit := omitGeneration[m.ID()]; omit {
		// If the message is allowlisted as omitted, skip it completely.
		m.SetAnnotations(&messageAnnotation{
			OmitGeneration: true,
		})
		return
	}

	for _, f := range m.Fields() {
		annotate.annotateField(f)
	}
	for _, o := range m.OneOfs() {
		annotate.annotateOneOf(o)
	}
	for _, e := range m.Enums() {
		annotate.annotateEnum(e)
	}
	for _, m := range m.Messages() {
		annotate.annotateMessage(m)
	}

	constructorBody := ";"
	_, needsValidation := needsCtorValidation[m.ID()]
	if needsValidation {
		constructorBody = " {\n" +
			"    _validate();\n" +
			"  }"
	}

	toStringLines := createToStringLines(m)

	m.SetAnnotations(&messageAnnotation{
		Parent:          m,
		Name:            messageName(m),
		QualifiedName:   qualifiedName(m),
		DocLines:        formatDocComments(m.Documentation(), annotate.model),
		ConstructorBody: constructorBody,
		ToStringLines:   toStringLines,
		Model:           annotate.model,
	})
}

func createToStringLines(message *api.Message) []string {
	lines := []string{}

	for _, field := range message.Fields() {
		codec := field.Codec().(*fieldAnnotation)
		name := codec.Name

		// Don't generate toString() entries for lists, maps, or messages.
		if field.Repeated() || field.Typez() == api.TypezMessage || field.Typez() == api.TypezMap {
			continue
		}

		var value string
		if strings.Contains(name, "$") {
			value = "${" + name + "}"
		} else {
			value = "$" + name
		}

		if codec.Required {
			// 'name=$name',
			lines = append(lines, fmt.Sprintf("'%s=%s',", field.JSONName(), value))
		} else {
			// if (name != null) 'name=$name',
			lines = append(lines,
				fmt.Sprintf("if (%s != null) '%s=%s',", name, field.JSONName(), value))
		}
	}

	return lines
}

func (annotate *annotateModel) annotateMethod(method *api.Method) {
	// Ignore imports added from the input and output messages.
	if method.InputType().Codec() == nil {
		annotate.annotateMessage(method.InputType())
	}
	if method.OutputType().Codec() == nil {
		annotate.annotateMessage(method.OutputType())
	}

	// For 'GetOperation' mixins, we augment the method generation with
	// additional generic type parameters.
	isGetOperation := method.Name() == "GetOperation" &&
		method.OutputTypeID() == ".google.longrunning.Operation"
	if method.ID() == ".google.longrunning.Operations.GetOperation" {
		isGetOperation = false
	}

	pathInfoAnnotation := &pathInfoAnnotation{
		PathFmt: annotate.httpPathFmt(method, isGetOperation),
	}
	method.PathInfo().SetAnnotations(pathInfoAnnotation)

	bodyMessageName := method.PathInfo().BodyFieldPath()
	if bodyMessageName == "*" {
		bodyMessageName = "request"
	} else if bodyMessageName != "" {
		bodyMessageName = "request." + strcase.ToLowerCamel(bodyMessageName)
	}

	if method.OperationInfo() != nil {
		annotate.annotateOperationInfo(method.OperationInfo())
	}

	primaryBinding := method.PathInfo().Bindings()[0]
	queryParams := language.QueryParams(method, primaryBinding)
	queryLines := []string{}
	for _, field := range queryParams {
		queryLines = annotate.buildQueryLines(queryLines, "request.", false, "", field)
	}

	annotation := &methodAnnotation{
		Parent:              method,
		Name:                strcase.ToLowerCamel(method.Name()),
		RequestMethod:       strings.ToLower(primaryBinding.Verb()),
		RequestType:         annotate.resolveMessageName(method.InputType(), true),
		ResponseType:        annotate.resolveMessageName(method.OutputType(), true),
		DocLines:            formatDocComments(method.Documentation(), annotate.model),
		ReturnsValue:        !method.ReturnsEmpty(),
		BodyMessageName:     bodyMessageName,
		QueryLines:          queryLines,
		IsLROGetOperation:   isGetOperation,
		ServerSideStreaming: method.ServerSideStreaming(),
		EnableSSE:           method.ServerSideStreaming() && annotate.supportsSSE,
	}
	method.SetAnnotations(annotation)
}

func (annotate *annotateModel) annotateOperationInfo(operationInfo *api.OperationInfo) {
	response := annotate.model.Message(operationInfo.ResponseTypeID())
	metadata := annotate.model.Message(operationInfo.MetadataTypeID())

	operationInfo.SetAnnotations(&operationInfoAnnotation{
		ResponseType: annotate.resolveMessageName(response, false),
		MetadataType: annotate.resolveMessageName(metadata, false),
	})
}

func (annotate *annotateModel) annotateOneOf(oneof *api.OneOf) {
	oneof.SetAnnotations(&oneOfAnnotation{
		Name:     strcase.ToLowerCamel(oneof.Name()),
		DocLines: formatDocComments(oneof.Documentation(), annotate.model),
	})
}

func (annotate *annotateModel) annotateField(field *api.Field) {
	// Here, we calculate the nullability / required status of a field. For this
	// we use the proto field presence information.
	//
	// For edification of our readers:
	//   - proto 3 fields default to implicit presence
	//   - the 'optional' keyword changes a field to explicit presence
	//   - types like lists (repeated) and maps are always implicit presence
	//
	// Explicit presence means that you can know whether the user set a value or
	// not. Implicit presence means you can always retrieve a value; if one had
	// not been set, you'll see the default value for that type.
	//
	// We translate explicit presence (a optional annotation) to using a nullable
	// type for that field. We translate implicit presence (always returning some
	// value) to a non-null type.
	//
	// Some short-hand:
	//   - optional == explicit == nullable
	//   - implicit == non-nullable
	//   - lists and maps == implicit == non-nullable
	//   - singular message == explicit == nullable
	//
	// See also https://protobuf.dev/programming-guides/field_presence/.

	var implicitPresence bool

	if field.Repeated() || field.Map() {
		// Repeated fields and maps have implicit presence (non-nullable).
		implicitPresence = true
	} else if field.Typez() == api.TypezMessage {
		// In proto3, singular message fields have explicit presence and are nullable.
		implicitPresence = false
	} else {
		if field.IsOneOf() {
			// If this field is part of a oneof, it may or may not have a value; we
			// translate that as nullable (explicit presence).
			implicitPresence = false
		} else if field.Optional() {
			// The optional keyword makes the field have explicit presence (nullable).
			implicitPresence = false
		} else {
			// Proto3 does not track presence for basic types (implicit presence).
			implicitPresence = true
		}
	}

	// Calculate the default field value.
	defaultValue := ""
	constDefault := true
	fieldRequired := slices.Contains(field.Behavior(), api.FieldBehaviorRequired)
	if implicitPresence && !fieldRequired {
		switch {
		case field.Repeated():
			defaultValue = "const []"
		case field.Map():
			defaultValue = "const {}"
		case field.Typez() == api.TypezEnum:
			// The default value for enums are the generated MyEnum.$default field,
			// always set to the first value of that enum.
			typeName := annotate.resolveEnumName(annotate.model.Enum(field.TypezID()))
			defaultValue = fmt.Sprintf("%s.$default", typeName)
		default:
			defaultValue = defaultValues[field.Typez()].Value
			constDefault = defaultValues[field.Typez()].IsConst
		}
	}
	var toJson string
	if !implicitPresence {
		toJson = createNullableToJson(field)
	} else {
		toJson = createNonNullableToJson(field, annotate.model)
	}
	field.SetAnnotations(&fieldAnnotation{
		Name:                  fieldName(field),
		Type:                  annotate.fieldType(field),
		DocLines:              formatDocComments(field.Documentation(), annotate.model),
		Required:              implicitPresence,
		Nullable:              !implicitPresence,
		FieldBehaviorRequired: fieldRequired,
		DefaultValue:          defaultValue,
		FromJson:              annotate.createFromJsonLine(field, implicitPresence),
		ToJson:                toJson,
		ConstDefault:          constDefault,
	})
}

func (annotate *annotateModel) decoder(typez api.Typez, typeid string) string {
	switch typez {
	case api.TypezInt64,
		api.TypezSint64,
		api.TypezSfixed64:
		return "decodeInt64"
	case api.TypezFixed64,
		api.TypezUint64:
		return "decodeUint64"
	case api.TypezFloat,
		api.TypezDouble:
		return "decodeDouble"
	case api.TypezInt32,
		api.TypezFixed32,
		api.TypezSfixed32,
		api.TypezSint32,
		api.TypezUint32:
		return "decodeInt"
	case api.TypezBool:
		return "decodeBool"
	case api.TypezString:
		return "decodeString"
	case api.TypezBytes:
		return "decodeBytes"
	case api.TypezEnum:
		typeName := annotate.resolveEnumName(annotate.model.Enum(typeid))
		return fmt.Sprintf("%s.fromJson", typeName)
	case api.TypezMessage:
		typeName := annotate.resolveMessageName(annotate.model.Message(typeid), false)
		return fmt.Sprintf("%s.fromJson", typeName)
	default:
		panic(fmt.Sprintf("unsupported type: %d", typez))
	}
}

func (annotate *annotateModel) keyDecoder(typez api.Typez) string {
	// JSON objects can only contain string keys so non-String types need to use specialized decoders.
	// Supported key types are defined here:
	// https://protobuf.dev/programming-guides/proto3/#maps
	switch typez {
	case api.TypezString:
		return "decodeString"
	case api.TypezInt32, // Integer types that can be decoded as Dart `int`.
		api.TypezFixed32,
		api.TypezSfixed32,
		api.TypezSint32,
		api.TypezUint32,
		api.TypezInt64,
		api.TypezSint64,
		api.TypezSfixed64:
		return "decodeIntKey"
	case api.TypezUint64,
		api.TypezFixed64:
		return "decodeUint64Key"
	case api.TypezBool:
		return "decodeBoolKey"
	default:
		panic(fmt.Sprintf("unsupported key type: %d", typez))
	}
}

// encoder returns a string that encodes the given field name and a bool that indicates whether the
// field requires encoding.
//
// For example:
//
//	encoder(api.TypezString, "a_string_field") => ("a_string_field", false)
//	encoder(api.TypezMessage, "a_message_field") => ("a_message_field.toJson()", true)
func encoder(typez api.Typez, name string) (string, bool) {
	switch typez {
	case api.TypezInt64,
		api.TypezSint64,
		api.TypezSfixed64,
		api.TypezFixed64,
		api.TypezUint64:
		// All 64-bit integer types are encoded as strings. In Dart, these may be
		// represented as `int` or `BigInt`.
		return fmt.Sprintf("%s.toString()", name), true
	case api.TypezFloat,
		api.TypezDouble:
		// A special encoder is needed to handle NaN and Infinity.
		return fmt.Sprintf("encodeDouble(%s)", name), true
	case api.TypezInt32,
		api.TypezFixed32,
		api.TypezSfixed32,
		api.TypezSint32,
		api.TypezUint32:
		// All 32-bit integer types are encoded as JSON numbers.
		return name, false
	case api.TypezBool:
		return name, false
	case api.TypezString:
		return name, false
	case api.TypezBytes:
		return fmt.Sprintf("encodeBytes(%s)", name), true
	case api.TypezMessage, api.TypezEnum:
		return fmt.Sprintf("%s.toJson()", name), true
	default:
		panic(fmt.Sprintf("unsupported type: %d", typez))
	}
}

// keyEncoder returns a string that encodes the given field name and a bool that indicates whether the
// field requires encoding
//
// For example:
//
//	keyEncoder(api.TypezString, "e.key") => ("e.key", false)
//	keyEncoder(api.TypezInt32, "e.key") => ("e.key.toString()", true)
func keyEncoder(typez api.Typez, name string) (string, bool) {
	// JSON objects can only contain string keys so non-String types need to be encoded as strings.
	// Supported key types are defined here:
	// https://protobuf.dev/programming-guides/proto3/#maps
	switch typez {
	case api.TypezString:
		return name, false
	case api.TypezInt32,
		api.TypezFixed32,
		api.TypezSfixed32,
		api.TypezSint32,
		api.TypezUint32,
		api.TypezInt64,
		api.TypezSint64,
		api.TypezSfixed64,
		api.TypezUint64,
		api.TypezFixed64:
		return fmt.Sprintf("%s.toString()", name), true
	case api.TypezBool:
		return fmt.Sprintf("%s.toString()", name), true
	default:
		panic(fmt.Sprintf("unsupported key type: %d", typez))
	}
}

// canBeNull returns whether the given field can have a `null` JSON serialization.
func canBeNull(field *api.Field) bool {
	return !field.Repeated() && canHaveNullJsonSerialization[field.TypezID()]
}

func lookupMap(model *api.API, f *api.Field) *api.Map {
	if f.MapType() != nil {
		return f.MapType()
	}
	if model != nil {
		if m := model.Map(f.TypezID()); m != nil {
			return m
		}
	}
	panic(fmt.Sprintf("unable to lookup map type %q for field %q", f.TypezID(), f.ID()))
}

func (annotate *annotateModel) createFromJsonLine(field *api.Field, required bool) string {
	data := fmt.Sprintf("json['%s']", field.JSONName())

	defaultValue := "null"
	if required {
		switch {
		case field.Repeated():
			defaultValue = "[]"
		case field.Map():
			defaultValue = "{}"
		case field.Typez() == api.TypezEnum:
			// 'ExecutableCode_Language.$default'
			typeName := annotate.resolveEnumName(annotate.model.Enum(field.TypezID()))
			defaultValue = fmt.Sprintf("%s.$default", typeName)
		default:
			defaultValue = defaultValues[field.Typez()].Value
		}
	}

	// Parsers should accept `null` JSON values but consider the field to be
	// unset. `NullValue` and `Value` are exceptions to this rule, because their
	// serialization is/can be `null`.
	//
	// See https://protobuf.dev/programming-guides/json/#null-value
	if canBeNull(field) {
		decoder := annotate.decoder(field.Typez(), field.TypezID())
		return fmt.Sprintf("switch ((json.containsKey('%s'), json['%s'])) "+
			"{(false,_) => %s, "+
			"(true, Object? $1) => %s($1)}", field.JSONName(), field.JSONName(), defaultValue, decoder)
	}

	switch {
	// Value.NullValue is encoded as null in JSON so lists and map values must match on nullable objects.
	case field.Repeated():
		decoder := annotate.decoder(field.Typez(), field.TypezID())
		return fmt.Sprintf(
			"switch (%s) { null => %s, List<Object?> $1 => [for (final i in $1) %s(i)], "+
				"_ => throw const FormatException('\"%s\" is not a list') }",
			data, defaultValue, decoder, field.JSONName())
	case field.Map():
		mapType := lookupMap(annotate.model, field)
		keyType := mapType.Key().Typez()
		keyDecoder := annotate.keyDecoder(keyType)
		valueType := mapType.Value().Typez()
		valueTypeID := mapType.Value().TypezID()
		valueDecoder := annotate.decoder(valueType, valueTypeID)

		return fmt.Sprintf(
			"switch (%s) { null => %s, Map<String, Object?> $1 => {for (final e in $1.entries) %s(e.key): %s(e.value)}, "+
				"_ => throw const FormatException('\"%s\" is not an object') }",
			data, defaultValue, keyDecoder, valueDecoder, field.JSONName())
	}

	decoder := annotate.decoder(field.Typez(), field.TypezID())
	return fmt.Sprintf("switch (%s) { null => %s, Object $1 => %s($1)}", data, defaultValue, decoder)
}

func createNonNullableToJson(field *api.Field, model *api.API) string {
	name := fieldName(field)
	jsonName := field.JSONName()

	var rhs string
	switch {
	case field.Repeated():
		if encoder, encodingRequired := encoder(field.Typez(), "i"); encodingRequired {
			rhs = fmt.Sprintf(
				"[for (final i in %s) %s]",
				name, encoder)
		} else {
			rhs = name
		}
	case field.Map():
		mapType := lookupMap(model, field)
		keyType := mapType.Key().Typez()
		keyEncoder, keyEncodingRequired := keyEncoder(keyType, "e.key")
		valueType := mapType.Value().Typez()
		valueEncoder, valueEncodingRequired := encoder(valueType, "e.value")

		if keyEncodingRequired || valueEncodingRequired {
			rhs = fmt.Sprintf(
				"{for (final e in %s.entries) %s: %s}",
				name, keyEncoder, valueEncoder)
		} else {
			rhs = name
		}
	default:
		enc, _ := encoder(field.Typez(), name)
		rhs = enc
	}

	fieldRequired := slices.Contains(field.Behavior(), api.FieldBehaviorRequired)
	if fieldRequired {
		return fmt.Sprintf("'%s': %s", jsonName, rhs)
	}
	return fmt.Sprintf("if (%s.isNotDefault) '%s': %s", name, jsonName, rhs)
}

// createToJsonNullAwareLine creates a null-aware expression for JSON serialization.
func createToJsonNullAwareLine(field *api.Field) string {
	name := fieldName(field)

	// Check if the type requires encoding.
	_, required := encoder(field.Typez(), name)
	if !required {
		return name
	}

	// For types that require encoding (like Messages or 64-bit ints),
	// encoder appends ".toJson()" or ".toString()".
	// Passing "name?" results in "name?.toJson()" or "name?.toString()".
	enc, _ := encoder(field.Typez(), name+"?")
	return enc
}

// createNullableToJson creates a JSON element expression for map literals for nullable fields.
func createNullableToJson(field *api.Field) string {
	name := fieldName(field)
	jsonName := field.JSONName()

	// Float, Double, and Bytes use function-based encoders (e.g., `encodeDouble`, `encodeBytes`),
	// and certain fields (like `NullValue` or `Value`) can serialize to `null`.
	// Standalone function calls are not null-aware expressions, so we cannot use Dart's null-aware
	// map element syntax `?expression` with them. Instead, we use `if (name case final $1?)`
	// to safely extract the value before encoding.
	if field.Typez() == api.TypezFloat || field.Typez() == api.TypezDouble || field.Typez() == api.TypezBytes || canBeNull(field) {
		enc, _ := encoder(field.Typez(), "$1")
		return fmt.Sprintf("if (%s case final $1?) '%s': %s", name, jsonName, enc)
	}

	nullAware := createToJsonNullAwareLine(field)
	return fmt.Sprintf("'%s': ?%s", jsonName, nullAware)
}

// buildQueryLines builds a string or strings representing query parameters for the given field.
//
// Docs on the format are at
// https://github.com/googleapis/googleapis/blob/master/google/api/http.proto.
//
// Generally:
//   - primitives, lists of primitives and enums are supported
//   - repeated fields are passed as lists
//   - messages need to be unrolled and fields passed individually
//
// Parameters:
//   - result: The accumulated list of Dart code strings for query parameters.
//   - refPrefix: The Dart code prefix to access the field (e.g. "request.message?.").
//   - couldRefPrefixBeNull: Whether the expression referred to by refPrefix can be null.
//   - paramPrefix: The prefix for the HTTP query parameter name (e.g. "message.").
//   - field: The field to generate query parameters for.
//   - state: The API state for looking up types.
//
// Examples:
//
//	// String field "name" in "request" object.
//	buildQueryLines(result, "request.", false, "", nameField, state)
//	// Generates:
//	// if (request.name case final $1 when $1.isNotDefault) 'name=$1'
//
//	// Optional string field "name" in "request" object.
//	buildQueryLines(result, "request.", false, "", nameField, state)
//	// Generates:
//	// if (request.name case final $1?) 'name=$1'
//
//	// Nested field "sub.id" where "sub" is a message and "id" is an integer.
//	buildQueryLines(result, "request.sub?.", true, "sub.", idField, state)
//	// Generates:
//	// if (request.sub?.id case final $1? when $1.isNotDefault) 'sub.id=$1'
func (annotate *annotateModel) buildQueryLines(
	result []string, refPrefix string, couldRefPrefixBeNull bool,
	paramPrefix string, field *api.Field,
) []string {
	if field.Codec() == nil {
		annotate.annotateField(field)
	}
	codec := field.Codec().(*fieldAnnotation)

	ref := fmt.Sprintf("%s%s", refPrefix, fieldName(field))
	param := fmt.Sprintf("%s%s", paramPrefix, field.JSONName())

	var preamble string
	if codec.Nullable {
		preamble = fmt.Sprintf("if (%s case final $1?) '%s'", ref, param)
	} else {
		if couldRefPrefixBeNull {
			preamble = fmt.Sprintf("if (%s case final $1? when $1.isNotDefault) '%s'", ref, param)
		} else {
			preamble = fmt.Sprintf("if (%s case final $1 when $1.isNotDefault) '%s'", ref, param)
		}
	}

	switch {
	case field.Repeated():
		// Handle lists; these should be lists of strings or other primitives.
		switch field.Typez() {
		case api.TypezString:
			return append(result, fmt.Sprintf("%s: $1", preamble))
		case api.TypezEnum:
			return append(result, fmt.Sprintf("%s: $1.map((e) => e.value)", preamble))
		case api.TypezBool, api.TypezInt32, api.TypezUint32, api.TypezSint32,
			api.TypezFixed32, api.TypezSfixed32, api.TypezInt64,
			api.TypezUint64, api.TypezSint64, api.TypezFixed64, api.TypezSfixed64,
			api.TypezFloat, api.TypezDouble:
			return append(result, fmt.Sprintf("%s: $1.map((e) => '$e')", preamble))
		case api.TypezBytes:
			return append(result, fmt.Sprintf("%s: $1.map((e) => encodeBytes(e)!)", preamble))
		default:
			slog.Error("unhandled list query param", "type", field.Typez())
			return append(result, fmt.Sprintf("/* unhandled list query param type: %d */", field.Typez()))
		}

	case field.Typez() == api.TypezMap:
		// Maps are not supported.
		slog.Error("unhandled query param", "type", "map")
		return append(result, fmt.Sprintf("/* unhandled query param type: %d */", field.Typez()))

	case field.Typez() == api.TypezMessage:
		deref := "."
		if codec.Nullable {
			deref = "?."
		}

		_, hasCustomEncoding := usesCustomEncoding[field.TypezID()]
		if hasCustomEncoding {
			// Example: 'fieldMask': fieldMask!.toJson()
			return append(result, fmt.Sprintf("%s: $1.toJson()", preamble))
		}

		message := annotate.model.Message(field.TypezID())
		// Unroll the fields for messages.
		for _, field := range message.Fields() {
			result = annotate.buildQueryLines(
				result, ref+deref, couldRefPrefixBeNull || codec.Nullable, param+".", field)
		}
		return result

	case field.Typez() == api.TypezString:
		if codec.Nullable {
			return append(result, fmt.Sprintf("'%s': ?%s", param, ref))
		}
		return append(result, fmt.Sprintf("%s: $1", preamble))
	case field.Typez() == api.TypezEnum:
		if codec.Nullable {
			return append(result, fmt.Sprintf("'%s': ?%s?.value", param, ref))
		}
		return append(result, fmt.Sprintf("%s: $1.value", preamble))
	case field.Typez() == api.TypezBool ||
		field.Typez() == api.TypezInt32 ||
		field.Typez() == api.TypezUint32 || field.Typez() == api.TypezSint32 ||
		field.Typez() == api.TypezFixed32 || field.Typez() == api.TypezSfixed32 ||
		field.Typez() == api.TypezInt64 ||
		field.Typez() == api.TypezUint64 || field.Typez() == api.TypezSint64 ||
		field.Typez() == api.TypezFixed64 || field.Typez() == api.TypezSfixed64 ||
		field.Typez() == api.TypezFloat || field.Typez() == api.TypezDouble:
		if codec.Nullable {
			return append(result, fmt.Sprintf("if (%s case final $1?) '%s': '${$1}'", ref, param))
		}
		return append(result, fmt.Sprintf("%s: '${$1}'", preamble))
	case field.Typez() == api.TypezBytes:
		return append(result, fmt.Sprintf("%s: encodeBytes($1)!", preamble))
	default:
		slog.Error("unhandled query param", "type", field.Typez())
		return append(result, fmt.Sprintf("/* unhandled query param type: %d */", field.Typez()))
	}
}

// httpPathFmt returns the path of the request URL of `method`, as the content
// of a Dart string literal. Every path variable becomes a call of
// `encodePathVariable` with its value from `request`, such as
// `/v1/${encodePathVariable(request.name, multiSegment: true)}`.
//
// For the `getOperation` mixin, `request` is the `Operation` to poll rather
// than the request message.
func (annotate *annotateModel) httpPathFmt(method *api.Method, isGetOperation bool) string {
	var builder strings.Builder
	t := method.PathInfo().Bindings()[0].PathTemplate()
	for _, segment := range t.Segments() {
		switch {
		case segment.Literal() != "":
			builder.WriteString("/")
			builder.WriteString(segment.Literal())
		case segment.Variable() != nil:
			// `Uri.replace(path:)` expects an encoded path, so the value must
			// be percent-encoded: otherwise `%2F` or `..` in a value would
			// address another resource.
			fmt.Fprintf(&builder, "/${encodePathVariable(%s, multiSegment: %t)}",
				annotate.pathVariableValue(method, segment.Variable(), isGetOperation),
				isMultiSegment(segment.Variable()))
		}
	}
	if t.Verb() != "" {
		builder.WriteString(":")
		builder.WriteString(t.Verb())
	}

	return builder.String()
}

// pathVariableValue returns the Dart expression for the value of a path
// variable as a `String`, such as `request.name`, `request.secret!.name` or
// `request.state.value`.
func (annotate *annotateModel) pathVariableValue(method *api.Method, variable *api.PathVariable, isGetOperation bool) string {
	fieldPath := variable.FieldPath()
	ref := "request"
	message := method.InputType()
	var field *api.Field
	for i, name := range fieldPath {
		if i > 0 {
			if field.Typez() != api.TypezMessage {
				slog.Error("path variable field is not a message", "field", field.Name(), "type", field.Typez())
				return fmt.Sprintf("/* path variable field is not a message: %s */", field.Name())
			}
			message = annotate.model.Message(field.TypezID())
			// Singular message fields are nullable.
			ref += "!"
		}
		idx := slices.IndexFunc(message.Fields(), func(f *api.Field) bool { return f.Name() == name })
		if idx == -1 {
			slog.Error("unknown path variable field", "field", name, "message", message.ID())
			return fmt.Sprintf("/* unknown path variable field: %s */", name)
		}
		field = message.Fields()[idx]
		if field.Codec() == nil {
			annotate.annotateField(field)
		}
		ref += "." + field.Codec().(*fieldAnnotation).Name
	}

	// In `getOperation`, `request` is the `Operation` to poll, whose `name` is
	// a `String?`.
	if field.Codec().(*fieldAnnotation).Nullable || isGetOperation {
		ref += "!"
	}

	switch {
	case field.Repeated() || field.Map():
		slog.Error("unhandled path variable type", "field", field.Name(), "type", "list or map")
		return fmt.Sprintf("/* unhandled path variable type: %d */", field.Typez())
	case field.Typez() == api.TypezString:
		return ref
	case field.Typez() == api.TypezEnum:
		return ref + ".value"
	case field.Typez() == api.TypezBool ||
		field.Typez() == api.TypezInt32 ||
		field.Typez() == api.TypezUint32 || field.Typez() == api.TypezSint32 ||
		field.Typez() == api.TypezFixed32 || field.Typez() == api.TypezSfixed32 ||
		field.Typez() == api.TypezInt64 ||
		field.Typez() == api.TypezUint64 || field.Typez() == api.TypezSint64 ||
		field.Typez() == api.TypezFixed64 || field.Typez() == api.TypezSfixed64 ||
		field.Typez() == api.TypezFloat || field.Typez() == api.TypezDouble:
		return ref + ".toString()"
	default:
		slog.Error("unhandled path variable type", "field", field.Name(), "type", field.Typez())
		return fmt.Sprintf("/* unhandled path variable type: %d */", field.Typez())
	}
}

func (annotate *annotateModel) annotateEnum(enum *api.Enum) {
	names := make(map[string]bool)
	enumValueToName := make(map[*api.EnumValue]string)
	useOriginalCase := false

	// Attempt to use Dart-style camelCase for enum values.
	// If there is a conflict, it must mean that there are enum values that differ only by case.
	// If there are values that differ only in case, use the original case for all enum values.
	values := enum.Values()
	for _, ev := range values {
		name := strcase.ToLowerCamel(ev.Name())
		if _, hasConflict := reservedNames[name]; hasConflict {
			name = name + deconflictChar
		}
		enumValueToName[ev] = name
		if _, ok := names[name]; ok {
			useOriginalCase = true
			break
		}
		names[name] = true
	}

	if useOriginalCase {
		for _, ev := range values {
			name := ev.Name()
			if _, hasConflict := reservedNames[name]; hasConflict {
				name = name + deconflictChar
			}
			enumValueToName[ev] = name
		}
	}

	defaultValue := ""
	if len(values) > 0 {
		defaultValue = enumValueToName[values[0]]
	}

	for _, ev := range values {
		annotate.annotateEnumValue(ev, enumValueToName)
	}

	enum.SetAnnotations(&enumAnnotation{
		Parent:       enum,
		Name:         enumName(enum),
		DocLines:     formatDocComments(enum.Documentation(), annotate.model),
		DefaultValue: defaultValue,
		Model:        annotate.model,
	})
}

func (annotate *annotateModel) annotateEnumValue(ev *api.EnumValue, enumValueToName map[*api.EnumValue]string) {
	ev.SetAnnotations(&enumValueAnnotation{
		Name:     enumValueToName[ev],
		DocLines: formatDocComments(ev.Documentation(), annotate.model),
	})
}

func (annotate *annotateModel) fieldType(f *api.Field) string {
	var out string

	switch f.Typez() {
	case api.TypezBool:
		out = "bool"
	case api.TypezInt32, api.TypezUint32, api.TypezSint32,
		api.TypezFixed32, api.TypezSfixed32:
		out = "int"
	case api.TypezInt64, api.TypezSint64, api.TypezSfixed64:
		out = "int"
	case api.TypezFixed64, api.TypezUint64:
		out = "BigInt"
	case api.TypezFloat, api.TypezDouble:
		out = "double"
	case api.TypezString:
		out = "String"
	case api.TypezBytes:
		out = "Uint8List"
	case api.TypezMap:
		mapType := lookupMap(annotate.model, f)
		key := annotate.fieldType(mapType.Key())
		val := annotate.fieldType(mapType.Value())
		out = "Map<" + key + ", " + val + ">"
	case api.TypezMessage:
		message := annotate.model.Message(f.TypezID())
		if message == nil {
			slog.Error("unable to lookup type", "id", f.TypezID())
			return ""
		}
		out = annotate.resolveMessageName(message, false)
	case api.TypezEnum:
		e := annotate.model.Enum(f.TypezID())
		if e == nil {
			slog.Error("unable to lookup type", "id", f.TypezID())
			return ""
		}
		out = annotate.resolveEnumName(e)
	default:
		slog.Error("unhandled fieldType", "type", f.Typez(), "id", f.TypezID())
	}

	if f.Repeated() {
		out = "List<" + out + ">"
	}

	return out
}

func (annotate *annotateModel) resolveEnumName(enum *api.Enum) string {
	annotate.updateUsedPackages(enum.Package())

	ref := enumName(enum)
	importPrefix, needsImportPrefix := annotate.packagePrefixes[enum.Package()]
	if needsImportPrefix {
		ref = importPrefix + "." + ref
	}
	return ref
}

func (annotate *annotateModel) resolveMessageName(message *api.Message, returnVoidForEmpty bool) string {
	if message == nil {
		slog.Error("unable to lookup type")
		return ""
	}

	if message.ID() == ".google.protobuf.Empty" && returnVoidForEmpty {
		return "void"
	}

	annotate.updateUsedPackages(message.Package())

	ref := messageName(message)
	importPrefix, needsImportPrefix := annotate.packagePrefixes[message.Package()]
	if needsImportPrefix {
		ref = importPrefix + "." + ref
	}
	return ref
}

func (annotate *annotateModel) updateUsedPackages(packageName string) {
	selfReference := annotate.model.PackageName() == packageName
	if !selfReference {
		// Use the packageMapping info to add any necessary import.
		dartImport, ok := annotate.packageMapping[packageName]
		if ok {
			importPrefix, needsImportPrefix := annotate.packagePrefixes[packageName]
			if needsImportPrefix {
				dartImport += " as " + importPrefix
			}
			annotate.imports[dartImport] = true
		}
	}
}

func (annotate *annotateModel) registerMissingWkt() {
	// If these definitions weren't provided by protoc then provide our own
	// placeholders.
	ab := api.NewAPIBuilderFrom(annotate.model)
	changed := false
	for _, message := range []struct {
		ID      string
		Name    string
		Package string
	}{
		{".google.protobuf.Any", "Any", "google.protobuf"},
		{".google.protobuf.Empty", "Empty", "google.protobuf"},
	} {
		msg := annotate.model.Message(message.ID)
		if msg == nil {
			ab.AddMessage(api.NewMessageBuilder().
				WithID(message.ID).
				WithName(message.Name).
				WithPackage(message.Package).
				Build())
			changed = true
		}
	}
	if changed {
		annotate.model = ab.BuildWithoutValidations()
	}
}

// findExampleMethod tries to find a service method that can be easily used as an
// example.
//
// It prefers methods:
// - whose input and output types are defined in the same package as the service
// - that do not return an empty message
// - whose request and response message types have no required fields
//
// That makes it easier to construct Dart examples that pass analysis, e.g. because
// they are not missing imports or are missing required constructor arguments.
func findExampleMethod(services []*api.Service) (*api.Service, *api.Method) {
	hasRequired := func(m *api.Message) bool {
		if m == nil {
			return false
		}
		for _, f := range m.Fields() {
			if slices.Contains(f.Behavior(), api.FieldBehaviorRequired) {
				return true
			}
		}
		return false
	}

	type exampleMethod struct {
		service                   *api.Service
		method                    *api.Method
		requestTypeInSamePackage  bool
		responseTypeInSamePackage bool
		returnsEmpty              bool
		requestTypeHasRequired    bool
		responseTypeHasRequired   bool
	}
	var candidates []exampleMethod
	for _, s := range services {
		if s.Codec() == nil {
			continue
		}
		inSamePackage := func(msg *api.Message) bool {
			return msg != nil && msg.Package() == s.Package()
		}
		sAnn := s.Codec().(*serviceAnnotations)
		for _, m := range sAnn.Methods {
			if !m.IsSimple() || m.OperationInfo() != nil || m.OutputTypeID() == ".google.longrunning.Operation" {
				continue
			}
			candidates = append(candidates, exampleMethod{
				service:                   s,
				method:                    m,
				requestTypeInSamePackage:  inSamePackage(m.InputType()),
				responseTypeInSamePackage: inSamePackage(m.OutputType()),
				returnsEmpty:              m.ReturnsEmpty(),
				requestTypeHasRequired:    hasRequired(m.InputType()),
				responseTypeHasRequired:   hasRequired(m.OutputType()),
			})
		}
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	// Comparator to sort candidates such that the "best" comes first.
	slices.SortFunc(candidates, func(a, b exampleMethod) int {
		boolToInt := func(b bool) int {
			if b {
				return 1
			}
			return 0
		}
		return cmp.Or(
			cmp.Compare(boolToInt(b.requestTypeInSamePackage), boolToInt(a.requestTypeInSamePackage)),
			cmp.Compare(boolToInt(b.responseTypeInSamePackage), boolToInt(a.responseTypeInSamePackage)),
			cmp.Compare(boolToInt(a.returnsEmpty), boolToInt(b.returnsEmpty)),
			cmp.Compare(boolToInt(a.responseTypeHasRequired), boolToInt(b.responseTypeHasRequired)),
			cmp.Compare(boolToInt(a.requestTypeHasRequired), boolToInt(b.requestTypeHasRequired)),
		)
	})

	return candidates[0].service, candidates[0].method
}
