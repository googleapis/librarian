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
	"path/filepath"
	"runtime"
	"testing"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/testhelper"
)

func TestInstall(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, POSIX shell stub does not work")
	}
	bin := t.TempDir()
	testhelper.WriteExecutable(t, filepath.Join(bin, clangFormatCommand), "#!/bin/sh\necho 'clang-format version 19.1.0'\n")
	t.Setenv("PATH", bin)

	if err := Install(t.Context(), &config.Tools{}); err != nil {
		t.Fatal(err)
	}
}

func TestInstall_Error(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows, POSIX shell stub does not work")
	}
	t.Run("missing clang-format", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		gotErr := Install(t.Context(), nil)
		if !errors.Is(gotErr, ErrMissingExecutable) {
			t.Errorf("Install() error = %v, wantErr %v", gotErr, ErrMissingExecutable)
		}
	})

	t.Run("failing clang-format", func(t *testing.T) {
		bin := t.TempDir()
		testhelper.WriteExecutable(t, filepath.Join(bin, clangFormatCommand), "#!/bin/sh\necho 'broken' >&2\nexit 1\n")
		t.Setenv("PATH", bin)

		if gotErr := Install(t.Context(), nil); gotErr == nil {
			t.Error("Install() error = nil, want non-nil error")
		}
	})
}
