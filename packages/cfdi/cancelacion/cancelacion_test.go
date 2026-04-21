package cancelacion

import (
	"strings"
	"testing"
)

func TestParseCancelarResponse(t *testing.T) {
	xml := `<s:Envelope><s:Body><Folio UUID="abc" EstatusUUID="201" CodEstatus="OK" Mensaje="done"/></s:Body></s:Envelope>`
	res, err := ParseCancelarResponse(xml)
	if err != nil {
		t.Fatal(err)
	}
	if res.UUID != "abc" || res.Estatus != EstatusCancelado {
		t.Fatalf("got %+v", res)
	}
}

func TestParseCancelarResponseFault(t *testing.T) {
	xml := `<s:Fault><faultstring>bad</faultstring></s:Fault>`
	_, err := ParseCancelarResponse(xml)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBuildCancelacionXML(t *testing.T) {
	x := BuildCancelacionXML(CancelacionParams{
		UUID:   "u1",
		Motivo: MotivoSinRelacion,
	}, "RFC1", "2020-01-01T00:00:00", "CERT", "SIG", "SN")
	if x == "" || !strings.Contains(x, "RFC1") || !strings.Contains(x, "u1") {
		t.Fatalf("unexpected xml: %s", x)
	}
}
