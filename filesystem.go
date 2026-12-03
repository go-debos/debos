package debos

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// CleanPathAt returns path cleaned, resolved relative to at when it is not
// absolute.
func CleanPathAt(path, at string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(at, path)
}

// CleanPath returns path cleaned, resolved relative to the working directory
// when it is not absolute.
func CleanPath(path string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %w", err)
	}

	return CleanPathAt(path, cwd), nil
}

// CopyFile copies the file src to dst with the given mode, replacing dst
// atomically.
func CopyFile(src, dst string, mode os.FileMode) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", src, err)
	}
	defer func() {
		if closeErr := in.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to close %s: %w", src, closeErr))
		}
	}()
	tmp, err := os.CreateTemp(filepath.Dir(dst), "")
	if err != nil {
		return fmt.Errorf("failed to create temporary file for %s: %w", dst, err)
	}
	// Remove the temporary file if any later step fails. err is the named
	// result, so this sees the error from whichever return statement ran;
	// on success tmp has been renamed to dst and there is nothing to remove.
	defer func() {
		if err == nil {
			return
		}
		if removeErr := os.Remove(tmp.Name()); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to remove %s: %w", tmp.Name(), removeErr))
		}
	}()
	_, err = io.Copy(tmp, in)
	if err != nil {
		err = fmt.Errorf("failed to copy %s to %s: %w", src, tmp.Name(), err)
		if closeErr := tmp.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to close %s: %w", tmp.Name(), closeErr))
		}

		return err
	}
	if err = tmp.Chmod(mode); err != nil {
		err = fmt.Errorf("failed to chmod %s: %w", tmp.Name(), err)
		if closeErr := tmp.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to close %s: %w", tmp.Name(), closeErr))
		}

		return err
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("failed to close %s: %w", tmp.Name(), err)
	}

	if err = os.Rename(tmp.Name(), dst); err != nil {
		return fmt.Errorf("failed to rename %s to %s: %w", tmp.Name(), dst, err)
	}

	return nil
}

// CopySymlink creates a symlink at dst pointing to link, replacing an existing
// file or symlink at dst. Like CopyFile, it fails if dst is a directory.
func CopySymlink(link, dst string) (err error) {
	tmpFile, err := os.CreateTemp(filepath.Dir(dst), ".debos-link-")
	if err != nil {
		return fmt.Errorf("failed to create temporary file for %s: %w", dst, err)
	}
	tmp := tmpFile.Name()
	if err = tmpFile.Close(); err != nil {
		_ = os.Remove(tmp)

		return fmt.Errorf("failed to close %s: %w", tmp, err)
	}
	if err = os.Remove(tmp); err != nil {
		return fmt.Errorf("failed to remove %s: %w", tmp, err)
	}
	if err = os.Symlink(link, tmp); err != nil {
		return fmt.Errorf("failed to create symlink %s: %w", tmp, err)
	}
	defer func() {
		if err == nil {
			return
		}
		if removeErr := os.Remove(tmp); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("failed to remove %s: %w", tmp, removeErr))
		}
	}()

	if err = os.Rename(tmp, dst); err != nil {
		return fmt.Errorf("failed to rename %s to %s: %w", tmp, dst, err)
	}

	return nil
}

// CopyTree recursively copies the directory sourcetree to desttree.
func CopyTree(sourcetree, desttree string) error {
	walker := func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("failed to walk %s: %w", p, err)
		}

		suffix, _ := filepath.Rel(sourcetree, p)
		target := path.Join(desttree, suffix)
		switch info.Mode() & os.ModeType {
		case 0:
			err := CopyFile(p, target, info.Mode())
			if err != nil {
				return fmt.Errorf("failed to copy file %s: %w", p, err)
			}
		case os.ModeDir:
			if err := os.Mkdir(target, info.Mode()); err != nil && !errors.Is(err, os.ErrExist) {
				return fmt.Errorf("failed to create directory %s: %w", target, err)
			}
		case os.ModeSymlink:
			link, err := os.Readlink(p)
			if err != nil {
				return fmt.Errorf("failed to read symlink %s: %w", suffix, err)
			}
			if err := CopySymlink(link, target); err != nil {
				return fmt.Errorf("failed to copy symlink %s: %w", p, err)
			}
		default:
			return fmt.Errorf("file %s with mode %v not handled", p, info.Mode())
		}

		return nil
	}

	if err := filepath.Walk(sourcetree, walker); err != nil {
		return fmt.Errorf("failed to copy tree %s to %s: %w", sourcetree, desttree, err)
	}

	return nil
}

