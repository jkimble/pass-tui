package pass

import (
	"encoding/json"
	"testing"
)

// Made-up shapes and fake values only. The real layouts of non-login items
// aren't known, which is why the reader is tolerant.

func viewJSON(content string) []byte {
	return []byte(`{"item":{"id":"i1","share_id":"s1","content":{"title":"T","note":"","item_uuid":"u","content":` + content + `,"extra_fields":[]}}}`)
}

func fieldsOf(t *testing.T, content string) ItemContentInner {
	t.Helper()
	it, err := parseView(viewJSON(content))
	if err != nil {
		t.Fatal(err)
	}
	return it.Content.Content
}

func TestCardFields(t *testing.T) {
	c := fieldsOf(t, `{"CreditCard":{"cardholder_name":"Some One","card_type":"Visa","number":"4111111111111111","verification_number":"123","expiration_date":"2030-01","pin":"0000"}}`)
	if c.Kind != "CreditCard" || c.Login != nil {
		t.Fatalf("kind = %q", c.Kind)
	}
	want := []struct {
		label  string
		secret bool
	}{{"Cardholder name", false}, {"Card type", false}, {"Number", true}, {"Verification number", true}, {"Expiration date", false}, {"PIN", true}}
	if len(c.Fields) != len(want) {
		t.Fatalf("fields = %+v", c.Fields)
	}
	for i, w := range want {
		if c.Fields[i].Label != w.label || c.Fields[i].Secret != w.secret {
			t.Errorf("field %d = %+v, want %s secret=%v", i, c.Fields[i], w.label, w.secret)
		}
	}
	if f, ok := c.PrimarySecret(); !ok || f.Value != "4111111111111111" {
		t.Errorf("primary secret = %+v", f)
	}
}

func TestWifiAndNumbersOutsideCards(t *testing.T) {
	c := fieldsOf(t, `{"Wifi":{"ssid":"Home","password":"fake-wifi-pw","security":"WPA2"}}`)
	if c.Fields[0].Label != "SSID" || c.Fields[0].Secret || !c.Fields[1].Secret {
		t.Errorf("fields = %+v", c.Fields)
	}
	if f, _ := c.PrimarySecret(); f.Value != "fake-wifi-pw" {
		t.Errorf("primary secret = %q", f.Value)
	}
	id := fieldsOf(t, `{"Identity":{"full_name":"Some One","phone_number":"555","social_security_number":"000-00-0000","empty":"","nothing":null}}`)
	if len(id.Fields) != 3 || id.Fields[1].Secret || !id.Fields[2].Secret {
		t.Errorf("a phone number isn't secret, an SSN is; empty values are dropped: %+v", id.Fields)
	}
}

func TestCustomSectionsAndCamelCase(t *testing.T) {
	c := fieldsOf(t, `{"Custom":{"sections":[{"section_name":"S","fields":[{"field_name":"Account","field_type":"text","value":"abc"},{"field_name":"Code","field_type":"hidden","value":"xyz"},{"name":"Other","content":{"Hidden":"q"}}]}]}}`)
	if len(c.Fields) != 4 {
		t.Fatalf("fields = %+v", c.Fields)
	}
	if c.Fields[1].Label != "Account" || c.Fields[1].Secret || !c.Fields[2].Secret || !c.Fields[3].Secret || c.Fields[3].Value != "q" {
		t.Errorf("fields = %+v", c.Fields)
	}
	k := fieldsOf(t, `{"SshKey":{"privateKey":"-----BEGIN FAKE-----\nabc\n-----END FAKE-----","publicKey":"ssh-ed25519 AAAA fake"}}`)
	if k.Fields[0].Label != "Private key" || !k.Fields[0].Secret || k.Fields[1].Secret {
		t.Errorf("fields = %+v", k.Fields)
	}
}

func TestNoteAndNullContent(t *testing.T) {
	for _, content := range []string{`{"Note":null}`, `null`, `{}`, `{"Note":{}}`} {
		c := fieldsOf(t, content)
		if len(c.Fields) != 0 || c.Login != nil {
			t.Errorf("%s: fields = %+v", content, c.Fields)
		}
	}
}

func TestExtraFields(t *testing.T) {
	var f FieldList
	if err := json.Unmarshal([]byte(`[{"name":"Recovery code","type":"hidden","content":"fake"},{"name":"Plain","content":{"Text":"hi"}}]`), &f); err != nil {
		t.Fatal(err)
	}
	if len(f) != 2 || !f[0].Secret || f[1].Value != "hi" || f[1].Secret {
		t.Errorf("extra fields = %+v", f)
	}
}

func TestLoginStillTyped(t *testing.T) {
	c := fieldsOf(t, `{"Login":{"email":"a@example.com","username":"","password":"fake","urls":["https://example.com"],"totp_uri":"","passkeys":[],"autofill_urls":[]}}`)
	if c.Login == nil || c.Login.Password != "fake" || len(c.Fields) != 0 {
		t.Errorf("login = %+v, fields = %+v", c.Login, c.Fields)
	}
}
