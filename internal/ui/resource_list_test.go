package ui

import "testing"

func TestCycleAction(t *testing.T) {
	tests := []struct {
		in   Action
		want Action
	}{
		{ActionDelete, ActionKeep},
		{ActionKeep, ActionWhitelist},
		{ActionWhitelist, ActionDelete},
	}

	for _, tt := range tests {
		if got := cycleAction(tt.in); got != tt.want {
			t.Fatalf("cycleAction(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestActionString(t *testing.T) {
	if ActionDelete.String() != "Delete" {
		t.Fatalf("ActionDelete.String() = %q", ActionDelete.String())
	}
	if ActionKeep.String() != "Keep" {
		t.Fatalf("ActionKeep.String() = %q", ActionKeep.String())
	}
	if ActionWhitelist.String() != "Keep + Whitelist" {
		t.Fatalf("ActionWhitelist.String() = %q", ActionWhitelist.String())
	}
}

func TestNewResourceListDefaultsToDelete(t *testing.T) {
	m := NewResourceList("Images", []ResourceEntry{
		{Title: "alpine:latest", Description: "size=5MB"},
		{Title: "redis:7", Description: "size=120MB"},
	}, 80, 24)

	entries := m.Entries()
	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2", len(entries))
	}
	for i, entry := range entries {
		if entry.Action != ActionDelete {
			t.Fatalf("entries[%d].Action = %v, want Delete", i, entry.Action)
		}
	}
}

func TestResourceListSetSelectedAction(t *testing.T) {
	m := NewResourceList("Images", []ResourceEntry{
		{Title: "alpine:latest", Description: "size=5MB"},
	}, 80, 24)

	m.setSelectedAction(ActionWhitelist)
	if got := m.Entries()[0].Action; got != ActionWhitelist {
		t.Fatalf("action = %v, want Whitelist", got)
	}
}

func TestResourceListSetAllVisibleDelete(t *testing.T) {
	m := NewResourceList("Images", []ResourceEntry{
		{Title: "alpine:latest", Description: "size=5MB", Action: ActionKeep},
		{Title: "redis:7", Description: "size=120MB", Action: ActionWhitelist},
	}, 80, 24)

	m.setAllVisibleDelete()
	for i, entry := range m.Entries() {
		if entry.Action != ActionDelete {
			t.Fatalf("entries[%d].Action = %v, want Delete", i, entry.Action)
		}
	}
}

func TestActionBadge(t *testing.T) {
	if actionBadge(ActionDelete) == "" {
		t.Fatal("delete badge is empty")
	}
	if actionBadge(ActionKeep) == "" {
		t.Fatal("keep badge is empty")
	}
	if actionBadge(ActionWhitelist) == "" {
		t.Fatal("whitelist badge is empty")
	}
}