// RealPath returns the absolute path with all symbolic links resolved.
func RealPath(path string) (string, error) {
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate symlinks of %s: %w", path, err)
	}

	p, err = filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path of %s: %w", p, err)
	}

	return p, nil
}

// RestrictedPath joins dest to prefix and returns the result, or an error if
// it would lexically point outside of prefix. It does not resolve symlinks.
//
// Deprecated: use RootRelativePath and os.Root for traversal-resistant access.
func RestrictedPath(prefix, dest string) (string, error) {
	var err error
	destination := path.Join(prefix, dest)
	destination, err = filepath.Abs(destination)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path of %s: %w", destination, err)
	}
	base, err := filepath.Abs(prefix)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path of %s: %w", prefix, err)
	}
	relative, err := filepath.Rel(base, destination)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("resulting path points outside of prefix '%s': '%s'", prefix, destination)
	}

	return destination, nil
}

// RootRelativePath converts a recipe path to a local path suitable for os.Root.
func RootRelativePath(dest string) (string, error) {
	relative := filepath.Clean(strings.TrimLeft(dest, string(filepath.Separator)))
	if !filepath.IsLocal(relative) {
		return "", fmt.Errorf("path points outside of root: %s", dest)
	}

	return relative, nil
}

// CopyTreeInRoot copies sourcetree to a destination relative to root.
func CopyTreeInRoot(sourcetree string, root *os.Root, desttree string) error {
	err := filepath.Walk(sourcetree, func(p string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("failed to walk %s: %w", p, walkErr)
		}
		suffix, err := filepath.Rel(sourcetree, p)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", p, err)
		}
		target := filepath.Join(desttree, suffix)
		parent, err := root.Open(filepath.Dir(target))
		if err != nil {
			return fmt.Errorf("failed to open parent of %s: %w", target, err)
		}
		defer func() { _ = parent.Close() }()
		pinnedTarget := filepath.Join(fmt.Sprintf("/proc/self/fd/%d", parent.Fd()), filepath.Base(target))
		if info.IsDir() {
			if err := os.Mkdir(pinnedTarget, info.Mode()); err != nil && !errors.Is(err, os.ErrExist) {
				return fmt.Errorf("failed to create directory %s: %w", target, err)
			}
			dir, err := root.OpenRoot(target)
			if err != nil {
				return fmt.Errorf("failed to open directory %s: %w", target, err)
			}
			if err := dir.Close(); err != nil {
				return fmt.Errorf("failed to close directory %s: %w", target, err)
			}

			return nil
		}
		switch info.Mode() & os.ModeType {
		case 0:
			err = CopyFile(p, pinnedTarget, info.Mode())
		case os.ModeSymlink:
			var link string
			link, err = os.Readlink(p)
			if err == nil {
				err = CopySymlink(link, pinnedTarget)
			}
		default:
			return fmt.Errorf("file %s with mode %v not handled", p, info.Mode())
		}
		if err != nil {
			return fmt.Errorf("failed to copy %s: %w", p, err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to copy tree %s to %s: %w", sourcetree, desttree, err)
	}

	return nil
}

// MkdirAllInRoot creates a directory and its parents relative to root.
func MkdirAllInRoot(root *os.Root, name string, mode os.FileMode) error {
	if !filepath.IsLocal(name) {
		return fmt.Errorf("invalid root-relative directory %s", name)
	}
	if name == "." {
		return nil
	}
	if err := MkdirAllInRoot(root, filepath.Dir(name), mode); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", name, err)
	}
	if err := root.Mkdir(name, mode); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return fmt.Errorf("failed to create directory %s: %w", name, err)
		}
		info, statErr := root.Stat(name)
		if statErr != nil {
			return fmt.Errorf("failed to stat directory %s: %w", name, statErr)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", name)
		}
	}

	return nil
}
