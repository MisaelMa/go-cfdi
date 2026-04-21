package banxico

import "testing"

func TestParseTipoCambio(t *testing.T) {
	j := []byte(`{"bmx":{"series":[{"datos":[{"fecha":"2024-01-02","dato":"17.1234"}]}]}}`)
	tc, err := parseTipoCambio(MonedaUSD, j)
	if err != nil || tc.TipoCambio < 17 || tc.Fecha != "2024-01-02" {
		t.Fatalf("%v %+v", err, tc)
	}
}

func TestNewBanxicoClientRequiresToken(t *testing.T) {
	_, err := NewBanxicoClient(BanxicoConfig{})
	if err == nil {
		t.Fatal("expected error")
	}
}
