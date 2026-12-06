package db

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadMigrationsFromDir(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out[e.Name()] = string(b)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("aucune migration dans %s", dir)
	}
	return out, nil
}
