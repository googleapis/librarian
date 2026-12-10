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
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestStripTrailingWhitespace(t *testing.T) {
	for _, test := range []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty input",
			in:   "",
			want: "",
		},
		{
			name: "strips spaces and tabs preserving trailing newline",
			in:   "// Comment   \n// \t \n  optional string a = 1;  \t\n",
			want: "// Comment\n//\n  optional string a = 1;\n",
		},
		{
			name: "preserves absence of trailing newline",
			in:   "line1  \nline2\t ",
			want: "line1\nline2",
		},
		{
			name: "preserves blank lines and leading indentation",
			in:   "  indented\n\n\tmore\n",
			want: "  indented\n\n\tmore\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := string(stripTrailingWhitespace([]byte(test.in)))
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("stripTrailingWhitespace() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFormat_NoFiles(t *testing.T) {
	// Empty PATH ensures clang-format is not invoked when no files are passed.
	t.Setenv("PATH", t.TempDir())
	if err := Format(t.Context()); err != nil {
		t.Fatalf("Format() with no files error = %v, want nil", err)
	}
}

func TestFormat_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Format(ctx, "ignored.proto"); err == nil {
		t.Fatal("Format() with canceled context expected error, got nil")
	}
}

func TestFormat_MissingClangFormat(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.proto")
	if err := os.WriteFile(file, []byte("syntax = \"proto3\";\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := Format(t.Context(), file); err == nil {
		t.Fatal("Format() without clang-format on PATH expected error, got nil")
	}
}

func TestFormat_FailingClangFormat(t *testing.T) {
	binDir := t.TempDir()
	fakeClangFormat := filepath.Join(binDir, "clang-format")
	script := "#!/bin/sh\necho 'formatting failed' >&2\nexit 1\n"
	if err := os.WriteFile(fakeClangFormat, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	file := filepath.Join(t.TempDir(), "test.proto")
	if err := os.WriteFile(file, []byte("syntax = \"proto3\";\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Format(t.Context(), file); err == nil {
		t.Fatal("Format() with failing clang-format expected error, got nil")
	}
}

func TestFormat_BatchesAndStripsTrailingWhitespace(t *testing.T) {
	binDir := t.TempDir()
	fakeClangFormat := filepath.Join(binDir, "clang-format")
	// Fake clang-format appends a formatted marker with trailing spaces and tabs
	// to each file argument passed after -i.
	script := `#!/bin/sh
if [ "$1" != "-i" ]; then
  echo "expected -i flag, got $1" >&2
  exit 1
fi
shift
for f in "$@"; do
  printf '// formatted   \n// \t\n%s' "$(cat "$f")" > "$f"
  printf '\n' >> "$f"
done
`
	if err := os.WriteFile(fakeClangFormat, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	outDir := t.TempDir()
	// Create more files than formatBatchSize to exercise batching and concurrency.
	const fileCount = formatBatchSize + 5
	files := make([]string, 0, fileCount)
	for i := range fileCount {
		p := filepath.Join(outDir, fmt.Sprintf("file_%03d.proto", i))
		if err := os.WriteFile(p, []byte(fmt.Sprintf("syntax = \"proto3\";   \nmessage M%d {}\t", i)), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
	}

	// Untouched sibling file must not be modified by Format.
	untouched := filepath.Join(outDir, "BUILD.bazel")
	untouchedContent := "# keep trailing spaces   \n"
	if err := os.WriteFile(untouched, []byte(untouchedContent), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Format(t.Context(), files...); err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	for i, p := range files {
		got, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf("// formatted\n//\nsyntax = \"proto3\";\nmessage M%d {}\n", i)
		if diff := cmp.Diff(want, string(got)); diff != "" {
			t.Errorf("file %s mismatch (-want +got):\n%s", p, diff)
		}
	}

	gotUntouched, err := os.ReadFile(untouched)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(untouchedContent, string(gotUntouched)); diff != "" {
		t.Errorf("untouched file was modified (-want +got):\n%s", diff)
	}
}
