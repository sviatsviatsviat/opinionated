package manifest

import "testing"

func TestVersion(t *testing.T) {
	if got, err := Version([]byte(`{"name": "conventional-commits", "version": "1.2.3"}`)); got != "1.2.3" || err != nil {
		t.Fatalf("Version = %q, %v", got, err)
	}
	if _, err := Version([]byte(`{`)); err == nil {
		t.Fatal("Version of invalid JSON has no error")
	}
}
