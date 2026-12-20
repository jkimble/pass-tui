package pass

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// Field is one detail of an item that isn't a login field, such as a card
// number or a Wi-Fi network name. Only the login format is known for sure,
// so other item types are read generically: every value is kept, in the
// order pass-cli gives them, and secret-looking ones are marked.
type Field struct {
	Key    string // the JSON key, e.g. "cardholder_name"
	Label  string // for display, e.g. "Cardholder name"
	Value  string
	Secret bool // hide until revealed, and clear from the clipboard
}

// ItemContentInner is `content.content` in `item view` output: one key naming
// the item type ("Login", or another such as a card or Wi-Fi network) whose
// value holds the type's fields.
type ItemContentInner struct {
	Login  *LoginContent
	Kind   string  // the type key, e.g. "Login"
	Fields []Field // the fields of any type other than Login
}

func (c *ItemContentInner) UnmarshalJSON(b []byte) error {
	*c = ItemContentInner{}
	v, err := decodeOrdered(b)
	if err != nil {
		return err
	}
	obj, ok := v.(object)
	if !ok {
		return nil // null or something unexpected: no details
	}
	for _, kv := range obj {
		c.Kind = kv.key
		if kv.key == "Login" {
			var l LoginContent
			if err := json.Unmarshal(kv.raw, &l); err != nil {
				return fmt.Errorf("login content: %w", err)
			}
			c.Login = &l
		} else {
			c.Fields = flatten(kv.value, kv.key, "")
		}
		break // only one type key is expected
	}
	return nil
}

// FieldList is a list of custom fields, such as `extra_fields`, read with
// the same tolerance as other item types.
type FieldList []Field

func (f *FieldList) UnmarshalJSON(b []byte) error {
	v, err := decodeOrdered(b)
	if err != nil {
		return err
	}
	*f = flatten(v, "", "")
	return nil
}

// PrimarySecret is the value `c` copies for an item that isn't a login: its
// password, card number or private key, else its first secret field.
func (c ItemContentInner) PrimarySecret() (Field, bool) {
	for _, want := range []string{"password", "number", "card_number", "private_key", "privatekey"} {
		for _, f := range c.Fields {
			if f.Secret && normKey(f.Key) == normKey(want) && f.Value != "" {
				return f, true
			}
		}
	}
	for _, f := range c.Fields {
		if f.Secret && f.Value != "" {
			return f, true
		}
	}
	return Field{}, false
}

// ----- generic reading -----

// object is a JSON object with its keys in their original order.
type object []member

type member struct {
	key   string
	value any
	raw   json.RawMessage
}

// decodeOrdered decodes JSON like json.Unmarshal into any, except objects
// become object, keeping key order.
func decodeOrdered(b []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	return decodeValue(dec, b)
}

func decodeValue(dec *json.Decoder, src []byte) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			var obj object
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, _ := kt.(string)
				start := dec.InputOffset()
				val, err := decodeValue(dec, src)
				if err != nil {
					return nil, err
				}
				raw := bytes.TrimLeft(src[start:dec.InputOffset()], " \t\r\n:")
				obj = append(obj, member{key: key, value: val, raw: json.RawMessage(raw)})
			}
			_, err := dec.Token() // }
			return obj, err
		case '[':
			var arr []any
			for dec.More() {
				val, err := decodeValue(dec, src)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			_, err := dec.Token() // ]
			return arr, err
		}
	}
	return tok, nil // string, json.Number, bool or nil
}

