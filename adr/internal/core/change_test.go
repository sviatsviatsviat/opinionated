package core

import (
	"slices"
	"testing"
)

const store = "0001-store.md"

func TestAcceptedChanges(t *testing.T) {
	changes := []Change{{Name: store}, {Name: "notes.txt"}, {Name: "0002-Bad.md"}, {Name: "0003-gone.md", Deleted: true}}
	want := []Change{{Name: store}, {Name: "0003-gone.md", Deleted: true}}
	if got := AcceptedChanges(changes); !slices.Equal(got, want) {
		t.Fatalf("AcceptedChanges = %v, want %v", got, want)
	}
}

func TestChange_Warning(t *testing.T) {
	changed := Change{Name: store}.Warning("docs/decisions/0001-store.md")
	deleted := Change{Name: store, Deleted: true}.Warning("docs/decisions/0001-store.md")
	if changed != "docs/decisions/0001-store.md: the branch changed an accepted decision record, which may alter a decision without a new one" {
		t.Errorf("changed: %q", changed)
	}
	if deleted != "docs/decisions/0001-store.md: the branch deleted an accepted decision record, which may drop a decision that still holds" {
		t.Errorf("deleted: %q", deleted)
	}
}
