package curp

import "testing"

func TestGetState(t *testing.T) {
	// Pattern-only sample; full Validate may still fail on check digit.
	s := GetState("AAAA000101HDFRRA09")
	if s != "DF" && s != "0" {
		t.Fatal(s)
	}
}

func TestValidateRejectsEmpty(t *testing.T) {
	v := Validate("")
	if v.IsValid || v.CURP != "" {
		t.Fatal(v)
	}
}

func TestValidateLocal(t *testing.T) {
	_, ok := ValidateLocal("!!!")
	if ok {
		t.Fatal("expected false")
	}
}
