// Package npm reads the package.json of an npm package.
package npm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Version returns the path of the package.json in dir and the version it has.
func Version(dir string) (path, version string, err error) {
	path = filepath.Join(dir, "package.json")
	source, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	var manifest struct{ Version string }
	if err := json.Unmarshal(source, &manifest); err != nil {
		return "", "", fmt.Errorf("%s: %w", path, err)
	}
	return path, manifest.Version, nil
}
