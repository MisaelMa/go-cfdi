package pacs

import "errors"

var ErrNotImplemented = errors.New("sat/pacs: not implemented")

type PacProviderType string

type TimbradoRequest struct{}
type TimbradoResult struct{}
type PacConfig struct{}
type ConsultaEstatusResult struct{}
type CancelacionPacResult struct{}

type PacProvider interface {
	Timbrar(req TimbradoRequest) (TimbradoResult, error)
}

type FinkokProvider struct{}

func (FinkokProvider) Timbrar(req TimbradoRequest) (TimbradoResult, error) {
	_ = req
	return TimbradoResult{}, ErrNotImplemented
}
