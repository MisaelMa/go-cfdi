package opinion

import "errors"

var ErrNotImplemented = errors.New("sat/opinion: not implemented")

type OpinionCumplimiento struct{}

func NewOpinionCumplimiento() *OpinionCumplimiento { return &OpinionCumplimiento{} }
func (o *OpinionCumplimiento) Consultar(rfc string) (interface{}, error) {
	_ = rfc
	return nil, ErrNotImplemented
}
