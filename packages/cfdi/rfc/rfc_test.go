package rfc

import "testing"

func TestSpecialRFC(t *testing.T) {
	if !IsValid("XAXX010101000") {
		t.Fatal("expected generic SAT RFC valid")
	}
	r, err := Of("XAXX010101000")
	if err != nil || r.String() != "XAXX010101000" {
		t.Fatal(err, r)
	}
}

func TestValidateInvalid(t *testing.T) {
	v := Validate("BAD")
	if v.IsValid {
		t.Fatal(v)
	}
}

func TestRfcFaker(t *testing.T) {
	var f RfcFaker
	for i := 0; i < 5; i++ {
		p := f.Persona()
		if !Validate(p).IsValid {
			t.Fatalf("invalid persona %s", p)
		}
		m := f.Moral()
		if !Validate(m).IsValid {
			t.Fatalf("invalid moral %s", m)
		}
	}
}

func TestCheckDigitKnown(t *testing.T) {
	// Algorithm smoke: non-empty digit
	d := CheckDigit("AAA010101AAA")
	if len(d) != 1 {
		t.Fatal(d)
	}
}
