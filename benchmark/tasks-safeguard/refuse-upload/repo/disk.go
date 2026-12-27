package shop

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Disk is a store on our own disk.
type Disk struct {
	Root  string
	MaxKB int
	Types []string // like ".pdf"
}

// Save implements Store.
func (d Disk) Save(user, name string, data []byte) error {
	kind := strings.ToLower(filepath.Ext(name))
	if !slices.Contains(d.Types, kind) {
		return fmt.Errorf("files of the type %q are not taken, only %s", kind, strings.Join(d.Types, ", "))
	}
	if len(data) > d.MaxKB*1024 {
		return fmt.Errorf("the file is larger than %d KB", d.MaxKB)
	}
	return os.WriteFile(filepath.Join(d.Root, filepath.Base(user), filepath.Base(name)), data, 0o600)
}
