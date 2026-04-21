package estado

import "errors"

var ErrNotImplemented = errors.New("cfdi/estado: not implemented")

type ConsultaParams struct {
	RfcEmisor   string
	RfcReceptor string
	Total       string
	UUID        string
}

type ConsultaResult struct {
	CodigoEstatus      string
	EsCancelable       string
	Estado             string
	EstatusCancelacion string
	ValidacionEFOS     string
	Activo             bool
	Cancelado          bool
	NoEncontrado       bool
}

func ConsultarEstado(params ConsultaParams) (ConsultaResult, error) {
	_ = params
	return ConsultaResult{}, ErrNotImplemented
}
