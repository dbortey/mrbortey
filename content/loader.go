package content

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

type Loader struct {
	Dir string
}

func New(dir string) *Loader { return &Loader{Dir: dir} }

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	namePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

func (l *Loader) read(rel string, into any) error {
	b, err := os.ReadFile(filepath.Join(l.Dir, filepath.FromSlash(rel)))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, into); err != nil {
		return fmt.Errorf("content: parse %s: %w", rel, err)
	}
	return nil
}
