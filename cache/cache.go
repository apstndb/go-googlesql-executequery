// Package cache resolves a safe, OS-appropriate cache directory
// for go-googlesql and ensures the engine is initialised.
//
// With go-googlesql v0.2.3+ (wasm2go), the engine is transpiled to
// pure Go source; there is no compilation cache or runtime mode to
// manage. Setup is a thin wrapper around googlesql.Init; the
// directory helpers remain in case future features need an on-disk
// cache.
package cache

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	googlesql "github.com/goccy/go-googlesql"
)

// rootDirName is the per-user cache subdirectory for this project.
const rootDirName = "go-googlesql-executequery"

// dependencyModulePath is the import path we extract a version
// from to key the cache subdir.
const dependencyModulePath = "github.com/goccy/go-googlesql"

// Default returns the canonical cache directory for the current user.
// The path is keyed by the linked go-googlesql module version so an
// upgrade gets a fresh cache.
//
//	macOS:   ~/Library/Caches/go-googlesql-executequery/<ver>
//	Linux:   $XDG_CACHE_HOME/go-googlesql-executequery/<ver>
//	         (~/.cache/... when XDG_CACHE_HOME is unset)
//	Windows: %LocalAppData%/go-googlesql-executequery/<ver>
func Default() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("resolve user cache dir: %w", err)
	}
	return filepath.Join(root, rootDirName, linkedVersion()), nil
}

// Resolve returns dir if non-empty, otherwise Default().
func Resolve(dir string) (string, error) {
	if dir != "" {
		return dir, nil
	}
	return Default()
}

// EnsureSafe creates dir (mode 0700) if missing, and refuses to use
// it if it already exists but is not a regular directory or is a
// symlink whose target lies outside the user cache root.
//
// Returns the canonical (symlink-resolved) directory on success.
func EnsureSafe(dir string) (string, error) {
	if dir == "" {
		return "", errors.New("empty cache directory")
	}
	if info, err := os.Lstat(dir); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := filepath.EvalSymlinks(dir)
			if err != nil {
				return "", fmt.Errorf("resolve symlink %q: %w", dir, err)
			}
			root, err := os.UserCacheDir()
			if err != nil {
				return "", fmt.Errorf("resolve user cache dir: %w", err)
			}
			absRoot, err := filepath.Abs(root)
			if err != nil {
				return "", fmt.Errorf("absolute path of cache root: %w", err)
			}
			absTarget, err := filepath.Abs(target)
			if err != nil {
				return "", fmt.Errorf("absolute path of cache target: %w", err)
			}
			if !isUnder(absTarget, absRoot) {
				return "", fmt.Errorf("cache directory %q is a symlink to %q, which lies outside %q (refusing to follow)", dir, absTarget, absRoot)
			}
			dir = target
		} else if !info.IsDir() {
			return "", fmt.Errorf("cache path %q exists but is not a directory", dir)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("stat %q: %w", dir, err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create cache dir %q: %w", dir, err)
	}
	return dir, nil
}

// Option configures Setup.
type Option func(*setupOptions)

type setupOptions struct {
	dir     string
	disable bool
}

// WithDir overrides the cache directory. An empty string means
// "use Default()". With wasm2go, the cache directory is not used
// for compilation caching; this option is retained for backward
// compatibility and future use.
func WithDir(dir string) Option {
	return func(o *setupOptions) { o.dir = dir }
}

// Disable suppresses the on-disk cache. With wasm2go, this is a
// no-op at the googlesql level; retained for backward compatibility.
func Disable() Option {
	return func(o *setupOptions) { o.disable = true }
}

// Setup ensures the cache directory exists (creating it if needed)
// and calls googlesql.Init() exactly once for this process.
//
// googlesql.Init is sync.Once-guarded so calling Setup more than
// once is a no-op.
//
// With go-googlesql v0.2.3+ (wasm2go), Init takes no arguments;
// compilation cache and compilation mode options no longer exist.
func Setup(opts ...Option) error {
	o := setupOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	if o.disable {
		return googlesql.Init()
	}
	// Resolve and ensure the cache directory even though wasm2go
	// doesn't use it — callers may expect the directory to exist.
	if _, err := Resolve(o.dir); err != nil {
		return err
	}
	return googlesql.Init()
}

// linkedVersion returns the version of dependencyModulePath as
// recorded in this binary's build info. Falls back to "unversioned"
// when build info is missing (e.g. running from a `go run` of a
// non-module file or in an unusual build context).
func linkedVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "unversioned"
	}
	for _, dep := range bi.Deps {
		if dep == nil {
			continue
		}
		if dep.Path == dependencyModulePath && dep.Version != "" {
			return sanitizeVersion(dep.Version)
		}
	}
	return "unversioned"
}

// sanitizeVersion converts a module version into a directory-safe
// segment. Module versions are already simple (vX.Y.Z[-pre][+meta]
// or pseudo-versions), so we mostly need to make sure no path
// separators sneak in.
func sanitizeVersion(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "unversioned"
	}
	v = filepath.Base(v)
	for _, c := range v {
		switch {
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '.' || c == '-' || c == '_' || c == '+':
		default:
			return "unversioned"
		}
	}
	return v
}

func isUnder(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	if strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
		return false
	}
	return true
}
