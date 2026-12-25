package editor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

const maxSnapshots = 20

var snapshotIDPattern = regexp.MustCompile(`^\d{8}-\d{6}-\d{3}$`)

// ErrInvalidSnapshot reports a snapshot id that is not in the generated format.
var ErrInvalidSnapshot = errors.New("editor: invalid snapshot id")

type Snapshot struct {
	ID       string    `json:"id"`
	Modified time.Time `json:"modifiedAt"`
}

func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (w Workspace) Save(target string, raw []byte) error {
	path, err := w.TargetPath(target)
	if err != nil {
		return err
	}
	if current, err := os.ReadFile(path); err == nil {
		if err := w.writeSnapshot(target, current); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (w Workspace) History(target string) ([]Snapshot, error) {
	if _, err := w.TargetPath(target); err != nil {
		return nil, err
	}
	dir := filepath.Join(w.BackupsDir, target)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Snapshot{}, nil
		}
		return nil, err
	}
	snapshots := make([]Snapshot, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !snapshotIDPattern.MatchString(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		snapshots = append(snapshots, Snapshot{ID: entry.Name(), Modified: info.ModTime()})
	}
	sort.Slice(snapshots, func(i, j int) bool { return snapshots[i].ID > snapshots[j].ID })
	return snapshots, nil
}

func (w Workspace) SnapshotBytes(target string, id string) ([]byte, error) {
	if _, err := w.TargetPath(target); err != nil {
		return nil, err
	}
	if !snapshotIDPattern.MatchString(id) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidSnapshot, id)
	}
	return os.ReadFile(filepath.Join(w.BackupsDir, target, id))
}

func (w Workspace) Restore(target string, id string) error {
	raw, err := w.SnapshotBytes(target, id)
	if err != nil {
		return err
	}
	return w.Save(target, raw)
}

func (w Workspace) writeSnapshot(target string, raw []byte) error {
	dir := filepath.Join(w.BackupsDir, target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	moment := time.Now().UTC()
	var id string
	for i := 0; i < 1000; i++ {
		moment = moment.Add(time.Duration(i) * time.Millisecond)
		id = moment.Format("20060102-150405") + fmt.Sprintf("-%03d", moment.Nanosecond()/1_000_000)
		if _, err := os.Stat(filepath.Join(dir, id)); os.IsNotExist(err) {
			break
		}
	}
	if err := os.WriteFile(filepath.Join(dir, id), raw, 0o644); err != nil {
		return err
	}
	return pruneSnapshots(dir)
}

func pruneSnapshots(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && snapshotIDPattern.MatchString(entry.Name()) {
			ids = append(ids, entry.Name())
		}
	}
	sort.Strings(ids)
	for len(ids) > maxSnapshots {
		if err := os.Remove(filepath.Join(dir, ids[0])); err != nil {
			return err
		}
		ids = ids[1:]
	}
	return nil
}
