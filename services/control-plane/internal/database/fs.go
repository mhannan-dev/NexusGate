package database

import "io/fs"

// mustSub returns a sub-filesystem; the directory is compiled in, so failure is a programming error.
func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
