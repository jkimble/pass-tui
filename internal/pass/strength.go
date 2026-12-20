package pass

import (
	"fmt"
	"math"
	"unicode"
)

// Strength estimates are calculated here instead of with `pass-cli password
// score`, which only takes the password as a command-line argument, where
// other users on the machine could see it.

// eff wordlist size; Proton's passphrases draw words from a list this size.
const passphraseWordlist = 7776

// RandomStrength estimates a random password's strength from its length and
// the kinds of characters it uses.
func RandomStrength(pw string) string {
	var lower, upper, digit, symbol bool
	n := 0
	for _, r := range pw {
		n++
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		default:
			symbol = true
		}
	}
	pool := 0
	if lower {
		pool += 26
	}
	if upper {
		pool += 26
	}
	if digit {
		pool += 10
	}
	if symbol {
		pool += 32
	}
	if pool == 0 {
		return Rating(0)
	}
	return Rating(float64(n) * math.Log2(float64(pool)))
}

// PassphraseStrength estimates a generated passphrase's strength from its
// word count.
func PassphraseStrength(words int) string {
	return Rating(float64(words) * math.Log2(passphraseWordlist))
}

// Rating turns bits of entropy into a label like "Strong (about 128 bits)".
func Rating(bits float64) string {
	label := "Weak"
	switch {
	case bits >= 80:
		label = "Strong"
	case bits >= 60:
		label = "Good"
	}
	return fmt.Sprintf("%s (about %d bits)", label, int(bits))
}
