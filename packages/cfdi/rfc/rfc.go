// Package rfc validates Mexican RFC identifiers and provides helpers matching cfdi-node/rfc.
package rfc

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// RFC pattern: 3–4 letters (incl. Ñ &), 6 date digits, 3 homoclave chars.
var rfcRegexp = regexp.MustCompile(`^([A-ZÑ&]{3,4})([0-9]{6})([A-Z0-9]{3})$`)

// Forbidden prefixes (first 4 chars of normalized RFC).
var forbiddenWord = []string{
	"BUEI", "BUEY", "CACA", "CACO", "CAGA", "CAGO", "CAKA", "CAKO", "COGE", "COJA", "COJE", "COJI", "COJO",
	"CULO", "FETO", "GUEY", "JOTO", "KACA", "KACO", "KAGA", "KAGO", "KOGE", "KOJO", "KAKA", "KULO", "MAME", "MAMO",
	"MEAR", "MEAS", "MEON", "MION", "MOCO", "MULA", "PEDA", "PEDO", "PENE", "PUTA", "PUTO", "QULO", "RATA", "RUIN",
}

var specialCases = map[string]string{
	"XEXX010101000": "foreign",
	"XAXX010101000": "generic",
}

var rfcTypeForLength = map[int]string{
	12: "company",
	13: "person",
}

var rfcValuesMap = map[rune]int{
	'0': 0, '1': 1, '2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7, '8': 8, '9': 9,
	'A': 10, 'B': 11, 'C': 12, 'D': 13, 'E': 14, 'F': 15, 'G': 16, 'H': 17, 'I': 18, 'J': 19,
	'K': 20, 'L': 21, 'M': 22, 'N': 23, '&': 24, 'O': 25, 'P': 26, 'Q': 27, 'R': 28, 'S': 29,
	'T': 30, 'U': 31, 'V': 32, 'W': 33, 'X': 34, 'Y': 35, 'Z': 36, ' ': 37, 'Ñ': 38,
}

// RfcValidationResult is returned by Validate.
type RfcValidationResult struct {
	IsValid bool
	Type    string
	Rfc     string
}

