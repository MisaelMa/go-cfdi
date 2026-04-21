package descarga

import "errors"

var ErrNotImplemented = errors.New("cfdi/descarga: not implemented")

type SatTokenLike interface{ Value() string }
type CredentialLike interface{}

type DescargaMasiva struct{}

func NewDescargaMasiva(token SatTokenLike, credential CredentialLike) *DescargaMasiva {
	_, _ = token, credential
	return &DescargaMasiva{}
}

func (d *DescargaMasiva) Solicitar(params interface{}) (interface{}, error) {
	_ = d
	_ = params
	return nil, ErrNotImplemented
}

func (d *DescargaMasiva) Verificar(idSolicitud string) (interface{}, error) {
	_ = d
	_ = idSolicitud
	return nil, ErrNotImplemented
}

func (d *DescargaMasiva) Descargar(idPaquete string) ([]byte, error) {
	_ = d
	_ = idPaquete
	return nil, ErrNotImplemented
}
