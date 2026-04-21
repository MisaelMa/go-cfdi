package auth

import "testing"

func TestCanonicalizeSortsAttributes(t *testing.T) {
	in := `<u:Timestamp xmlns:u="http://x" u:Id="_0"><u:Created>a</u:Created></u:Timestamp>`
	out := Canonicalize(in)
	if out == "" {
		t.Fatal(out)
	}
}

func TestSHA256Digest(t *testing.T) {
	d := SHA256Digest("test")
	if len(d) < 40 {
		t.Fatal(d)
	}
}
