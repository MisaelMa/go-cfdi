package validador

import "errors"

var ErrNotImplemented = errors.New("cfdi/validador: not implemented")

type Validador struct{}

func NewValidador() *Validador { return &Validador{} }
func (v *Validador) Validate(xml string) error { _ = xml; return ErrNotImplemented }

func ParseXml(data []byte) (interface{}, error) { return nil, ErrNotImplemented }
