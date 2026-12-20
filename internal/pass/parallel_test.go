package pass

import (
	"testing"
	"time"
)

// A fake pass-cli with 8 vaults. Listing a vault's items takes 0.3s, and the
// vault called "Broken" fails. Fake data only.
const fakeAccount = `
case "$1 $2" in
  "vault list")
    printf '{"vaults": ['
    for v in V1 V2 V3 V4 V5 V6 V7; do printf '{"vault_id": "%s", "name": "%s"},' "$v" "$v"; done
    printf '{"vault_id": "B", "name": "Broken"}]}'
    ;;
  "item list")
    sleep 0.3
    if [ "$3" = "Broken" ]; then echo "vault unavailable" >&2; exit 1; fi
    printf '{"items": [{"id": "%s-1", "title": "Site in %s", "item_type": "Login"}]}' "$3" "$3"
    ;;
  *) exit 2 ;;
esac`

func TestFetchAllItemsParallel(t *testing.T) {
	fakeBinary(t, fakeAccount)

	start := time.Now()
	all, err := FetchAllItems()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("FetchAllItems: %v", err)
	}

	if len(all.Vaults) != 8 {
		t.Errorf("got %d vaults, want 8", len(all.Vaults))
	}
	if len(all.Items) != 7 {
		t.Errorf("got items for %d vaults, want 7", len(all.Items))
	}
	if got := all.Items["V3"]; len(got) != 1 || got[0].Title != "Site in V3" {
		t.Errorf("V3 items = %+v", got)
	}
	if len(all.Failed) != 1 || all.Failed[0] != "Broken" {
		t.Errorf("failed = %v, want [Broken]", all.Failed)
	}

	// One after another, 8 vaults at 0.3s each would take 2.4s. Four at a
	// time takes about 0.6s. Less than 0.55s would mean the cap of 4 isn't
	// being respected.
	if elapsed > 1500*time.Millisecond {
		t.Errorf("took %s; vaults aren't loading in parallel", elapsed)
	}
	if elapsed < 550*time.Millisecond {
		t.Errorf("took %s; more than %d vaults loaded at once", elapsed, maxParallel)
	}
	t.Logf("8 vaults loaded in %s", elapsed.Round(10*time.Millisecond))
}

func TestFetchAllItemsVaultListFails(t *testing.T) {
	fakeBinary(t, `echo "not logged in" >&2; exit 1`)
	if _, err := FetchAllItems(); err == nil {
		t.Fatal("expected an error when the vault list can't load")
	}
}
