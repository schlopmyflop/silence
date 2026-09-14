package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
)

const Path = ".silence/config.json"

type Config struct {
	Allow []string `json:"allow"`
}

func Load(fsys fs.FS) (Config, error) {
	data, err := fs.ReadFile(fsys, Path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", Path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var loaded Config
	if err := decoder.Decode(&loaded); err != nil {
		return Config{}, fmt.Errorf("%s: %w", Path, err)
	}

	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: unexpected data after the configuration", Path)
	}

	for _, prefix := range loaded.Allow {
		if prefix == "" {
			return Config{}, fmt.Errorf("%s: allow holds an empty prefix, which would allow every comment", Path)
		}
	}

	return loaded, nil
}