// ParseInput normalizes user input (uppercase, strip invalid chars).
func ParseInput(input string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(strings.ToUpper(input)) {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || r == 'Ñ' || r == '&' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// CheckDigit computes the SAT verification character for a 12- or 13-char base RFC.
func CheckDigit(input string) string {
	rfc := input
	if len(input) == 12 {
		rfc = " " + input
	}
	base := rfc[:len(rfc)-1]
	sum := 0
	rs := []rune(base)
	for i := len(rs) - 1; i >= 0; i-- {
		idx := len(rs) - i + 1
		sum += rfcValuesMap[rs[i]] * idx
	}
	mod := (11000 - sum) % 11
	if mod == 11 {
		return "0"
	}
	if mod == 10 {
		return "A"
	}
	return strconv.Itoa(mod)
}

// GetType returns logical RFC kind: foreign, generic, company, person.
func GetType(rfc string) string {
	n := ParseInput(rfc)
	if t, ok := specialCases[n]; ok {
		return t
	}
	if t, ok := rfcTypeForLength[len(n)]; ok {
		return t
	}
	return ""
}

// HasForbiddenWords reports whether the first four letters match a blocked prefix.
func HasForbiddenWords(rfc string) bool {
	n := ParseInput(rfc)
	if len(n) < 4 {
		return false
	}
	prefix := n[:4]
	for _, w := range forbiddenWord {
		if prefix == w {
			return true
		}
	}
	return false
}

func validateDate(rfc string) bool {
	if len(rfc) < 10 {
		return false
	}
	// Same as Node: slice(0,-3).slice(-6)
	dateStr := rfc[len(rfc)-9 : len(rfc)-3]
	year, _ := strconv.Atoi(dateStr[0:2])
	month, _ := strconv.Atoi(dateStr[2:4])
	day, _ := strconv.Atoi(dateStr[4:6])
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	t := time.Date(2000+year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if t.Year() != 2000+year || int(t.Month()) != month || t.Day() != day {
		return false
	}
	return true
}

func validateVerificationDigit(rfc string) bool {
	if len(rfc) < 1 {
		return false
	}
	got := rfc[len(rfc)-1:]
	want := CheckDigit(rfc)
	return got == want
}

// Validate runs full local validation (format, date, check digit, forbidden words).
func Validate(input string) RfcValidationResult {
	n := ParseInput(input)
	res := RfcValidationResult{Rfc: n, IsValid: false, Type: ""}
	if !rfcRegexp.MatchString(n) {
		return res
	}
	if !validateDate(n) || !validateVerificationDigit(n) || HasForbiddenWords(n) {
		return res
	}
	res.IsValid = true
	res.Type = GetType(n)
	return res
}

// InvalidRfcError is returned from Rfc.Of when the value is not valid.
type InvalidRfcError struct {
	Rfc string
}

func (e *InvalidRfcError) Error() string {
	return fmt.Sprintf("'%s' is not a valid RFC", e.Rfc)
}

// Rfc is a validated RFC string type.
type Rfc struct {
	value string
}

func specialRFCValues() []string {
	out := make([]string, 0, len(specialCases))
	for k := range specialCases {
		out = append(out, k)
	}
	return out
}

// Of parses and validates, or returns an error.
func Of(rfc string) (Rfc, error) {
	normalized := strings.TrimSpace(strings.ToUpper(rfc))
	for _, s := range specialRFCValues() {
		if normalized == s {
			return Rfc{value: normalized}, nil
		}
	}
	v := Validate(rfc)
	if !v.IsValid {
		return Rfc{}, &InvalidRfcError{Rfc: rfc}
	}
	return Rfc{value: v.Rfc}, nil
}

// Parse returns a validated Rfc or nil.
func Parse(rfc string) *Rfc {
	r, err := Of(rfc)
	if err != nil {
		return nil
	}
	return &r
}

// IsValid is a non-throwing check including special SAT RFCs.
func IsValid(rfc string) bool {
	normalized := strings.TrimSpace(strings.ToUpper(rfc))
	for _, s := range specialRFCValues() {
		if normalized == s {
			return true
		}
	}
	return Validate(rfc).IsValid
}

func (r Rfc) String() string { return r.value }

// Value returns the normalized RFC.
func (r Rfc) Value() string { return r.value }

const (
	vowels          = "AEIOU"
	letters         = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	homoclaveChars  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

func pickChar(set string) byte {
	return set[rand.IntN(len(set))]
}

func pad2(n int) string {
	return fmt.Sprintf("%02d", n)
}

func randomDateStr() string {
	year := rand.IntN(70) + 30
	month := rand.IntN(12) + 1
	dim := time.Date(1900+year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC).Day()
	day := rand.IntN(dim) + 1
	return pad2(year) + pad2(month) + pad2(day)
}

func randomHomoclave2() string {
	return string([]byte{pickChar(homoclaveChars), pickChar(homoclaveChars)})
}

func hasForbiddenPrefix(prefix string) bool {
	p := strings.ToUpper(prefix)
	if len(p) >= 4 {
		p = p[:4]
	}
	for _, w := range forbiddenWord {
		if len(p) >= 4 && p[:4] == w {
			return true
		}
	}
	return false
}

func personaFisicaPrefix() string {
	for {
		p := string([]byte{pickChar(letters), pickChar(vowels), pickChar(letters), pickChar(letters)})
		if !hasForbiddenPrefix(p) {
			return p
		}
	}
}

func personaMoralPrefix() string {
	for {
		p := string([]byte{pickChar(letters), pickChar(letters), pickChar(letters)})
		if !hasForbiddenPrefix(p + "A") {
			return p
		}
	}
}

// RfcFaker generates syntactically valid random RFCs (for tests).
type RfcFaker struct{}

// Persona returns a random 13-character person RFC.
func (RfcFaker) Persona() string {
	for {
		prefix := personaFisicaPrefix()
		date := randomDateStr()
		h2 := randomHomoclave2()
		base := prefix + date + h2
		digit := CheckDigit(base + "0")
		r := base + digit
		if len(r) == 13 {
			return r
		}
	}
}

// Moral returns a random 12-character company RFC.
func (RfcFaker) Moral() string {
	for {
		prefix := personaMoralPrefix()
		date := randomDateStr()
		h2 := randomHomoclave2()
		base := prefix + date + h2
		digit := CheckDigit(base + "0")
		r := base + digit
		if len(r) == 12 {
			return r
		}
	}
}

// ErrInvalidRfc is a sentinel for invalid RFC (optional use).
var ErrInvalidRfc = errors.New("rfc: invalid")
