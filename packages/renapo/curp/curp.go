// Package curp validates Mexican CURP identifiers and exposes RENAPO-related types (mirrors cfdi-node/renapo/curp).
package curp

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Mexican is a normalized person record from RENAPO-style responses.
type Mexican struct {
	CURP                  string
	FatherName            string
	MotherName            string
	Name                  string
	Gender                string
	Birthday              string
	State                 string
	StatusCURP            string
	PDF                   string
	Nationality           string
	ProbatoryDocument     any
	ProbatoryDocumentData map[string]string
}

var curpRe = regexp.MustCompile(`^[A-Z][AEIXOU][A-Z]{2}[0-9]{2}(0[1-9]|1[0-2])(0[1-9]|[12][0-9]|3[01])[HM](AS|BC|BS|CC|CS|CH|CL|CM|DF|DG|GT|GR|HG|JC|MC|MN|MS|NT|NL|OC|PL|QT|QR|SP|SL|SR|TC|TS|TL|VZ|YN|ZS|NE)[B-DF-HJ-NP-TV-Z]{3}[0-9A-Z][0-9]$`)

var forbiddenWords = []string{
	"BACA", "BAKA", "BUEI", "BUEY", "CACA", "CACO", "CAGA", "CAGO", "CAKA", "CAKO", "COGE", "COGI", "COJA", "COJE", "COJI", "COJO", "COLA", "CULO", "FALO", "FETO", "GETA", "GUEI", "GUEY", "JETA", "JOTO", "KACA", "KACO", "KAGA", "KAGO", "KAKA", "KAKO", "KOGE", "KOGI", "KOJA", "KOJE", "KOJI", "KOJO", "KOLA", "KULO", "LILO", "LOCA", "LOCO", "LOKA", "LOKO", "MAME", "MAMO", "MEAR", "MEAS", "MEON", "MIAR", "MION", "MOCO", "MOKO", "MULA", "MULO", "NACA", "NACO", "PEDA", "PEDO", "PENE", "PIPI", "PITO", "POPO", "PUTA", "PUTO", "QULO", "RATA", "ROBA", "ROBE", "ROBO", "RUIN", "SENO", "TETA", "VACA", "VAGA", "VAGO", "VAKA", "VUEI", "VUEY", "WUEI", "WUEY",
}

var validStates = map[string]struct{}{
	"AS": {}, "BC": {}, "BS": {}, "CC": {}, "CL": {}, "CM": {}, "CS": {}, "CH": {}, "DF": {}, "DG": {},
	"GT": {}, "GR": {}, "HG": {}, "JC": {}, "MC": {}, "MN": {}, "MS": {}, "NT": {}, "NL": {}, "OC": {},
	"PL": {}, "QT": {}, "QR": {}, "SP": {}, "SL": {}, "SR": {}, "TC": {}, "TS": {}, "TL": {}, "VZ": {},
	"YN": {}, "ZS": {}, "NE": {},
}

var curpValueMap = map[rune]int{
	'0': 0, '1': 1, '2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7, '8': 8, '9': 9,
	'A': 10, 'B': 11, 'C': 12, 'D': 13, 'E': 14, 'F': 15, 'G': 16, 'H': 17, 'I': 18, 'J': 19,
	'K': 20, 'L': 21, 'M': 22, 'N': 23, 'Ñ': 24, 'O': 25, 'P': 26, 'Q': 27, 'R': 28, 'S': 29,
	'T': 30, 'U': 31, 'V': 32, 'W': 33, 'X': 34, 'Y': 35, 'Z': 36,
}

// ErrNotImplemented indicates RENAPO HTTP integration is not wired yet.
var ErrNotImplemented = errors.New("renapo/curp: not implemented")

// BadCurpFormatError is returned for malformed CURP strings.
type BadCurpFormatError struct {
	CURP string
}

func (e *BadCurpFormatError) Error() string {
	return fmt.Sprintf("'%s' is an invalid curp", e.CURP)
}

// ParseInput normalizes: trim, upper, strip non-alphanumerics.
func ParseInput(input string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(input)) {
		if r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func checkDigit(curp17 string) string {
	sum := 0
	rs := []rune(curp17)
	for i := 0; i < len(rs); i++ {
		w := 18 - i
		sum += curpValueMap[rs[i]] * w
	}
	mod := sum % 10
	if mod == 0 {
		return "0"
	}
	return strconv.Itoa(10 - mod)
}

func hasForbiddenPrefix(s string) bool {
	if len(s) < 4 {
		return false
	}
	p := s[:4]
	for _, w := range forbiddenWords {
		if p == w {
			return true
		}
	}
	return false
}

func validateDate(curp string) bool {
	if len(curp) < 10 {
		return false
	}
	yy, _ := strconv.Atoi(curp[4:6])
	mm, _ := strconv.Atoi(curp[6:8])
	dd, _ := strconv.Atoi(curp[8:10])
	if mm < 1 || mm > 12 || dd < 1 || dd > 31 {
		return false
	}
	t := time.Date(2000+yy, time.Month(mm), dd, 0, 0, 0, 0, time.UTC)
	return t.Year() == 2000+yy && int(t.Month()) == mm && t.Day() == dd
}

func validateState(curp string) bool {
	if len(curp) < 13 {
		return false
	}
	st := curp[11:13]
	_, ok := validStates[st]
	return ok
}

// GetState returns the 2-letter estado code from a CURP or "0" if the pattern does not match.
func GetState(curp string) string {
	m := curpRe.FindStringSubmatch(ParseInput(curp))
	if len(m) > 3 && m[3] != "" {
		return m[3]
	}
	return "0"
}

// ValidateLocal only checks regex and forbidden prefix (loose check, mirrors partial Node behavior).
func ValidateLocal(input string) (curp string, ok bool) {
	c := ParseInput(input)
	if !curpRe.MatchString(c) || hasForbiddenPrefix(c) {
		return c, false
	}
	return c, true
}

// ValidationResult is the outcome of full local validation.
type ValidationResult struct {
	IsValid bool
	CURP    string
	Errors  []string
}

// Validate runs format, forbidden words, birth date, estado, and check digit.
func Validate(input string) ValidationResult {
	c := ParseInput(input)
	res := ValidationResult{CURP: c}
	if !curpRe.MatchString(c) {
		return res
	}
	if hasForbiddenPrefix(c) {
		return res
	}
	if !validateDate(c) {
		return res
	}
	if !validateState(c) {
		return res
	}
	want := checkDigit(c[:17])
	if len(c) < 18 || c[17:18] != want {
		return res
	}
	res.IsValid = true
	return res
}

// FindByCURP calls gob.mx RENAPO (not implemented in Go yet).
func FindByCURP(ctx context.Context, curp string) (*Mexican, error) {
	_ = ctx
	_ = curp
	return nil, ErrNotImplemented
}

// FindByDatos is a placeholder for name-based lookup.
func FindByDatos(ctx context.Context, params map[string]string) (*Mexican, error) {
	_ = ctx
	_ = params
	return nil, ErrNotImplemented
}
