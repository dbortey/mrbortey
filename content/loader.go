package content

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

type Loader struct {
	Dir string
	FS  fs.FS
}

func New(dir string) *Loader {
	if dir == "" {
		return &Loader{FS: embeddedFiles}
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return &Loader{FS: embeddedFiles}
	}
	return &Loader{Dir: dir}
}

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	namePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

func (l *Loader) read(rel string, into any) error {
	var b []byte
	var err error
	if l.FS != nil {
		b, err = fs.ReadFile(l.FS, filepath.ToSlash(rel))
	} else {
		b, err = os.ReadFile(filepath.Join(l.Dir, filepath.FromSlash(rel)))
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, into); err != nil {
		return fmt.Errorf("content: parse %s: %w", rel, err)
	}
	return nil
}