// flatten turns a decoded value into fields. kind is the item type key and
// key the JSON key the value sits under.
func flatten(v any, kind, key string) []Field {
	switch t := v.(type) {
	case nil:
		return nil
	case object:
		if f, ok := customField(t); ok {
			if f.Value == "" {
				return nil
			}
			return []Field{f}
		}
		var out []Field
		for _, kv := range t {
			out = append(out, flatten(kv.value, kind, kv.key)...)
		}
		return out
	case []any:
		var scalars []string
		var out []Field
		for _, e := range t {
			if s, ok := scalar(e); ok {
				if s != "" {
					scalars = append(scalars, s)
				}
				continue
			}
			out = append(out, flatten(e, kind, key)...)
		}
		if len(scalars) > 0 {
			out = append([]Field{newField(kind, key, strings.Join(scalars, ", "))}, out...)
		}
		return out
	default:
		s, _ := scalar(t)
		if s == "" || key == "" || skipKey(key) {
			return nil
		}
		return []Field{newField(kind, key, s)}
	}
}

// customField reads the shapes custom fields come in: a name ("field_name"
// or "name"), a type ("field_type" or "type") and a value ("value" or
// "content"), where the content may itself be {"Type": value}.
func customField(obj object) (Field, bool) {
	var name, typ string
	var val any
	hasName, hasVal := false, false
	for _, kv := range obj {
		switch kv.key {
		case "field_name", "name":
			name, _ = scalar(kv.value)
			hasName = true
		case "field_type", "type":
			typ, _ = scalar(kv.value)
		case "value", "content":
			val = kv.value
			hasVal = true
		}
	}
	if !hasName || !hasVal {
		return Field{}, false
	}
	if inner, ok := val.(object); ok && len(inner) == 1 {
		if typ == "" {
			typ = inner[0].key
		}
		val = inner[0].value
	}
	s, _ := scalar(val)
	lt := strings.ToLower(typ)
	return Field{
		Key:    name,
		Label:  name,
		Value:  s,
		Secret: lt == "hidden" || lt == "totp" || isSecretKey("", name),
	}, true
}

func newField(kind, key, value string) Field {
	return Field{Key: key, Label: humanize(key), Value: value, Secret: isSecretKey(kind, key)}
}

func scalar(v any) (string, bool) {
	switch t := v.(type) {
	case nil:
		return "", true
	case string:
		return t, true
	case json.Number:
		return t.String(), true
	case bool:
		if t {
			return "Yes", true
		}
		return "No", true
	}
	return "", false
}

// normKey lowercases a key and drops underscores, so "privateKey" and
// "private_key" match.
func normKey(k string) string {
	return strings.ReplaceAll(strings.ToLower(k), "_", "")
}

// skipKey is for internal values that mean nothing to a person.
func skipKey(k string) bool {
	switch normKey(k) {
	case "itemuuid", "id", "uuid":
		return true
	}
	return false
}

// isSecretKey reports whether a field should be hidden. "number" is only a
// secret on cards, where it's the card number.
func isSecretKey(kind, key string) bool {
	k := normKey(key)
	for _, s := range []string{"password", "privatekey", "cvv", "verificationnumber", "securitycode", "socialsecuritynumber", "passportnumber", "licensenumber", "totp", "secret"} {
		if strings.Contains(k, s) {
			return true
		}
	}
	switch k {
	case "pin":
		return true
	case "number", "cardnumber":
		return strings.Contains(normKey(kind), "card")
	}
	return false
}

// humanize turns "cardholder_name" or "cardholderName" into
// "Cardholder name", keeping known abbreviations in capitals.
func humanize(key string) string {
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
			cur = nil
		}
	}
	for i, r := range key {
		switch {
		case r == '_' || r == '-' || r == ' ':
			flush()
		case unicode.IsUpper(r) && i > 0:
			flush()
			cur = append(cur, r)
		default:
			cur = append(cur, r)
		}
	}
	flush()
	abbrev := map[string]string{"ssid": "SSID", "cvv": "CVV", "pin": "PIN", "url": "URL", "urls": "URLs", "totp": "TOTP", "uri": "URI", "ssh": "SSH", "zip": "ZIP", "id": "ID"}
	for i, w := range words {
		if a, ok := abbrev[w]; ok {
			words[i] = a
		} else if i == 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
