package cli

import "testing"

func TestParseCheckItemsValid(t *testing.T) {
	input := []map[string]string{
		{
			"name":   "git-version",
			"status": "ok",
			"detail": "git version 2.x",
		},
	}

	items := parseCheckItems(input)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Name != "git-version" || items[0].Status != "ok" {
		t.Fatalf("unexpected parsed item: %#v", items[0])
	}
}

func TestParseCheckItemsInvalidInput(t *testing.T) {
	input := []any{"invalid"}
	items := parseCheckItems(input)
	if len(items) != 0 {
		t.Fatalf("expected empty result for invalid input, got %d", len(items))
	}
}
