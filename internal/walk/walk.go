package walk

import (
	"io/fs"
	"strings"
)

var excluded = map[string]bool{
	"node_modules": true,
	"vendor":       true,
	"testdata":     true,
}

type File struct {
	Path    string
	Content string
}

func Skip(name string) bool {
	return excluded[name] || strings.HasPrefix(name, ".")
}

func Files(fsys fs.FS, match func(name string) bool) ([]File, error) {
	var out []File

	err := fs.WalkDir(fsys, ".", func(entryPath string, dir fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if dir.IsDir() {
			if entryPath != "." && Skip(dir.Name()) {
				return fs.SkipDir
			}

			return nil
		}

		if !match(dir.Name()) {
			return nil
		}

		data, readErr := fs.ReadFile(fsys, entryPath)
		if readErr != nil {
			return readErr
		}

		out = append(out, File{Path: entryPath, Content: string(data)})

		return nil
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}
