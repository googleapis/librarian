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

package maven

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestInstall(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)
	localMvnDir := filepath.Join(tmpDir, "sdk-platform-java", "gapic-generator-java")
	if err := os.MkdirAll(filepath.Join(localMvnDir, "target"), 0o755); err != nil {
		t.Fatal(err)
	}
	mockPOM := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <parent>
    <groupId>com.google.api.generator</groupId>
    <version>2.28.0-SNAPSHOT</version>
  </parent>
  <artifactId>gapic-generator-java</artifactId>
</project>`
	if err := os.WriteFile(filepath.Join(localMvnDir, "pom.xml"), []byte(mockPOM), 0o644); err != nil {
		t.Fatal(err)
	}
	mockJarPath := filepath.Join(localMvnDir, "target", "gapic-generator-java-2.28.0-SNAPSHOT.jar")
	if err := os.WriteFile(mockJarPath, []byte("local gapic jar content"), 0o644); err != nil {
		t.Fatal(err)
	}
	m2Repo := filepath.Join(tempHome, ".m2", "repository")
	gjfDir := filepath.Join(m2Repo, "com", "google", "googlejavaformat", "google-java-format", "1.25.2")
	if err := os.MkdirAll(gjfDir, 0o755); err != nil {
		t.Fatal(err)
	}
	gjfJarPath := filepath.Join(gjfDir, "google-java-format-1.25.2-all-deps.jar")
	if err := os.WriteFile(gjfJarPath, []byte("gjf jar content"), 0o644); err != nil {
		t.Fatal(err)
	}
	grpcDir := filepath.Join(m2Repo, "io", "grpc", "protoc-gen-grpc-java", "1.81.0")
	if err := os.MkdirAll(grpcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	grpcExePath := filepath.Join(grpcDir, "protoc-gen-grpc-java-1.81.0-linux-x86_64.exe")
	if err := os.WriteFile(grpcExePath, []byte("grpc exe content"), 0o755); err != nil {
		t.Fatal(err)
	}
	stubDir := filepath.Join(tmpDir, "bin")
	if err := os.MkdirAll(stubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mvnLogPath := filepath.Join(tmpDir, "mvn_invocations.log")
	mvnContent := fmt.Sprintf("#!/bin/sh\necho mvn \"$@\" >> %q\n", mvnLogPath)
	if err := os.WriteFile(filepath.Join(stubDir, "mvn"), []byte(mvnContent), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stubDir, "java"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", stubDir)
	tools := []*config.MavenTool{
		{
			Name:       "google-java-format",
			GroupID:    "com.google.googlejavaformat",
			ArtifactID: "google-java-format",
			Version:    "1.25.2",
			Classifier: "all-deps",
			Packaging:  "jar",
		},
		{
			Name:       "protoc-gen-java_grpc",
			GroupID:    "io.grpc",
			ArtifactID: "protoc-gen-grpc-java",
			Version:    "1.81.0",
			Classifier: "linux-x86_64",
			Packaging:  "exe",
		},
		{
			Name:      "protoc-gen-java_gapic",
			LocalPath: "sdk-platform-java/gapic-generator-java",
			MainClass: "com.google.api.generator.Main",
			Packaging: "jar",
		},
	}
	binDir := filepath.Join(tmpDir, "java_tools", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	libDir := filepath.Join(tmpDir, "java_tools", "lib")
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LIBRARIAN_BIN", tmpDir)
	if err := Install(t.Context(), tools, binDir, libDir); err != nil {
		t.Fatal(err)
	}
	mvnData, err := os.ReadFile(mvnLogPath)
	if err != nil {
		t.Fatal(err)
	}
	gotMvn := strings.TrimSpace(string(mvnData))
	gotLines := strings.Split(gotMvn, "\n")
	wantPrefixes := []string{
		"mvn -B -ntp dependency:get -Dartifact=com.google.googlejavaformat:google-java-format:1.25.2:jar:all-deps -Dtransitive=false",
		"mvn -B -ntp dependency:get -Dartifact=io.grpc:protoc-gen-grpc-java:1.81.0:exe:linux-x86_64 -Dtransitive=false",
		"mvn package -B -ntp -T 1.5C -DskipTests -Dcheckstyle.skip -Dclirr.skip -Denforcer.skip -Dfmt.skip " +
			"-pl sdk-platform-java/gapic-generator-java --also-make",
	}
	if len(gotLines) != len(wantPrefixes) {
		t.Fatalf("got %d mvn invocations, want %d:\n%s", len(gotLines), len(wantPrefixes), gotMvn)
	}
	httpFlags := strings.Join(mavenHTTPFlags, " ")
	for i, wantPrefix := range wantPrefixes {
		if !strings.HasPrefix(gotLines[i], wantPrefix) {
			t.Errorf("mvn invocation %d = %q, want prefix %q", i, gotLines[i], wantPrefix)
		}
		if !strings.Contains(gotLines[i], " "+httpFlags) {
			t.Errorf("mvn invocation %d = %q, want it to contain %q", i, gotLines[i], " "+httpFlags)
		}
	}
	for _, test := range []struct {
		name        string
		filename    string
		wantContent string
		wrapperName string
		wantFormat  string
	}{
		{
			name:        "google-java-format",
			filename:    "google-java-format-1.25.2-all-deps.jar",
			wantContent: "gjf jar content",
			wrapperName: "google-java-format",
			wantFormat:  "#!/bin/sh\nexec java -jar %q \"$@\"\n",
		},
		{
			name:        "protoc-gen-java_grpc",
			filename:    "protoc-gen-grpc-java-1.81.0-linux-x86_64.exe",
			wantContent: "grpc exe content",
			wrapperName: "protoc-gen-java_grpc",
			wantFormat:  "#!/bin/sh\nexec %q \"$@\"\n",
		},
		{
			name:        "protoc-gen-java_gapic",
			filename:    "gapic-generator-java-2.28.0-SNAPSHOT.jar",
			wantContent: "local gapic jar content",
			wrapperName: "protoc-gen-java_gapic",
			wantFormat:  "#!/bin/sh\nexec java -cp %q \"com.google.api.generator.Main\" \"$@\"\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			copiedPath := filepath.Join(libDir, test.filename)
			data, err := os.ReadFile(copiedPath)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(test.wantContent, string(data)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			wrapperPath := filepath.Join(binDir, test.wrapperName)
			wrapper, err := os.ReadFile(wrapperPath)
			if err != nil {
				t.Fatal(err)
			}
			wantWrapper := fmt.Sprintf(test.wantFormat, copiedPath)
			if diff := cmp.Diff(wantWrapper, string(wrapper)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParsePOM(t *testing.T) {
	tmpDir := t.TempDir()
	mockPOM := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <parent>
    <groupId>com.google.api.generator</groupId>
    <version>2.28.0-SNAPSHOT</version>
  </parent>
  <artifactId>gapic-generator-java</artifactId>
</project>`
	pomPath := filepath.Join(tmpDir, "pom.xml")
	if err := os.WriteFile(pomPath, []byte(mockPOM), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := parsePOM(pomPath)
	if err != nil {
		t.Fatal(err)
	}
	want := &pomProject{
		ArtifactID: "gapic-generator-java",
		Version:    "2.28.0-SNAPSHOT",
	}
	if diff := cmp.Diff(want.ArtifactID, got.ArtifactID); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(want.Version, got.Version); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestParsePOM_Error(t *testing.T) {
	tmpDir := t.TempDir()
	for _, test := range []struct {
		name    string
		pomPath string
		setup   func(t *testing.T)
		wantErr error
	}{
		{
			name:    "missing file error",
			pomPath: filepath.Join(tmpDir, "nonexistent.xml"),
			wantErr: errReadPOM,
		},
		{
			name:    "invalid XML syntax",
			pomPath: filepath.Join(tmpDir, "invalid.xml"),
			setup: func(t *testing.T) {
				if err := os.WriteFile(filepath.Join(tmpDir, "invalid.xml"), []byte("<project><invalid"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errParsePOM,
		},
		{
			name:    "missing artifactId or version",
			pomPath: filepath.Join(tmpDir, "empty.xml"),
			setup: func(t *testing.T) {
				if err := os.WriteFile(filepath.Join(tmpDir, "empty.xml"), []byte("<project></project>"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errInvalidPOM,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.setup != nil {
				test.setup(t)
			}
			_, err := parsePOM(test.pomPath)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("parsePOM() error = %v, wantErr = %v", err, test.wantErr)
			}
		})
	}
}

// TestRunMavenWithBackoff_RetrySucceeds verifies the Go retry loop retries
// failed invocations with a stubbed mvn and adds -U on retry attempts.
func TestRunMavenWithBackoff_RetrySucceeds(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script stub test on Windows")
	}
	stubDir := t.TempDir()
	logFile := filepath.Join(t.TempDir(), "mvn.log")
	createFlakyMavenStub(t, stubDir, logFile, 3)
	t.Setenv("PATH", stubDir+string(filepath.ListSeparator)+os.Getenv("PATH"))

	if err := runMavenWithBackoff(t.Context(), t.TempDir(), time.Millisecond, "dependency:get", "-Dartifact=example"); err != nil {
		t.Fatal(err)
	}
	got := readLines(t, logFile)
	want := []string{
		"mvn dependency:get -Dartifact=example",
		"mvn -U dependency:get -Dartifact=example",
		"mvn -U dependency:get -Dartifact=example",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// TestRunMavenWithBackoff_RetryExhausted verifies the Go retry loop stops
// after maxRetryAttempts and returns an error when a stubbed mvn keeps failing.
func TestRunMavenWithBackoff_RetryExhausted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script stub test on Windows")
	}
	stubDir := t.TempDir()
	logFile := filepath.Join(t.TempDir(), "mvn.log")
	createFlakyMavenStub(t, stubDir, logFile, 10)
	t.Setenv("PATH", stubDir+string(filepath.ListSeparator)+os.Getenv("PATH"))

	err := runMavenWithBackoff(t.Context(), t.TempDir(), time.Millisecond, "dependency:get", "-Dartifact=example")
	if err == nil {
		t.Fatal("runMavenWithBackoff() error = nil, want error")
	}
	got := len(readLines(t, logFile))
	if diff := cmp.Diff(maxRetryAttempts, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// TestRunMavenWithBackoff_ContextCanceled verifies the Go retry loop aborts
// immediately when the context is canceled or times out during backoff.
func TestRunMavenWithBackoff_ContextCanceled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script stub test on Windows")
	}
	for _, test := range []struct {
		name    string
		ctx     func(t *testing.T) context.Context
		wantErr error
	}{
		{
			name: "canceled before first attempt",
			ctx: func(t *testing.T) context.Context {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				return ctx
			},
			wantErr: context.Canceled,
		},
		{
			name: "deadline exceeded during backoff",
			ctx: func(t *testing.T) context.Context {
				ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
				t.Cleanup(cancel)
				return ctx
			},
			wantErr: context.DeadlineExceeded,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			stubDir := t.TempDir()
			testhelper.WriteExecutable(t, filepath.Join(stubDir, "mvn"), "#!/bin/sh\nexit 1\n")
			t.Setenv("PATH", stubDir+string(filepath.ListSeparator)+os.Getenv("PATH"))

			gotErr := runMavenWithBackoff(test.ctx(t), t.TempDir(), time.Hour, "dependency:get")
			if !errors.Is(gotErr, test.wantErr) {
				t.Errorf("runMavenWithBackoff() error = %v, want %v", gotErr, test.wantErr)
			}
		})
	}
}

// TestBackoffWait_ContextCanceled verifies the Go retry loop's backoff helper
// returns immediately when the context is canceled.
func TestBackoffWait_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	gotErr := backoffWait(ctx, time.Hour)
	if !errors.Is(gotErr, context.Canceled) {
		t.Errorf("backoffWait() error = %v, want %v", gotErr, context.Canceled)
	}
}

// TestInstall_Retry verifies install wires external downloads and local builds
// through the Go retry loop using a stubbed mvn.
func TestInstall_Retry(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script stub test on Windows")
	}
	for _, test := range []struct {
		name           string
		setup          func(t *testing.T, tmpDir string) *config.MavenTool
		wantRetryStart string
	}{
		{
			name: "external download",
			setup: func(t *testing.T, _ string) *config.MavenTool {
				tempHome := t.TempDir()
				t.Setenv("HOME", tempHome)
				gjfDir := filepath.Join(tempHome, ".m2", "repository", "com", "google", "googlejavaformat", "google-java-format", "1.25.2")
				if err := os.MkdirAll(gjfDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(gjfDir, "google-java-format-1.25.2-all-deps.jar"), []byte("gjf jar"), 0o644); err != nil {
					t.Fatal(err)
				}
				return &config.MavenTool{
					Name:       "google-java-format",
					GroupID:    "com.google.googlejavaformat",
					ArtifactID: "google-java-format",
					Version:    "1.25.2",
					Classifier: "all-deps",
					Packaging:  "jar",
				}
			},
			wantRetryStart: "mvn -U -B -ntp dependency:get ",
		},
		{
			name: "local build",
			setup: func(t *testing.T, tmpDir string) *config.MavenTool {
				t.Chdir(tmpDir)
				localMvnDir := filepath.Join(tmpDir, "sdk-platform-java", "gapic-generator-java")
				if err := os.MkdirAll(filepath.Join(localMvnDir, "target"), 0o755); err != nil {
					t.Fatal(err)
				}
				mockPOM := `<project xmlns="http://maven.apache.org/POM/4.0.0">
  <parent>
    <groupId>com.google.api.generator</groupId>
    <version>2.28.0-SNAPSHOT</version>
  </parent>
  <artifactId>gapic-generator-java</artifactId>
</project>`
				if err := os.WriteFile(filepath.Join(localMvnDir, "pom.xml"), []byte(mockPOM), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(localMvnDir, "target", "gapic-generator-java-2.28.0-SNAPSHOT.jar"), []byte("gapic jar"), 0o644); err != nil {
					t.Fatal(err)
				}
				return &config.MavenTool{
					Name:      "protoc-gen-java_gapic",
					LocalPath: "sdk-platform-java/gapic-generator-java",
					MainClass: "com.google.api.generator.Main",
					Packaging: "jar",
				}
			},
			wantRetryStart: "mvn -U package ",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			tool := test.setup(t, tmpDir)

			stubDir := filepath.Join(tmpDir, "stub")
			if err := os.MkdirAll(stubDir, 0o755); err != nil {
				t.Fatal(err)
			}
			logFile := filepath.Join(tmpDir, "mvn.log")
			createFlakyMavenStub(t, stubDir, logFile, 2)
			t.Setenv("PATH", stubDir+string(filepath.ListSeparator)+os.Getenv("PATH"))

			binDir := filepath.Join(tmpDir, "bin")
			libDir := filepath.Join(tmpDir, "lib")
			for _, dir := range []string{binDir, libDir} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := install(t.Context(), []*config.MavenTool{tool}, binDir, libDir, time.Millisecond); err != nil {
				t.Fatal(err)
			}
			lines := readLines(t, logFile)
			if len(lines) != 2 {
				t.Fatalf("got %d mvn invocations, want 2: %v", len(lines), lines)
			}
			if strings.HasPrefix(lines[0], "mvn -U ") {
				t.Errorf("first attempt unexpectedly passed -U: %q", lines[0])
			}
			if !strings.HasPrefix(lines[1], test.wantRetryStart) {
				t.Errorf("retry attempt = %q, want prefix %q", lines[1], test.wantRetryStart)
			}
		})
	}
}

func createFlakyMavenStub(t *testing.T, stubDir, logFile string, succeedOnAttempt int) {
	t.Helper()
	content := fmt.Sprintf(`#!/bin/sh
echo mvn "$@" >> %q
count=$(wc -l < %q)
if [ "$count" -lt %d ]; then
  echo "transient failure" >&2
  exit 1
fi
exit 0
`, logFile, logFile, succeedOnAttempt)
	testhelper.WriteExecutable(t, filepath.Join(stubDir, "mvn"), content)
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}
