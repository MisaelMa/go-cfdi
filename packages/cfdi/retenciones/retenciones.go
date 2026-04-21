package retenciones

import "errors"

var ErrNotImplemented = errors.New("cfdi/retenciones: not implemented")

type RetencionBuilder struct{}

func NewRetencionBuilder() *RetencionBuilder { return &RetencionBuilder{} }
func (b *RetencionBuilder) Build() (string, error) { return "", ErrNotImplemented }
