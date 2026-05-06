package dbmodels

import (
	"github.com/micronetbd/file-sync-indexer/internal/path"
	"os"
	"strings"
)

type File struct {
	ID        string
	VersionID string
	Name      string
	Path      string
	Status    Status
	MatterID  *string
	IntakeID  *string
	Size      int
}

type FileData struct {
	ID        string
	VersionID string
	Name      string
	Path      string
	Parent    string
}

func (f *FileData) SafeName() string {
	name := path.SanitizeString(f.Name)
	if len(name) == 0 {
		return f.ID
	}
	return name
}

func (f *FileData) SafePath() string {
	if f.Path == "" {
		return ""
	}

	dirs := strings.Split(f.Path, string(os.PathSeparator))
	return path.SanitizeSlice(dirs)
}
