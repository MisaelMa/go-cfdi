package xml

import "errors"

var ErrNotImplemented = errors.New("cfdi/xml: not implemented")

type Serializer struct{}

func NewSerializer() *Serializer { return &Serializer{} }
func (s *Serializer) ToXML(v interface{}) ([]byte, error) { _ = v; return nil, ErrNotImplemented }
