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

package nodejs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/repometadata"
	"github.com/googleapis/librarian/internal/sample"
	"github.com/googleapis/librarian/internal/sources"
	"github.com/googleapis/librarian/internal/testhelper"
)

const googleapisDir = "../../testdata/googleapis"

func TestIsMixedLibrary(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want bool
	}{
		{
			name: "mixed library case",
			lib: &config.Library{
				Output: "packages/typeless-sample-bot",
				APIs:   nil,
			},
			want: true,
		},
		{
			name: "standard gapic lib",
			lib: &config.Library{
				Output: "packages/gapic-lib",
				APIs:   []*config.API{{Path: "google/example/v1"}},
			},
			want: false,
		},
		{
			name: "no output set",
			lib: &config.Library{
				Output: "",
				APIs:   nil,
			},
			want: false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := IsMixedLibrary(test.lib); got != test.want {
				t.Errorf("IsMixedLibrary() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestGenerate_MissingPackageName(t *testing.T) {
	cfg := &config.Config{
		Language: config.LanguageNodejs,
		Repo:     "googleapis/google-cloud-node",
	}
	for _, test := range []struct {
		name string
		lib  *config.Library
	}{
		{
			name: "nil nodejs config",
			lib: &config.Library{
				Name: "google-unrecognized-api",
			},
		},
		{
			name: "empty package name in nodejs config",
			lib: &config.Library{
				Name:   "google-unrecognized-api",
				Nodejs: &config.NodejsPackage{},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := Generate(t.Context(), cfg, test.lib, nil)
			if !errors.Is(err, errPackageNameRequired) {
				t.Errorf("got error %v, want %v", err, errPackageNameRequired)
			}
		})
	}
}

func TestBuildStagingSubdirName(t *testing.T) {
	for _, test := range []struct {
		name    string
		index   int
		apiPath string
		want    string
	}{
		{
			name:    "single api path",
			index:   0,
			apiPath: "google/bigtable/v2",
			want:    "0_google_bigtable_v2",
		},
		{
			name:    "second api path same version",
			index:   1,
			apiPath: "google/bigtable/admin/v2",
			want:    "1_google_bigtable_admin_v2",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := buildStagingSubdirName(test.index, test.apiPath)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDefaultOutput(t *testing.T) {
	for _, test := range []struct {
		name          string
		libName       string
		defaultOutput string
		want          string
	}{
		{
			name:          "standard",
			libName:       "google-cloud-batch",
			defaultOutput: "packages",
			want:          "packages/google-cloud-batch",
		},
		{
			name:          "empty default",
			libName:       "google-cloud-batch",
			defaultOutput: "",
			want:          "google-cloud-batch",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := DefaultOutput(test.libName, test.defaultOutput)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCompileProtosArgs(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want []string
	}{
		{
			name: "nil nodejs config",
			lib:  &config.Library{},
			want: []string{"src", "--no-comments"},
		},
		{
			name: "non-esm nodejs config",
			lib: &config.Library{
				Nodejs: &config.NodejsPackage{
					ESM: false,
				},
			},
			want: []string{"src", "--no-comments"},
		},
		{
			name: "esm nodejs config",
			lib: &config.Library{
				Nodejs: &config.NodejsPackage{
					ESM: true,
				},
			},
			want: []string{"esm/src", "--no-comments", "--esm"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := compileProtosArgs(test.lib)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildGeneratorArgs(t *testing.T) {
	absGoogleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		t.Fatal(err)
	}

	customBinDir := filepath.FromSlash("/custom/bin")
	t.Setenv("LIBRARIAN_BIN", customBinDir)
	customProtocPath := filepath.FromSlash("/custom/bin/protoc/v33.2/bin/protoc")
	defaultProtoc := &config.Protoc{Version: "33.2"}

	for _, test := range []struct {
		name    string
		api     *config.API
		library *config.Library
		want    []string
	}{
		{
			name: "basic case",
			api:  &config.API{Path: "google/cloud/secretmanager/v1"},
			library: &config.Library{
				Name: "google-cloud-secretmanager",
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/secretmanager",
				"--metadata",
				"--rest-numeric-enums",
			},
		},
		{
			name: "with explicit package name",
			api:  &config.API{Path: "google/cloud/secretmanager/v1"},
			library: &config.Library{
				Name: "google-cloud-accessapproval",
				Nodejs: &config.NodejsPackage{
					PackageName: "@google-cloud/access-approval",
				},
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/access-approval",
				"--metadata",
				"--rest-numeric-enums",
			},
		},
		{
			name: "with bundle config and extra params",
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					Mixins: "none",
				},
			},
			library: &config.Library{
				Name: "google-cloud-translate",
				Nodejs: &config.NodejsPackage{
					BundleConfig:          "google/cloud/translate/v3/translate_gapic.yaml",
					ExtraProtocParameters: []string{"auto-populate-field-oauth-scope"},
					HandwrittenLayer:      true,
					MainService:           "translate",
				},
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/translate",
				"--metadata",
				"--rest-numeric-enums",
				"--bundle-config", "google/cloud/translate/v3/translate_gapic.yaml",
				"--auto-populate-field-oauth-scope",
				"--handwritten-layer",
				"--main-service", "translate",
				"--mixins", "none",
			},
		},
		{
			name: "no grpc config",
			api:  &config.API{Path: "google/cloud/apigeeconnect/v1"},
			library: &config.Library{
				Name: "google-cloud-apigeeconnect",
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--service-yaml", "google/cloud/apigeeconnect/v1/apigeeconnect_1.yaml",
				"--package-name", "@google-cloud/apigeeconnect",
				"--metadata",
				"--rest-numeric-enums",
			},
		},
		{
			name: "no grpc config and no service config",
			api:  &config.API{Path: "google/cloud/fakefoo/v1"},
			library: &config.Library{
				Name: "google-cloud-fakefoo",
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--package-name", "@google-cloud/fakefoo",
				"--metadata",
				"--rest-numeric-enums",
			},
		},
		{
			name: "DIREGAPIC support",
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					DIREGAPIC: true,
				},
			},
			library: &config.Library{
				Name:   "google-cloud-secretmanager",
				Nodejs: &config.NodejsPackage{},
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/secretmanager",
				"--metadata",
				"--rest-numeric-enums",
				"--diregapic",
			},
		},
		{
			name: "ESM support",
			api:  &config.API{Path: "google/cloud/secretmanager/v1"},
			library: &config.Library{
				Name: "google-cloud-secretmanager",
				Nodejs: &config.NodejsPackage{
					ESM: true,
				},
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/secretmanager",
				"--metadata",
				"--rest-numeric-enums",
				"--format=esm",
			},
		},
		{
			name: "apis[].nodejs mixin override",
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					Mixins: "none",
				},
			},
			library: &config.Library{
				Name:   "google-cloud-secretmanager",
				Nodejs: &config.NodejsPackage{},
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/secretmanager",
				"--metadata",
				"--rest-numeric-enums",
				"--mixins", "none",
			},
		},
		{
			name: "api-level mixins override",
			api: &config.API{
				Path:   "google/cloud/secretmanager/v1",
				Mixins: &[]string{"google.longrunning.Operations", "google.cloud.location.Locations"},
			},
			library: &config.Library{
				Name: "google-cloud-secretmanager",
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/secretmanager",
				"--metadata",
				"--rest-numeric-enums",
				"--mixins", "google.longrunning.Operations;google.cloud.location.Locations",
			},
		},
		{
			name: "apis[].nodejs mixin override without package-level nodejs",
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					Mixins: "none",
				},
			},
			library: &config.Library{
				Name: "google-cloud-secretmanager",
			},
			want: []string{
				"gapic-generator-typescript",
				"--protoc=" + customProtocPath,
				"--common-proto-path=.",
				"-I", ".",
				"--output-dir", "staging",
				"--grpc-service-config", "google/cloud/secretmanager/v1/secretmanager_grpc_service_config.json",
				"--service-yaml", "google/cloud/secretmanager/v1/secretmanager_v1.yaml",
				"--package-name", "@google-cloud/secretmanager",
				"--metadata",
				"--rest-numeric-enums",
				"--mixins", "none",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			lib := Fill(test.library)
			nodejsAPI := resolveNodejsAPI(lib, test.api)
			got, err := buildGeneratorArgs(buildGeneratorArgsParams{
				generatorPath: "gapic-generator-typescript",
				protoc:        defaultProtoc,
				api:           test.api,
				library:       lib,
				googleapisDir: absGoogleapisDir,
				stagingDir:    "staging",
				nodejsAPI:     nodejsAPI,
			})
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildGeneratorArgs_SystemProtocFallback(t *testing.T) {
	absGoogleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		t.Fatal(err)
	}
	fakeSystemProtoc := createFakeSystemExecutable(t, "protoc")
	api := &config.API{Path: "google/cloud/secretmanager/v1"}
	library := Fill(&config.Library{Name: "google-cloud-secretmanager"})
	nodejsAPI := resolveNodejsAPI(library, api)

	for _, test := range []struct {
		name   string
		protoc *config.Protoc
	}{
		{
			name:   "nil protoc config falls back to system PATH",
			protoc: nil,
		},
		{
			name:   "empty protoc version falls back to system PATH",
			protoc: &config.Protoc{},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := buildGeneratorArgs(buildGeneratorArgsParams{
				generatorPath: "gapic-generator-typescript",
				protoc:        test.protoc,
				api:           api,
				library:       library,
				googleapisDir: absGoogleapisDir,
				stagingDir:    "staging",
				nodejsAPI:     nodejsAPI,
			})
			if err != nil {
				t.Fatal(err)
			}
			wantArg := "--protoc=" + fakeSystemProtoc
			if !slices.Contains(got, wantArg) {
				t.Errorf("expected generator args to contain %q, got: %v", wantArg, got)
			}
		})
	}
}

func TestBuildGeneratorArgs_Error(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	absGoogleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		t.Fatal(err)
	}
	api := &config.API{Path: "google/cloud/secretmanager/v1"}
	library := Fill(&config.Library{Name: "google-cloud-secretmanager"})
	nodejsAPI := resolveNodejsAPI(library, api)

	for _, test := range []struct {
		name   string
		protoc *config.Protoc
	}{
		{
			name:   "nil protoc config with empty PATH",
			protoc: nil,
		},
		{
			name:   "empty protoc version with empty PATH",
			protoc: &config.Protoc{},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildGeneratorArgs(buildGeneratorArgsParams{
				generatorPath: "gapic-generator-typescript",
				protoc:        test.protoc,
				api:           api,
				library:       library,
				googleapisDir: absGoogleapisDir,
				stagingDir:    "staging",
				nodejsAPI:     nodejsAPI,
			})
			if !errors.Is(err, exec.ErrNotFound) {
				t.Fatalf("buildGeneratorArgs() error = %v, want %v", err, exec.ErrNotFound)
			}
		})
	}
}

func TestMixinsArg(t *testing.T) {
	for _, test := range []struct {
		name string
		api  *config.API
		want string
	}{
		{
			name: "no mixins",
			api:  &config.API{Path: "google/cloud/secretmanager/v1"},
			want: "",
		},
		{
			name: "empty list",
			api: &config.API{
				Path:   "google/cloud/secretmanager/v1",
				Mixins: &[]string{},
			},
			want: "none",
		},
		{
			name: "list keeps configured order",
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Mixins: &[]string{
					"google.longrunning.Operations",
					"google.cloud.location.Locations",
					"google.iam.v1.IAMPolicy",
				},
			},
			want: "google.longrunning.Operations;google.cloud.location.Locations;google.iam.v1.IAMPolicy",
		},
		{
			name: "fallback to nodejs mixins",
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					Mixins: "google.cloud.location.Locations;google.longrunning.Operations",
				},
			},
			want: "google.cloud.location.Locations;google.longrunning.Operations",
		},
		{
			name: "nodejs config without mixins",
			api: &config.API{
				Path:   "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{DIREGAPIC: true},
			},
			want: "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := mixinsArg(test.api)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMixinsArg_Error(t *testing.T) {
	for _, test := range []struct {
		name    string
		api     *config.API
		wantErr error
	}{
		{
			name: "both mixins and nodejs mixins set",
			api: &config.API{
				Path:   "google/cloud/secretmanager/v1",
				Mixins: &[]string{"google.cloud.location.Locations"},
				Nodejs: &config.NodejsAPI{Mixins: "none"},
			},
			wantErr: ErrConflictingMixins,
		},
		{
			name: "empty mixins and nodejs mixins set",
			api: &config.API{
				Path:   "google/cloud/secretmanager/v1",
				Mixins: &[]string{},
				Nodejs: &config.NodejsAPI{Mixins: "none"},
			},
			wantErr: ErrConflictingMixins,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, gotErr := mixinsArg(test.api)
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("mixinsArg() error = %v, wantErr %v", gotErr, test.wantErr)
			}
		})
	}
}

