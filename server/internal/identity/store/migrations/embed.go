// Package migrations holds the goose migrations of the identity schema: the tables of authkit,
// and those of the work queue, which authkit does not know.
package migrations

import (
	"cmp"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	authkit "github.com/Chezrush/AREA/authkit/storage/postgres/migrations"
)

//go:embed *.sql
var queueFiles embed.FS

// FS is given to the identity migrate command.
func FS() fs.FS {
	return union{authkit.FS, queueFiles}
}

// union shows the files of several flat directories as one: goose reads a single fs.FS.
type union []fs.FS

// Open opens a file of the first directory that has name. The directory itself is only listed, by
// ReadDir: opening it would show the files of one directory.
func (u union) Open(name string) (fs.File, error) {
	if name == "." {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	for _, files := range u {
		file, err := files.Open(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("migrations: %w", err)
		}
		return file, nil
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// ReadDir lists the files of every directory, sorted by name.
func (u union) ReadDir(name string) ([]fs.DirEntry, error) {
	var all []fs.DirEntry
	for _, files := range u {
		entries, err := fs.ReadDir(files, name)
		if err != nil {
			return nil, fmt.Errorf("migrations: %w", err)
		}
		all = append(all, entries...)
	}
	slices.SortFunc(all, func(a, b fs.DirEntry) int { return cmp.Compare(a.Name(), b.Name()) })
	return all, nil
}
