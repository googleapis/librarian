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
	"context"
	"errors"
	"fmt"
	"os/exec"

	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
)

const clangFormatCommand = "clang-format"

// ErrMissingExecutable indicates that a required external C++ tool is missing from PATH.
var ErrMissingExecutable = errors.New("required executable not found in PATH")

// Install verifies that required C++ code formatting tools are installed and runnable.
func Install(ctx context.Context, _ *config.Tools) error {
	if _, err := exec.LookPath(clangFormatCommand); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrMissingExecutable, clangFormatCommand, err)
	}
	if _, err := command.Output(ctx, clangFormatCommand, "--version"); err != nil {
		return fmt.Errorf("verifying %s: %w", clangFormatCommand, err)
	}
	return nil
}
