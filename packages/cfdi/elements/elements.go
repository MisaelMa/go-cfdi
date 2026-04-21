package elements

import "errors"

var ErrNotImplemented = errors.New("cfdi/elements: not implemented")

type ComprobanteBuilder struct{}

func NewComprobanteBuilder() *ComprobanteBuilder { return &ComprobanteBuilder{} }
func (b *ComprobanteBuilder) Build() (string, error) { return "", ErrNotImplemented }
