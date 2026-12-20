package pass

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Fake data and a fake pass-cli only.

func TestNoteTemplateJSON(t *testing.T) {
	data, err := noteTemplateJSON("Fake note", "")
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	// Same keys as `pass-cli item create note --get-template`.
	for _, k := range []string{"title", "note", "extra_fields"} {
		if _, ok := got[k]; !ok {
			t.Errorf("missing key %q", k)
		}
	}
	if got["title"] != "Fake note" || got["note"] != nil {
		t.Errorf("got %v", got)
	}
}

func TestCreateNoteUsesStdin(t *testing.T) {
	// The fake prints its arguments, then whatever arrived on stdin.
	fakeBinary(t, `echo "$@"; cat`)
	out, err := runWithInput(5*time.Second, mustNote(t), "item", "create", "note")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "secret words") {
		t.Errorf("note text should arrive on stdin, got %q", out)
	}
	if err := CreateNote("Fake Vault", "t", "secret words"); err != nil {
		t.Fatal(err)
	}
}

func TestTrashArgs(t *testing.T) {
	fakeBinary(t, `case "$*" in *untrash*--share-id=s1*--item-id=i1*) exit 0;; *--filter-state=trashed*) echo '{"items":[{"id":"i1","title":"Old","item_type":"Login","state":"Trashed"}]}';; *) echo "bad args: $*" >&2; exit 1;; esac`)
	items, err := FetchTrashedItems("Fake Vault")
	if err != nil || len(items) != 1 || items[0].Content.Title != "Old" {
		t.Fatalf("items = %v, err = %v", items, err)
	}
	if err := UntrashItem("s1", "i1"); err != nil {
		t.Fatal(err)
	}
}

func mustNote(t *testing.T) []byte {
	data, err := noteTemplateJSON("t", "secret words")
	if err != nil {
		t.Fatal(err)
	}
	return data
}
