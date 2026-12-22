package osc

import (
	"fmt"
	"os"
	"path/filepath"
)

// openWorkdir opens the working directory as os.Root. Every access through the
// returned root refuses paths, '..' or symlinks, that lead out of the working
// directory. The caller must close the root.
func (cred *OSCCredentials) openWorkdir() (*os.Root, error) {
	absTempDir, err := filepath.Abs(cred.TempDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve working directory path: %w", err)
	}
	root, err := os.OpenRoot(absTempDir)
	if err != nil {
		return nil, fmt.Errorf("failed to open working directory: %w", err)
	}
	return root, nil
}

// workdirRel turns p, which is either absolute or relative to the working
// directory, into a path relative to the working directory. It refuses paths
// that lexically leave the working directory; symlinks are checked by os.Root
// when the path is opened.
func (cred *OSCCredentials) workdirRel(p string) (string, error) {
	absTempDir, err := filepath.Abs(cred.TempDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve working directory path: %w", err)
	}
	rel := p
	if filepath.IsAbs(p) {
		rel, err = filepath.Rel(absTempDir, filepath.Clean(p))
		if err != nil {
			return "", fmt.Errorf("path %s must be under the working directory %s", p, cred.TempDir)
		}
	}
	if !filepath.IsLocal(rel) && filepath.Clean(rel) != "." {
		return "", fmt.Errorf("path %s must be under the working directory %s", p, cred.TempDir)
	}
	return filepath.Clean(rel), nil
}

// workdirJoin joins the given elements to a path relative to the working
// directory, refusing elements which would leave it.
func (cred *OSCCredentials) workdirJoin(elem ...string) (string, error) {
	for _, e := range elem {
		if filepath.IsAbs(e) {
			return "", fmt.Errorf("absolute path %s not allowed", e)
		}
	}
	return cred.workdirRel(filepath.Join(elem...))
}

// openWorkdirDir opens the directory at p, absolute or relative to the
// working directory, as os.Root confined to the working directory. It returns
// the root of the directory and its absolute path, which is safe to use as
// working directory for external commands.
func (cred *OSCCredentials) openWorkdirDir(p string) (*os.Root, string, error) {
	rel, err := cred.workdirRel(p)
	if err != nil {
		return nil, "", err
	}
	return cred.openWorkdirRel(rel)
}

// openWorkdirRel opens rel, relative to the working directory, as os.Root.
func (cred *OSCCredentials) openWorkdirRel(rel string) (*os.Root, string, error) {
	wd, err := cred.openWorkdir()
	if err != nil {
		return nil, "", err
	}
	defer wd.Close()
	dir, err := wd.OpenRoot(rel)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", fmt.Errorf("directory does not exist: %s", rel)
		}
		return nil, "", fmt.Errorf("directory %s must be under the working directory %s: %w", rel, cred.TempDir, err)
	}
	return dir, filepath.Join(wd.Name(), rel), nil
}

// workdirPackageDir checks that project/package is a directory inside the
// working directory and returns its absolute path.
func (cred *OSCCredentials) workdirPackageDir(project, pkg string) (string, error) {
	rel, err := cred.workdirJoin(project, pkg)
	if err != nil {
		return "", err
	}
	dir, abs, err := cred.openWorkdirRel(rel)
	if err != nil {
		return "", err
	}
	dir.Close()
	return abs, nil
}
