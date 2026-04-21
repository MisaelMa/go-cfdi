package catalogos

import "testing"

func TestFormaPagoListLength(t *testing.T) {
	if len(FormaPagoList) < 10 {
		t.Fatal("expected forma pago catalog")
	}
}

func TestRegimenFiscal601(t *testing.T) {
	if RegimenFiscalList[0].Value != 601 {
		t.Fatal(RegimenFiscalList[0])
	}
}
