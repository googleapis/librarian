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
	"bytes"
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"

	"github.com/googleapis/librarian/internal/command"
	"golang.org/x/sync/errgroup"
)

const formatBatchSize = 50

// Format runs clang-format in place on files and strips trailing horizontal
// whitespace from every line while preserving trailing newlines.
func Format(ctx context.Context, files ...string) error {
	if len(files) == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.GOMAXPROCS(0))
	for batch := range slices.Chunk(files, formatBatchSize) {
		g.Go(func() error {
			args := make([]string, 0, len(batch)+1)
			args = append(args, "-i")
			args = append(args, batch...)
			if err := command.Run(gctx, "clang-format", args...); err != nil {
				return fmt.Errorf("clang-format failed: %w", err)
			}
			for _, file := range batch {
				if err := gctx.Err(); err != nil {
					return err
				}
				if err := stripFileTrailingWhitespace(file); err != nil {
					return err
				}
			}
			return nil
		})
	}
	return g.Wait()
}

func stripFileTrailingWhitespace(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	cleaned := stripTrailingWhitespace(data)
	if bytes.Equal(cleaned, data) {
		return nil
	}
	return os.WriteFile(path, cleaned, info.Mode().Perm())
}

// stripTrailingWhitespace strips trailing spaces and tabs from each line while
// preserving line breaks and any trailing newline.
func stripTrailingWhitespace(data []byte) []byte {
	lines := bytes.Split(data, []byte("\n"))
	for i, line := range lines {
		lines[i] = bytes.TrimRight(line, " \t")
	}
	return bytes.Join(lines, []byte("\n"))
}
