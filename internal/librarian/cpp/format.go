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
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"

	"github.com/googleapis/librarian/internal/command"
	"github.com/googleapis/librarian/internal/config"
)

// clangFormatBatchSize caps arguments per clang-format invocation to stay well
// below OS ARG_MAX limits on large libraries such as Compute.
const clangFormatBatchSize = 128

// Format formats generated C++ GAPIC files in library with clang-format,
// removes trailing horizontal whitespace, and runs one convergence pass on
// modified files.
func Format(ctx context.Context, library *config.Library) error {
	files, err := collectGeneratedFiles(library)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}
	var styleArgs []string
	if library.Cpp != nil && library.Cpp.ClangFormatConfig != "" {
		styleArgs = append(styleArgs, "-style=file:"+library.Cpp.ClangFormatConfig)
	}
	before, err := snapshotFiles(files)
	if err != nil {
		return err
	}
	if err := runClangFormatBatches(ctx, styleArgs, files, clangFormatBatchSize); err != nil {
		return err
	}
	if err := stripTrailingWhitespaceFiles(files); err != nil {
		return err
	}
	changed, err := modifiedFiles(files, before)
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		return nil
	}
	if err := runClangFormatBatches(ctx, styleArgs, changed, clangFormatBatchSize); err != nil {
		return err
	}
	return stripTrailingWhitespaceFiles(changed)
}

func runClangFormatBatches(ctx context.Context, styleArgs, files []string, batchSize int) error {
	for start := 0; start < len(files); start += batchSize {
		end := min(start+batchSize, len(files))
		args := make([]string, 0, len(styleArgs)+1+(end-start))
		args = append(args, styleArgs...)
		args = append(args, "-i")
		args = append(args, files[start:end]...)
		if err := command.Run(ctx, clangFormatCommand, args...); err != nil {
			return fmt.Errorf("formatting C++ files with %s: %w", clangFormatCommand, err)
		}
	}
	return nil
}

func snapshotFiles(files []string) (map[string][sha256.Size]byte, error) {
	digests := make(map[string][sha256.Size]byte, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("reading %q: %w", file, err)
		}
		digests[file] = sha256.Sum256(data)
	}
	return digests, nil
}

func modifiedFiles(files []string, before map[string][sha256.Size]byte) ([]string, error) {
	var changed []string
	for _, file := range files {
		after, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("reading %q: %w", file, err)
		}
		if before[file] != sha256.Sum256(after) {
			changed = append(changed, file)
		}
	}
	return changed, nil
}

func stripTrailingWhitespaceFiles(files []string) error {
	for _, file := range files {
		info, err := os.Lstat(file)
		if err != nil {
			return fmt.Errorf("stat %q: %w", file, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %q is a symlink", ErrInvalidProductPath, file)
		}
		original, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("reading %q: %w", file, err)
		}
		cleaned := stripTrailingHorizontalWhitespace(original)
		if bytes.Equal(original, cleaned) {
			continue
		}
		if err := os.WriteFile(file, cleaned, info.Mode().Perm()); err != nil {
			return fmt.Errorf("writing %q: %w", file, err)
		}
	}
	return nil
}

func stripTrailingHorizontalWhitespace(data []byte) []byte {
	lines := bytes.Split(data, []byte("\n"))
	for i, line := range lines {
		lines[i] = bytes.TrimRight(line, " \t")
	}
	return bytes.Join(lines, []byte("\n"))
}
