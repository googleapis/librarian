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

package librarian

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/fetch"
	"github.com/googleapis/librarian/internal/sources"
	"golang.org/x/sync/errgroup"
)

const (
	googleapisRepo = "github.com/googleapis/googleapis"
	discoveryRepo  = "github.com/googleapis/discovery-artifact-manager"
	protobufRepo   = "github.com/protocolbuffers/protobuf"
	showcaseRepo   = "github.com/googleapis/gapic-showcase"
)

var (
	// ErrMissingGoogleapisSource is returned when the googleapis source is missing.
	ErrMissingGoogleapisSource  = errors.New("must specify googleapis source")
	errConflictingSourceRef     = errors.New("source cannot specify both commit and version")
	errUnsupportedSourceVersion = errors.New("source does not support release version")

	showcaseRelease = fetch.Release{
		AssetPattern: "gapic-showcase-%s-protos.tar.gz",
		DestSubdir:   "schema",
		StripTopDir:  false,
	}
)

// LoadSources fetches all source repositories needed for generation in parallel.
// It returns a *sources.Sources struct with all directories populated.
func LoadSources(ctx context.Context, src *config.Sources) (*sources.Sources, error) {
	if src == nil || src.Googleapis == nil {
		return nil, ErrMissingGoogleapisSource
	}
	srcs := &sources.Sources{}
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		dir, err := fetchSource(ctx, src.Googleapis, googleapisRepo, nil)
		if err != nil {
			return err
		}
		if dir == "" {
			return ErrMissingGoogleapisSource
		}
		srcs.Googleapis = dir
		return nil
	})
	g.Go(func() error {
		dir, err := fetchSource(ctx, src.Conformance, protobufRepo, nil)
		if err != nil {
			return err
		}
		srcs.Conformance = dir
		return nil
	})
	g.Go(func() error {
		dir, err := fetchSource(ctx, src.Discovery, discoveryRepo, nil)
		if err != nil {
			return err
		}
		srcs.Discovery = dir
		return nil
	})
	g.Go(func() error {
		dir, err := fetchSource(ctx, src.Showcase, showcaseRepo, &showcaseRelease)
		if err != nil {
			return err
		}
		srcs.Showcase = dir
		return nil
	})
	if src.ProtobufSrc != nil {
		g.Go(func() error {
			dir, err := fetchSource(ctx, src.ProtobufSrc, protobufRepo, nil)
			if err != nil {
				return err
			}
			srcs.ProtobufSrc = filepath.Join(dir, src.ProtobufSrc.Subpath)
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return srcs, nil
}

func fetchSource(ctx context.Context, source *config.Source, repo string, release *fetch.Release) (string, error) {
	if source == nil {
		return "", nil
	}
	if source.Dir != "" {
		// use absolute dir to avoid issues with relative paths in protoc.
		absDir, err := filepath.Abs(source.Dir)
		if err != nil {
			return "", fmt.Errorf("failed to resolve absolute path for %s: %w", source.Dir, err)
		}
		return absDir, nil
	}
	if source.Commit != "" && source.Version != "" {
		return "", fmt.Errorf("%w: %s", errConflictingSourceRef, repo)
	}
	if source.Version != "" {
		if release == nil {
			return "", fmt.Errorf("%w: %s", errUnsupportedSourceVersion, repo)
		}
		dir, err := fetch.ReleaseArchive(ctx, repo, source.Version, source.SHA256, *release)
		if err != nil {
			return "", fmt.Errorf("failed to fetch %s release %s: %w", repo, source.Version, err)
		}
		return dir, nil
	}
	dir, err := fetch.Repo(ctx, repo, source.Commit, source.SHA256)
	if err != nil {
		return "", fmt.Errorf("failed to fetch %s: %w", repo, err)
	}
	return dir, nil
}
