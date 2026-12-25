// Package manifest reads the plugin.json that the binary and its plugin share.
package manifest

import "encoding/json"

// Version returns the version in the manifest, which the plugin and the binary share.
func Version(manifest []byte) (string, error) {
	var parsed struct{ Version string }
	err := json.Unmarshal(manifest, &parsed)
	return parsed.Version, err
}
