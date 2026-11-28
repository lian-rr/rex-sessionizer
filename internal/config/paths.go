package config

import (
	"os"
	"path/filepath"
	"strings"
)

func ExpandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~") && (len(path) == 1 || path[1] == filepath.Separator) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = home + path[1:]
	}
	return os.ExpandEnv(path), nil
}

func isNotExist(err error) bool {
	return os.IsNotExist(err)
}