func TestGenerateAPI(t *testing.T) {
	if testing.Short() {
		t.Skip("slow test: Node.js GAPIC code generation")
	}

	testhelper.RequireCommand(t, "gapic-generator-typescript")

	absGoogleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		t.Fatal(err)
	}

	repoRoot := t.TempDir()
	outDir := filepath.Join(repoRoot, "packages", "google-cloud-secretmanager")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	err = generateAPI(t.Context(), generateAPIParams{
		apiIndex:      0,
		api:           &config.API{Path: "google/cloud/secretmanager/v1"},
		library:       Fill(&config.Library{Name: "google-cloud-secretmanager", Output: outDir}),
		googleapisDir: absGoogleapisDir,
		repoRoot:      repoRoot,
		protoc:        &config.Protoc{Version: "33.2"},
	})
	if err != nil {
		t.Fatal(err)
	}

	stagingDir := filepath.Join(repoRoot, stagingDirName, "google-cloud-secretmanager", buildStagingSubdirName(0, "google/cloud/secretmanager/v1"))
	if _, err := os.Stat(stagingDir); err != nil {
		t.Errorf("expected staging directory to exist: %v", err)
	}
}

func TestGenerateAPI_MultipleVersions(t *testing.T) {
	if testing.Short() {
		t.Skip("slow test: Node.js GAPIC code generation")
	}

	testhelper.RequireCommand(t, "gapic-generator-typescript")
	absGoogleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		t.Fatal(err)
	}

	repoRoot := t.TempDir()
	library := Fill(&config.Library{
		Name: "google-cloud-secretmanager",
		APIs: []*config.API{
			{Path: "google/cloud/secretmanager/v1"},
			{Path: "google/cloud/secretmanager/v1beta2"},
		},
	})
	outDir := filepath.Join(repoRoot, "packages", library.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	library.Output = outDir

	for i, api := range library.APIs {
		t.Run(api.Path, func(t *testing.T) {
			if err := generateAPI(t.Context(), generateAPIParams{
				apiIndex:      i,
				api:           api,
				library:       library,
				googleapisDir: absGoogleapisDir,
				repoRoot:      repoRoot,
				protoc:        &config.Protoc{Version: "33.2"},
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
	for i, api := range library.APIs {
		version := filepath.Base(api.Path)
		stagingDir := filepath.Join(repoRoot, stagingDirName, library.Name, buildStagingSubdirName(i, api.Path))
		if _, err := os.Stat(stagingDir); err != nil {
			t.Errorf("expected staging directory for %s to exist: %v", version, err)
		}
	}
}

func TestRunPostProcessor(t *testing.T) {
	testhelper.RequireCommand(t, "gapic-node-processing")
	testhelper.RequireCommand(t, "compileProtos")

	repoRoot := t.TempDir()
	library := &config.Library{
		Name: "google-cloud-secretmanager",
		APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
	}
	outDir := filepath.Join(repoRoot, "packages", library.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	createStagingFixture(t, repoRoot, library.Name, []string{"v1", "v1beta1"})

	cfg := &config.Config{
		Language: config.LanguageNodejs,
		Repo:     "googleapis/google-cloud-node",
	}
	if err := runPostProcessor(t.Context(), cfg, library, "", repoRoot, outDir); err != nil {
		t.Fatal(err)
	}
	// Verify that the package staging directory is successfully cleaned up
	if _, err := os.Stat(filepath.Join(repoRoot, stagingDirName, library.Name)); !errors.Is(err, fs.ErrNotExist) {
		t.Error("expected package staging directory to be removed after post-processing")
	}
	// Verify that the top-level staging parent folder itself remains intact to support parallel executions
	if _, err := os.Stat(filepath.Join(repoRoot, stagingDirName)); err != nil {
		t.Error("expected top-level staging directory to remain intact")
	}
}

func TestRunPostProcessor_RemovesOwlBotYaml(t *testing.T) {
	testhelper.RequireCommand(t, "gapic-node-processing")
	testhelper.RequireCommand(t, "compileProtos")

	repoRoot := t.TempDir()
	library := &config.Library{
		Name: "google-cloud-test",
		APIs: []*config.API{{Path: "google/cloud/test/v1"}},
	}
	outDir := filepath.Join(repoRoot, "packages", library.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create staging structure with a .OwlBot.yaml file.
	stagingBase := filepath.Join(repoRoot, stagingDirName, library.Name, "v1")
	srcDir := filepath.Join(stagingBase, "src", "v1")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "index.ts"), []byte("export {};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	protoDir := filepath.Join(stagingBase, "protos", "google", "cloud", "test", "v1")
	if err := os.MkdirAll(protoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(protoDir, "test.proto"), []byte("syntax = \"proto3\";\npackage google.cloud.test.v1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stagingBase, ".OwlBot.yaml"), []byte("deep-copy-regex:\n  - source: /owl-bot-staging\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{Language: config.LanguageNodejs}
	if err := runPostProcessor(t.Context(), cfg, library, "", repoRoot, outDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outDir, ".OwlBot.yaml")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("expected .OwlBot.yaml to be removed after post-processing")
	}
}

func TestRunPostProcessor_RemovesCloudCommonResourcesProto(t *testing.T) {
	testhelper.RequireCommand(t, "gapic-node-processing")
	testhelper.RequireCommand(t, "compileProtos")

	repoRoot := t.TempDir()
	library := &config.Library{
		Name: "google-cloud-test",
		APIs: []*config.API{{Path: "google/cloud/test/v1"}},
	}
	outDir := filepath.Join(repoRoot, "packages", library.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create staging structure with a common_resources.proto file.
	stagingBase := filepath.Join(repoRoot, stagingDirName, library.Name, "v1")
	srcDir := filepath.Join(stagingBase, "src", "v1")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "index.ts"), []byte("export {};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	protoDir := filepath.Join(stagingBase, "protos", "google", "cloud", "test", "v1")
	if err := os.MkdirAll(protoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(protoDir, "test.proto"), []byte("syntax = \"proto3\";\npackage google.cloud.test.v1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stagingBase, "protos", cloudCommonResourcesProto), []byte("syntax = \"proto3\";\npackage google.cloud;\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{Language: config.LanguageNodejs}
	if err := runPostProcessor(t.Context(), cfg, library, "", repoRoot, outDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "protos", cloudCommonResourcesProto)); !errors.Is(err, fs.ErrNotExist) {
		t.Error("expected common_resources.proto to be removed after post-processing")
	}
}

func TestRunPostProcessor_CustomScripts(t *testing.T) {
	testhelper.RequireCommand(t, "gapic-node-processing")
	testhelper.RequireCommand(t, "compileProtos")
	testhelper.RequireCommand(t, "node")
	testhelper.RequireCommand(t, "npx")

	repoRoot := t.TempDir()
	library := &config.Library{
		Name: "google-cloud-secretmanager",
		APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
		Keep: []string{"librarian.js", ".readme-partials.yaml"},
	}
	outDir := filepath.Join(repoRoot, "packages", library.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	stagingBase := filepath.Join(repoRoot, stagingDirName, library.Name, "v1")
	srcDir := filepath.Join(stagingBase, "src", "v1")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(srcDir, "index.ts"),
		[]byte("export {SecretManagerServiceClient} from './secret_manager_service_client';\n"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	protoDir := filepath.Join(stagingBase, "protos", "google", "cloud", "secretmanager", "v1")
	if err := os.MkdirAll(protoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	protoContent := "syntax = \"proto3\";\npackage google.cloud.secretmanager.v1;\n"
	if err := os.WriteFile(filepath.Join(protoDir, "service.proto"), []byte(protoContent), 0o644); err != nil {
		t.Fatal(err)
	}
	librarianJS := filepath.Join(outDir, "librarian.js")
	if err := os.WriteFile(librarianJS, []byte("const fs = require('fs');\nfs.writeFileSync('librarian-ran.txt', 'yes');\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	readmePartials := filepath.Join(outDir, ".readme-partials.yaml")
	if err := os.WriteFile(readmePartials, []byte("introduction: 'intro text'\nbody: 'body text'"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Language: config.LanguageNodejs,
		Repo:     "googleapis/google-cloud-node",
	}
	if err := runPostProcessor(t.Context(), cfg, library, "", repoRoot, outDir); err != nil {
		t.Fatal(err)
	}
	// Verify package staging directory is cleaned up
	if _, err := os.Stat(filepath.Join(repoRoot, stagingDirName, library.Name)); !errors.Is(err, fs.ErrNotExist) {
		t.Error("expected package staging directory to be removed after post-processing")
	}
	// Verify parent folder remains intact
	if _, err := os.Stat(filepath.Join(repoRoot, stagingDirName)); err != nil {
		t.Error("expected top-level staging directory to remain intact")
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "librarian-ran.txt")); err != nil {
		t.Errorf("expected librarian.js to run and create librarian-ran.txt in repoRoot: %v", err)
	}
	readmePath := filepath.Join(outDir, "README.md")
	content, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatal(err)
	}
	contentStr := string(content)
	if !strings.Contains(contentStr, "intro text") {
		t.Errorf("expected README.md to contain introduction, got:\n%s", contentStr)
	}
	if !strings.Contains(contentStr, "body text") {
		t.Errorf("expected README.md to contain body, got:\n%s", contentStr)
	}
}

func TestRunPostProcessor_PreservesFiles(t *testing.T) {
	testhelper.RequireCommand(t, "gapic-node-processing")
	testhelper.RequireCommand(t, "compileProtos")

	repoRoot := t.TempDir()
	library := &config.Library{
		Name: "google-cloud-test",
		APIs: []*config.API{{Path: "google/cloud/test/v1"}},
		Keep: []string{"README.md", ".readme-partials.yaml", "system-test/.eslintrc.yml"},
	}
	outDir := filepath.Join(repoRoot, "packages", library.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	createStagingFixture(t, repoRoot, library.Name, []string{"v1"})

	readmeContent := "# Test README"
	if err := os.WriteFile(filepath.Join(outDir, "README.md"), []byte(readmeContent), 0o644); err != nil {
		t.Fatal(err)
	}
	partialsContent := "introduction: ''\nbody: ''"
	if err := os.WriteFile(filepath.Join(outDir, ".readme-partials.yaml"), []byte(partialsContent), 0o644); err != nil {
		t.Fatal(err)
	}
	eslintContent := "extends: eslint:recommended"
	eslintDir := filepath.Join(outDir, "system-test")
	if err := os.MkdirAll(eslintDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(eslintDir, ".eslintrc.yml"), []byte(eslintContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Language: config.LanguageNodejs,
		Repo:     "googleapis/google-cloud-node",
	}
	if err := runPostProcessor(t.Context(), cfg, library, "", repoRoot, outDir); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(outDir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != readmeContent {
		t.Errorf("README.md content = %q, want %q", string(got), readmeContent)
	}
	if _, err := os.Stat(filepath.Join(outDir, ".readme-partials.yaml")); err != nil {
		t.Errorf("expected .readme-partials.yaml to be preserved: %v", err)
	}
	gotEslint, err := os.ReadFile(filepath.Join(outDir, "system-test", ".eslintrc.yml"))
	if err != nil {
		t.Fatalf("expected system-test/.eslintrc.yml to be preserved: %v", err)
	}
	if string(gotEslint) != eslintContent {
		t.Errorf("system-test/.eslintrc.yml content = %q, want %q", string(gotEslint), eslintContent)
	}
}

func TestRestoreCopyrightYear(t *testing.T) {
	for _, test := range []struct {
		name  string
		dir   string
		year  string
		input string
		want  string
	}{
		{
			name:  "replaces year in src",
			dir:   "src",
			year:  "2020",
			input: "// Copyright 2026 Google LLC\n",
			want:  "// Copyright 2020 Google LLC\n",
		},
		{
			name:  "replaces year in test",
			dir:   "test",
			year:  "2019",
			input: "// Copyright 2026 Google LLC\n",
			want:  "// Copyright 2019 Google LLC\n",
		},
		{
			name:  "empty year is no-op",
			dir:   "src",
			year:  "",
			input: "// Copyright 2026 Google LLC\n",
			want:  "// Copyright 2026 Google LLC\n",
		},
		{
			name:  "no match is no-op",
			dir:   "src",
			year:  "2020",
			input: "// No copyright here\n",
			want:  "// No copyright here\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			dir := filepath.Join(outDir, test.dir)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "index.ts")
			if err := os.WriteFile(file, []byte(test.input), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := restoreCopyrightYear(outDir, test.year); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRestoreCopyrightYear_SkipsMissingDirs(t *testing.T) {
	outDir := t.TempDir()
	if err := restoreCopyrightYear(outDir, "2020"); err != nil {
		t.Fatal(err)
	}
}

func TestRestoreCopyrightYear_IgnoresNonSourceFiles(t *testing.T) {
	outDir := t.TempDir()
	srcDir := filepath.Join(outDir, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := []byte("// Copyright 2020 Google LLC\n")
	file := filepath.Join(srcDir, "resource.json")
	if err := os.WriteFile(file, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := restoreCopyrightYear(outDir, "2025"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Errorf("mismatch: got %q, want %q", got, content)
	}
}

func TestGenerate(t *testing.T) {
	if testing.Short() {
		t.Skip("slow test: Node.js code generation")
	}
	// Prepend the Librarian Node.js tools directory to PATH so testhelper.RequireCommand
	// finds binaries installed by librarian install.
	if binDir, err := getBinDir(); err == nil {
		t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	testhelper.RequireCommand(t, "gapic-generator-typescript")
	testhelper.RequireCommand(t, "gapic-node-processing")
	testhelper.RequireCommand(t, "compileProtos")
	absGoogleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		t.Fatal(err)
	}

	repoRoot := t.TempDir()
	libraries := []*config.Library{
		{
			Name: "google-cloud-secretmanager",
			APIs: []*config.API{
				{Path: "google/cloud/secretmanager/v1"},
			},
		},
		{
			Name: "google-cloud-configdelivery",
			APIs: []*config.API{
				{Path: "google/cloud/configdelivery/v1"},
			},
		},
	}
	for _, library := range libraries {
		library.Output = filepath.Join(repoRoot, "packages", library.Name)
	}

	cfg := &config.Config{
		Language: config.LanguageNodejs,
		Repo:     "googleapis/google-cloud-node",
		Tools: &config.Tools{
			Protoc: &config.Protoc{Version: "33.2"},
		},
	}
	for _, library := range libraries {
		if err := Generate(t.Context(), cfg, Fill(library), &sources.Sources{Googleapis: absGoogleapisDir}); err != nil {
			t.Fatal(err)
		}
	}

	for _, library := range libraries {
		if _, err := os.Stat(library.Output); err != nil {
			t.Errorf("expected output directory for %q to exist: %v", library.Name, err)
		}
	}
}

// TestGenerate_NoAPIs verifies that Generate succeeds for a mixed library with no APIs
// and runs the post-processor on completion.
func TestGenerate_NoAPIs(t *testing.T) {
	testGenerateSuccess(t, nil, []string{".repo-metadata.json", "README.md"})
}

// TestGenerate_SkippedV1SmallAPI verifies that Generate skips the deprecated v1small API
// and still runs the post-processor on completion.
func TestGenerate_SkippedV1SmallAPI(t *testing.T) {
	testGenerateSuccess(t, []*config.API{{Path: "google/cloud/compute/v1small"}}, []string{".repo-metadata.json", "README.md"})
}

// TestGenerate_SingleAPI verifies that Generate succeeds for a single API and runs
// the post-processor on completion.
func TestGenerate_SingleAPI(t *testing.T) {
	testGenerateSuccess(t, []*config.API{{Path: "google/cloud/secretmanager/v1"}}, nil)
}

// TestGenerate_MultipleAPIsSucceed verifies that Generate succeeds when all APIs in a
// multi-API library succeed in parallel, and runs the post-processor on completion.
func TestGenerate_MultipleAPIsSucceed(t *testing.T) {
	testGenerateSuccess(t, []*config.API{
		{Path: "google/cloud/secretmanager/v1"},
		{Path: "google/cloud/secretmanager/v1beta2"},
		{Path: "google/cloud/configdelivery/v1"},
		{Path: "google/cloud/workflows/v1"},
		{Path: "google/cloud/workflows/executions/v1"},
	}, nil)
}

// TestGenerate_PartialAPIFailure_Error verifies that when one API fails while others
// succeed, Generate returns the error and skips post-processing.
func TestGenerate_PartialAPIFailure_Error(t *testing.T) {
	testGenerateAPIFailure(t, []*config.API{
		{Path: "google/cloud/secretmanager/v1"},
		{Path: "google/cloud/secretmanager/v1beta2"},
		{Path: "google/cloud/nonexistent/v1"},
		{Path: "google/cloud/configdelivery/v1"},
		{Path: "google/cloud/workflows/v1"},
	})
}

// TestGenerate_AllAPIsFail_Error verifies that when every API fails, Generate
// returns the error and skips post-processing.
func TestGenerate_AllAPIsFail_Error(t *testing.T) {
	testGenerateAPIFailure(t, []*config.API{
		{Path: "google/cloud/nonexistent/v1"},
		{Path: "google/cloud/nonexistent/v2"},
		{Path: "google/cloud/nonexistent/v3"},
		{Path: "google/cloud/nonexistent/v4"},
	})
}

func TestCopyMissingProtos(t *testing.T) {
	googleapisDir := t.TempDir()
	outDir := t.TempDir()

	srcProto := filepath.Join(googleapisDir, "google", "logging", "type", "log_severity.proto")
	if err := os.MkdirAll(filepath.Dir(srcProto), 0o755); err != nil {
		t.Fatal(err)
	}
	srcContent := []byte("syntax = \"proto3\";\npackage google.logging.type;\n")
	if err := os.WriteFile(srcProto, srcContent, 0o644); err != nil {
		t.Fatal(err)
	}

	listDir := filepath.Join(outDir, "src", "v1")
	if err := os.MkdirAll(listDir, 0o755); err != nil {
		t.Fatal(err)
	}

	existingProto := filepath.Join(outDir, "protos", "google", "cloud", "foo", "v1", "existing.proto")
	if err := os.MkdirAll(filepath.Dir(existingProto), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(existingProto, []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	entries := []string{
		// Already exists relative to listDir - should be skipped.
		"../../protos/google/cloud/foo/v1/existing.proto",
		// Missing proto with "protos/" prefix - should be copied.
		"../../protos/google/logging/type/log_severity.proto",
		// Entry without "protos/" prefix - should be skipped.
		"../../other/google/cloud/foo/v1/no_protos_prefix.proto",
	}
	listData, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	listPath := filepath.Join(listDir, "foo_proto_list.json")
	if err := os.WriteFile(listPath, listData, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := copyMissingProtos(googleapisDir, outDir); err != nil {
		t.Fatal(err)
	}

	copiedPath := filepath.Join(outDir, "protos", "google", "logging", "type", "log_severity.proto")
	got, err := os.ReadFile(copiedPath)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(srcContent), string(got)); diff != "" {
		t.Errorf("copied proto content mismatch (-want +got):\n%s", diff)
	}

	existingContent, err := os.ReadFile(existingProto)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("existing", string(existingContent)); diff != "" {
		t.Errorf("existing proto should not be overwritten (-want +got):\n%s", diff)
	}
}

func TestCopySamplesFromStaging(t *testing.T) {
	stagingDir := t.TempDir()
	outDir := t.TempDir()

	for _, v := range []struct {
		version         string
		sampleContent   string
		metadataContent string
	}{
		{version: "v1", sampleContent: "console.log('v1');", metadataContent: `{"snippets":[]}`},
		{version: "v1beta1", metadataContent: `{"snippets":["beta"]}`},
	} {
		samplesDir := filepath.Join(stagingDir, v.version, "samples", "generated", v.version)
		if err := os.MkdirAll(samplesDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if v.sampleContent != "" {
			if err := os.WriteFile(filepath.Join(samplesDir, "sample.js"), []byte(v.sampleContent), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(samplesDir, "snippet_metadata_google.cloud.test."+v.version+".json"), []byte(v.metadataContent), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := copySamplesFromStaging(stagingDir, outDir); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		path string
		want string
	}{
		{
			name: "v1 sample file",
			path: filepath.Join(outDir, "samples", "generated", "v1", "sample.js"),
			want: "console.log('v1');",
		},
		{
			name: "v1 metadata",
			path: filepath.Join(outDir, "samples", "generated", "v1", "snippet_metadata_google.cloud.test.v1.json"),
			want: `{"snippets":[]}`,
		},
		{
			name: "v1beta1 metadata",
			path: filepath.Join(outDir, "samples", "generated", "v1beta1", "snippet_metadata_google.cloud.test.v1beta1.json"),
			want: `{"snippets":["beta"]}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := os.ReadFile(test.path)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCopySamplesFromStaging_NonExistentDir(t *testing.T) {
	if err := copySamplesFromStaging(filepath.Join(t.TempDir(), "does-not-exist"), t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestCopySamplesFromStaging_SkipsNonDirectory(t *testing.T) {
	stagingDir := t.TempDir()
	outDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(stagingDir, "file.txt"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}
	sampleDir := filepath.Join(stagingDir, "v1", "samples")
	if err := os.MkdirAll(sampleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sampleDir, "sample.js"), []byte("console.log()"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copySamplesFromStaging(stagingDir, outDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "samples", "sample.js")); err != nil {
		t.Errorf("expected sample.js to be copied: %v", err)
	}
}

func TestGenerateAPI_NoProtos(t *testing.T) {
	googleapisDir := t.TempDir()
	repoRoot := t.TempDir()

	// Create an API directory with no .proto files.
	apiPath := "google/cloud/emptyapi/v1"
	apiDir := filepath.Join(googleapisDir, apiPath)
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Write a non-proto file so the directory is not empty.
	if err := os.WriteFile(filepath.Join(apiDir, "BUILD.bazel"), []byte("# empty"), 0o644); err != nil {
		t.Fatal(err)
	}

	library := Fill(&config.Library{
		Name:   "google-cloud-emptyapi",
		Output: filepath.Join(repoRoot, "packages", "google-cloud-emptyapi"),
	})
	if err := generateAPI(t.Context(), generateAPIParams{
		apiIndex:      0,
		api:           &config.API{Path: apiPath},
		library:       library,
		googleapisDir: googleapisDir,
		repoRoot:      repoRoot,
	}); err == nil {
		t.Fatal("expected error for API directory with no proto files")
	}
}

func createStagingFixture(t *testing.T, repoRoot, libName string, versions []string) {
	t.Helper()
	for _, v := range versions {
		stagingBase := filepath.Join(repoRoot, stagingDirName, libName, v)
		srcDir := filepath.Join(stagingBase, "src", v)
		if err := os.MkdirAll(srcDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(srcDir, "index.ts"), []byte("export {};\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		protoDir := filepath.Join(stagingBase, "protos", "google", "cloud", "test", v)
		if err := os.MkdirAll(protoDir, 0o755); err != nil {
			t.Fatal(err)
		}
		protoContent := fmt.Sprintf("syntax = \"proto3\";\npackage google.cloud.test.%s;\n", v)
		if err := os.WriteFile(filepath.Join(protoDir, "service.proto"), []byte(protoContent), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWriteRepoMetadata(t *testing.T) {
	absGoogleapisDir, err := filepath.Abs(googleapisDir)
	if err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Language: config.LanguageNodejs,
		Repo:     "googleapis/google-cloud-node",
	}
	for _, test := range []struct {
		name    string
		library *config.Library
		want    func() *repometadata.RepoMetadata
	}{
		{
			name: "no overrides",
			library: &config.Library{
				Name: "google-cloud-secretmanager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
			},
			want: func() *repometadata.RepoMetadata {
				w := sample.RepoMetadata()
				w.DistributionName = "@google-cloud/secretmanager"
				w.Language = cfg.Language
				w.Repo = cfg.Repo
				w.ClientDocumentation = "https://cloud.google.com/nodejs/docs/reference/secretmanager/latest"
				w.ProductDocumentation = "https://cloud.google.com/secret-manager/docs"
				return w
			},
		},
		{
			name: "client documentation override",
			library: &config.Library{
				Name: "google-cloud-secretmanager",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Nodejs: &config.NodejsPackage{
					ClientDocumentationOverride: "https://custom.docs.com/ref",
				},
			},
			want: func() *repometadata.RepoMetadata {
				w := sample.RepoMetadata()
				w.DistributionName = "@google-cloud/secretmanager"
				w.Language = cfg.Language
				w.Repo = cfg.Repo
				w.ClientDocumentation = "https://custom.docs.com/ref"
				w.ProductDocumentation = "https://cloud.google.com/secret-manager/docs"
				return w
			},
		},
		{
			name: "default version override",
			library: &config.Library{
				Name: "google-cloud-secretmanager",
				APIs: []*config.API{
					{Path: "google/cloud/secretmanager/v1"},
					{Path: "google/cloud/secretmanager/v1beta"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v1beta",
				},
			},
			want: func() *repometadata.RepoMetadata {
				w := sample.RepoMetadata()
				w.DistributionName = "@google-cloud/secretmanager"
				w.Language = cfg.Language
				w.Repo = cfg.Repo
				w.ClientDocumentation = "https://cloud.google.com/nodejs/docs/reference/secretmanager/latest"
				w.ProductDocumentation = "https://cloud.google.com/secret-manager/docs"
				w.DefaultVersion = "v1beta"
				return w
			},
		},
		{
			name: "metadata name and name pretty overrides",
			library: &config.Library{
				Name: "google-cloud-dialogflow-cx",
				APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
				Nodejs: &config.NodejsPackage{
					MetadataNameOverride: "dialogflow-cx",
					NamePrettyOverride:   "Dialogflow CX API",
				},
			},
			want: func() *repometadata.RepoMetadata {
				w := sample.RepoMetadata()
				w.DistributionName = "@google-cloud/dialogflow-cx"
				w.Language = cfg.Language
				w.Repo = cfg.Repo
				w.ClientDocumentation = "https://cloud.google.com/nodejs/docs/reference/dialogflow-cx/latest"
				w.ProductDocumentation = "https://cloud.google.com/secret-manager/docs"
				w.Name = "dialogflow-cx"
				w.NamePretty = "Dialogflow CX API"
				return w
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			if err := writeRepoMetadata(cfg, Fill(test.library), absGoogleapisDir, outDir); err != nil {
				t.Fatal(err)
			}
			got, err := repometadata.Read(outDir)
			if err != nil {
				t.Fatal(err)
			}
			want := test.want()
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWriteRepoMetadata_NoAPIs(t *testing.T) {
	cfg := &config.Config{Language: config.LanguageNodejs}
	library := Fill(&config.Library{Name: "google-cloud-test"})
	if err := writeRepoMetadata(cfg, library, "", t.TempDir()); err != nil {
		t.Errorf("expected nil error for library with no APIs, got: %v", err)
	}
}

func TestRunPostProcessor_CustomScripts_RootRelativePath(t *testing.T) {
	testhelper.RequireCommand(t, "gapic-node-processing")
	testhelper.RequireCommand(t, "compileProtos")
	testhelper.RequireCommand(t, "node")
	testhelper.RequireCommand(t, "npx")
	repoRoot := t.TempDir()
	library := &config.Library{
		Name: "google-cloud-secretmanager",
		APIs: []*config.API{{Path: "google/cloud/secretmanager/v1"}},
		Keep: []string{"librarian.js"},
	}

	outDir := filepath.Join(repoRoot, "packages", library.Name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// This script uses a path relative to the repository root.
	// This only works if the script is executed from repoRoot.
	relPath := filepath.Join("packages", library.Name, "output.txt")
	script := fmt.Sprintf("const fs = require('fs');\nfs.writeFileSync('%s', 'success');\n", relPath)

	librarianJS := filepath.Join(outDir, "librarian.js")
	if err := os.WriteFile(librarianJS, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	createStagingFixture(t, repoRoot, library.Name, []string{"v1"})
	cfg := &config.Config{
		Language: config.LanguageNodejs,
		Repo:     "googleapis/google-cloud-node",
	}

	if err := runPostProcessor(t.Context(), cfg, library, "", repoRoot, outDir); err != nil {
		t.Fatal(err)
	}
	// The file should have been created at outDir/output.txt
	if _, err := os.Stat(filepath.Join(outDir, "output.txt")); err != nil {
		t.Errorf("expected librarian.js to create output.txt using root-relative path: %v", err)
	}
}

func TestResolveNodejsAPI(t *testing.T) {
	for _, test := range []struct {
		name    string
		library *config.Library
		api     *config.API
		want    *config.NodejsAPI
	}{
		{
			name:    "not found, returns defaults",
			library: &config.Library{},
			api:     &config.API{Path: "google/cloud/secretmanager/v1"},
			want: &config.NodejsAPI{
				Path:             "google/cloud/secretmanager/v1",
				AdditionalProtos: []string{cloudCommonResourcesProto},
			},
		},
		{
			name:    "found in config, appends to defaults",
			library: &config.Library{},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					AdditionalProtos: []string{"other.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:             "google/cloud/secretmanager/v1",
				AdditionalProtos: []string{cloudCommonResourcesProto, "other.proto"},
			},
		},
		{
			name: "found in config, package and api level union",
			library: &config.Library{
				Nodejs: &config.NodejsPackage{
					AdditionalProtos: []string{"pkg.proto"},
				},
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					AdditionalProtos: []string{"api.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:             "google/cloud/secretmanager/v1",
				AdditionalProtos: []string{cloudCommonResourcesProto, "pkg.proto", "api.proto"},
			},
		},
		{
			name: "deduplicates protos",
			library: &config.Library{
				Nodejs: &config.NodejsPackage{
					AdditionalProtos: []string{cloudCommonResourcesProto, "other.proto"},
				},
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					AdditionalProtos: []string{"other.proto", "more.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:             "google/cloud/secretmanager/v1",
				AdditionalProtos: []string{cloudCommonResourcesProto, "other.proto", "more.proto"},
			},
		},
		{
			name:    "DIREGAPIC support",
			library: &config.Library{},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					DIREGAPIC: true,
				},
			},
			want: &config.NodejsAPI{
				Path:             "google/cloud/secretmanager/v1",
				AdditionalProtos: []string{cloudCommonResourcesProto},
				DIREGAPIC:        true,
			},
		},
		{
			name:    "omit common resources is true",
			library: &config.Library{},
			api: &config.API{
				Path: "google/api/cloudquotas/v1",
				Nodejs: &config.NodejsAPI{
					OmitCommonResources: true,
				},
			},
			want: &config.NodejsAPI{
				Path:                "google/api/cloudquotas/v1",
				OmitCommonResources: true,
				AdditionalProtos:    nil,
			},
		},
		{
			name: "omit common resources is true, package-level additional protos preserved",
			library: &config.Library{
				Nodejs: &config.NodejsPackage{
					AdditionalProtos: []string{"pkg.proto"},
				},
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					OmitCommonResources: true,
				},
			},
			want: &config.NodejsAPI{
				Path:                "google/cloud/secretmanager/v1",
				OmitCommonResources: true,
				AdditionalProtos:    []string{"pkg.proto"},
			},
		},
		{
			name:    "omit common resources is true, api-level additional protos preserved",
			library: &config.Library{},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					OmitCommonResources: true,
					AdditionalProtos:    []string{"api.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:                "google/cloud/secretmanager/v1",
				OmitCommonResources: true,
				AdditionalProtos:    []string{"api.proto"},
			},
		},
		{
			name: "omit common resources is true, package-level and api-level protos combined",
			library: &config.Library{
				Nodejs: &config.NodejsPackage{
					AdditionalProtos: []string{"pkg.proto"},
				},
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					OmitCommonResources: true,
					AdditionalProtos:    []string{"api.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:                "google/cloud/secretmanager/v1",
				OmitCommonResources: true,
				AdditionalProtos:    []string{"pkg.proto", "api.proto"},
			},
		},
		{
			name: "omit common resources is false, all preserved",
			library: &config.Library{
				Nodejs: &config.NodejsPackage{
					AdditionalProtos: []string{"pkg.proto"},
				},
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					OmitCommonResources: false,
					AdditionalProtos:    []string{"api.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:                "google/cloud/secretmanager/v1",
				OmitCommonResources: false,
				AdditionalProtos:    []string{cloudCommonResourcesProto, "pkg.proto", "api.proto"},
			},
		},
		{
			name: "duplicated protos",
			library: &config.Library{
				Nodejs: &config.NodejsPackage{
					AdditionalProtos: []string{"pkg.proto", "dup.proto"},
				},
			},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					OmitCommonResources: true,
					AdditionalProtos:    []string{"dup.proto", "api.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:                "google/cloud/secretmanager/v1",
				OmitCommonResources: true,
				AdditionalProtos:    []string{"pkg.proto", "dup.proto", "api.proto"},
			},
		},
		{
			name:    "exclude protos preserved",
			library: &config.Library{},
			api: &config.API{
				Path: "google/cloud/secretmanager/v1",
				Nodejs: &config.NodejsAPI{
					ExcludeProtos: []string{"exclude1.proto", "exclude2.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:             "google/cloud/secretmanager/v1",
				AdditionalProtos: []string{cloudCommonResourcesProto},
				ExcludeProtos:    []string{"exclude1.proto", "exclude2.proto"},
			},
		},
		{
			name: "package-level and api-level with all fields",
			library: &config.Library{
				Nodejs: &config.NodejsPackage{
					AdditionalProtos: []string{"pkg.proto"},
				},
			},
			api: &config.API{
				Path: "google/cloud/compute/v1",
				Nodejs: &config.NodejsAPI{
					DIREGAPIC:           true,
					Mixins:              "none",
					OmitCommonResources: true,
					AdditionalProtos:    []string{"api.proto"},
					ExcludeProtos:       []string{"exclude.proto"},
				},
			},
			want: &config.NodejsAPI{
				Path:                "google/cloud/compute/v1",
				DIREGAPIC:           true,
				OmitCommonResources: true,
				AdditionalProtos:    []string{"pkg.proto", "api.proto"},
				ExcludeProtos:       []string{"exclude.proto"},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := resolveNodejsAPI(test.library, test.api)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCollectProtos(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name       string
		setupFiles []string
		nodejsAPI  *config.NodejsAPI
		want       []string
	}{
		{
			name: "collects protos from api directory",
			setupFiles: []string{
				"google/cloud/secretmanager/v1/resources.proto",
				"google/cloud/secretmanager/v1/service.proto",
			},
			nodejsAPI: &config.NodejsAPI{
				Path: "google/cloud/secretmanager/v1",
			},
			want: []string{
				"google/cloud/secretmanager/v1/resources.proto",
				"google/cloud/secretmanager/v1/service.proto",
			},
		},
		{
			name: "collects nested protos from subdirectories",
			setupFiles: []string{
				"google/cloud/aiplatform/v1/schema/io_format.proto",
				"google/cloud/aiplatform/v1/service.proto",
			},
			nodejsAPI: &config.NodejsAPI{
				Path: "google/cloud/aiplatform/v1",
			},
			want: []string{
				"google/cloud/aiplatform/v1/schema/io_format.proto",
				"google/cloud/aiplatform/v1/service.proto",
			},
		},
		{
			name: "appends additional protos",
			setupFiles: []string{
				"google/cloud/secretmanager/v1/service.proto",
			},
			nodejsAPI: &config.NodejsAPI{
				Path:             "google/cloud/secretmanager/v1",
				AdditionalProtos: []string{"google/cloud/common_resources.proto"},
			},
			want: []string{
				"google/cloud/secretmanager/v1/service.proto",
				"google/cloud/common_resources.proto",
			},
		},
		{
			name: "excludes protos from api directory",
			setupFiles: []string{
				"google/cloud/secretmanager/v1/resources.proto",
				"google/cloud/secretmanager/v1/service.proto",
			},
			nodejsAPI: &config.NodejsAPI{
				Path:          "google/cloud/secretmanager/v1",
				ExcludeProtos: []string{"google/cloud/secretmanager/v1/resources.proto"},
			},
			want: []string{
				"google/cloud/secretmanager/v1/service.proto",
			},
		},
		{
			name: "excludes non-matching proto is no-op",
			setupFiles: []string{
				"google/cloud/secretmanager/v1/service.proto",
			},
			nodejsAPI: &config.NodejsAPI{
				Path:          "google/cloud/secretmanager/v1",
				ExcludeProtos: []string{"nonexistent.proto"},
			},
			want: []string{
				"google/cloud/secretmanager/v1/service.proto",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			googleapisDir := t.TempDir()
			for _, file := range test.setupFiles {
				path := filepath.Join(googleapisDir, file)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("syntax = \"proto3\";"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := collectProtos(googleapisDir, test.nodejsAPI)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCollectProtos_Error(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name       string
		setupFiles []string
		nodejsAPI  *config.NodejsAPI
		wantErr    error
	}{
		{
			name: "directory not found",
			nodejsAPI: &config.NodejsAPI{
				Path: "google/cloud/nonexistent/v1",
			},
			wantErr: fs.ErrNotExist,
		},
		{
			name:       "no proto files found",
			setupFiles: []string{"google/cloud/secretmanager/v1/BUILD.bazel"},
			nodejsAPI: &config.NodejsAPI{
				Path: "google/cloud/secretmanager/v1",
			},
			wantErr: errProtoNotFound,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			googleapisDir := t.TempDir()
			for _, file := range test.setupFiles {
				path := filepath.Join(googleapisDir, file)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, err := collectProtos(googleapisDir, test.nodejsAPI)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("collectProtos() error = %v, wantErr = %v", err, test.wantErr)
			}
		})
	}
}

func TestInjectV1SmallExports(t *testing.T) {
	for _, test := range []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "successfully injects",
			input: "import * as v1 from './v1';\nimport * as v1beta from './v1beta';\nexport {v1, v1beta};\nexport default {v1, v1beta};\n",
			want:  "import * as v1small from './v1small';\nimport * as v1 from './v1';\nimport * as v1beta from './v1beta';\nexport {v1small, v1, v1beta};\nexport default {v1small, v1, v1beta};\n",
		},
		{
			name:  "skips if already injected",
			input: "import * as v1small from './v1small';\nimport * as v1 from './v1';\nexport {v1small, v1};\n",
			want:  "import * as v1small from './v1small';\nimport * as v1 from './v1';\nexport {v1small, v1};\n",
		},
		{
			name:    "fails if v1 import missing",
			input:   "import * as v1beta from './v1beta';\nexport {v1, v1beta};\n",
			wantErr: true,
		},
		{
			name:    "fails if v1 export missing",
			input:   "import * as v1 from './v1';\nexport {v1beta};\n",
			wantErr: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			outDir := t.TempDir()
			srcDir := filepath.Join(outDir, "src")
			if err := os.MkdirAll(srcDir, 0o755); err != nil {
				t.Fatal(err)
			}
			indexPath := filepath.Join(srcDir, "index.ts")
			if err := os.WriteFile(indexPath, []byte(test.input), 0o644); err != nil {
				t.Fatal(err)
			}

			err := injectV1SmallExports(outDir)
			if (err != nil) != test.wantErr {
				t.Errorf("injectV1SmallExports() error = %v, wantErr %v", err, test.wantErr)
				return
			}
			if test.wantErr {
				return
			}

			got, err := os.ReadFile(indexPath)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.want, string(got)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestResolveDefaultVersion(t *testing.T) {
	for _, test := range []struct {
		name string
		lib  *config.Library
		want string
	}{
		{
			name: "default to first API path",
			lib: &config.Library{
				APIs: []*config.API{
					{Path: "google/cloud/test/v3"},
					{Path: "google/cloud/test/v4"},
				},
			},
			want: "v3",
		},
		{
			name: "no APIs or override",
			lib:  &config.Library{},
			want: "",
		},
		{
			name: "override",
			lib: &config.Library{
				APIs: []*config.API{
					{Path: "google/cloud/test/v3"},
					{Path: "google/cloud/test/v4"},
				},
				Nodejs: &config.NodejsPackage{
					DefaultVersion: "v4",
				},
			},
			want: "v4",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := resolveDefaultVersion(test.lib)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMoveKeep(t *testing.T) {
	for _, test := range []struct {
		name        string
		setup       func(t *testing.T, srcDir string)
		filesToKeep []string
		wantFiles   []string
		unexpected  []string
	}{
		{
			name: "moves existing files successfully",
			setup: func(t *testing.T, srcDir string) {
				if err := os.MkdirAll(filepath.Join(srcDir, "subdir"), 0o755); err != nil {
					t.Fatal(err)
				}
				for _, file := range []string{"file1.txt", "subdir/file2.txt"} {
					if err := os.WriteFile(filepath.Join(srcDir, file), []byte("content"), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			},
			filesToKeep: []string{"file1.txt", "subdir/file2.txt"},
			wantFiles:   []string{"file1.txt", "subdir/file2.txt"},
		},
		{
			name: "skips missing files without error",
			setup: func(t *testing.T, srcDir string) {
				if err := os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("content1"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			filesToKeep: []string{"file1.txt", "missing.txt"},
			wantFiles:   []string{"file1.txt"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			srcDir := t.TempDir()
			dstDir := t.TempDir()
			test.setup(t, srcDir)
			if err := moveKeep(test.filesToKeep, srcDir, dstDir); err != nil {
				t.Fatal(err)
			}
			for _, f := range test.wantFiles {
				path := filepath.Join(dstDir, f)
				if _, err := os.Stat(path); err != nil {
					t.Errorf("file %s does not exist in destination: %v", path, err)
				}
			}
		})
	}
}

func TestMoveKeep_Errors(t *testing.T) {
	for _, test := range []struct {
		name        string
		setup       func(t *testing.T, srcDir, dstDir string)
		filesToKeep []string
		wantErr     error
	}{
		{
			name: "mkdir failure when target parent is a regular file",
			setup: func(t *testing.T, srcDir, dstDir string) {
				if err := os.MkdirAll(filepath.Join(srcDir, "subdir"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(srcDir, "subdir", "file.txt"), []byte("content"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dstDir, "subdir"), []byte("not-a-dir"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			filesToKeep: []string{"subdir/file.txt"},
			wantErr:     syscall.ENOTDIR,
		},
		{
			name: "rename failure when target is an existing directory",
			setup: func(t *testing.T, srcDir, dstDir string) {
				if err := os.WriteFile(filepath.Join(srcDir, "file.txt"), []byte("content"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(dstDir, "file.txt"), 0o755); err != nil {
					t.Fatal(err)
				}
			},
			filesToKeep: []string{"file.txt"},
			wantErr:     os.ErrExist,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			srcDir := t.TempDir()
			dstDir := t.TempDir()
			test.setup(t, srcDir, dstDir)
			err := moveKeep(test.filesToKeep, srcDir, dstDir)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("moveKeep() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestRequireCachedTool(t *testing.T) {
	tempBin := t.TempDir()
	t.Setenv("LIBRARIAN_BIN", tempBin)
	nodeBinDir := filepath.Join(tempBin, "nodejs_tools", "bin")
	if err := os.MkdirAll(nodeBinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	toolPath := filepath.Join(nodeBinDir, "compileProtos")
	if err := os.WriteFile(toolPath, []byte("#!/bin/sh"), 0o755); err != nil {
		t.Fatal(err)
	}

	gotPath, err := requireCachedTool("compileProtos")
	if err != nil {
		t.Errorf("requireCachedTool(%q) unexpected error = %v", "compileProtos", err)
	}
	if gotPath != toolPath {
		t.Errorf("requireCachedTool(%q) = %q, want %q", "compileProtos", gotPath, toolPath)
	}
}

func TestRequireCachedTool_Error(t *testing.T) {
	for _, test := range []struct {
		name     string
		setup    func(t *testing.T, binDir string)
		toolName string
		wantErr  error
	}{
		{
			name: "returns errToolNotInstalled when tool is missing from cache",
			setup: func(t *testing.T, binDir string) {
			},
			toolName: "missingTool",
			wantErr:  errToolNotInstalled,
		},
		{
			name: "returns errToolNotInstalled when tool path is a directory",
			setup: func(t *testing.T, binDir string) {
				dirPath := filepath.Join(binDir, "dirTool")
				if err := os.MkdirAll(dirPath, 0o755); err != nil {
					t.Fatal(err)
				}
			},
			toolName: "dirTool",
			wantErr:  errToolNotInstalled,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tempBin := t.TempDir()
			t.Setenv("LIBRARIAN_BIN", tempBin)
			nodeBinDir := filepath.Join(tempBin, "nodejs_tools", "bin")
			if err := os.MkdirAll(nodeBinDir, 0o755); err != nil {
				t.Fatal(err)
			}
			test.setup(t, nodeBinDir)
			_, err := requireCachedTool(test.toolName)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("requireCachedTool(%q) error = %v, wantErr %v", test.toolName, err, test.wantErr)
			}
		})
	}
}

func createFakeSystemExecutable(t *testing.T, binaryName string) string {
	t.Helper()
	tempDir := t.TempDir()
	fakePath := filepath.Join(tempDir, binaryName)
	testhelper.WriteExecutable(t, fakePath, "#!/bin/sh\nexit 0\n")
	t.Setenv("PATH", tempDir+string(filepath.ListSeparator)+os.Getenv("PATH"))
	return fakePath
}

func setupFakeNodejsTools(t *testing.T) {
	t.Helper()
	tempBin := t.TempDir()
	t.Setenv("LIBRARIAN_BIN", tempBin)
	nodeBinDir := filepath.Join(tempBin, "nodejs_tools", "bin")
	if err := os.MkdirAll(nodeBinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	createFakeSystemExecutable(t, "protoc")
	for _, tool := range []string{"gapic-generator-typescript", "gapic-node-processing", "compileProtos"} {
		testhelper.WriteExecutable(t, filepath.Join(nodeBinDir, tool), "#!/bin/sh\nexit 0\n")
	}
}

func testGenerateSuccess(t *testing.T, apis []*config.API, keep []string) {
	t.Helper()
	setupFakeNodejsTools(t)
	cfg := &config.Config{Language: config.LanguageNodejs, Repo: "googleapis/google-cloud-node"}
	outDir := filepath.Join(t.TempDir(), "packages", "google-cloud-secretmanager")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	owlBotFile := filepath.Join(outDir, ".OwlBot.yaml")
	if err := os.WriteFile(owlBotFile, []byte("deep-copy-regex:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	library := Fill(&config.Library{Name: "google-cloud-secretmanager", Output: outDir, APIs: apis, Keep: keep})
	if err := Generate(t.Context(), cfg, library, &sources.Sources{Googleapis: googleapisDir}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(owlBotFile); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected .OwlBot.yaml to be removed by post-processor, got err = %v", err)
	}
}

func testGenerateAPIFailure(t *testing.T, apis []*config.API) {
	t.Helper()
	setupFakeNodejsTools(t)
	cfg := &config.Config{Language: config.LanguageNodejs, Repo: "googleapis/google-cloud-node"}
	outDir := filepath.Join(t.TempDir(), "packages", "google-cloud-secretmanager")
	library := Fill(&config.Library{Name: "google-cloud-secretmanager", Output: outDir, APIs: apis})
	gotErr := Generate(t.Context(), cfg, library, &sources.Sources{Googleapis: googleapisDir})
	if !errors.Is(gotErr, fs.ErrNotExist) {
		t.Errorf("Generate() error = %v, want %v", gotErr, fs.ErrNotExist)
	}
	if _, err := os.Stat(filepath.Join(outDir, ".repo-metadata.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected post-processor not to run on error, but .repo-metadata.json stat err = %v", err)
	}
}
