package schema

import "errors"

var ErrNotImplemented = errors.New("cfdi/schema: not implemented")

type CfdiSchema struct{}
type XSDLoader struct{}
type LoaderOptions struct{}

func NewXSDLoader(opt LoaderOptions) *XSDLoader { _ = opt; return &XSDLoader{} }
func (x *XSDLoader) Load(uri string) error { _ = uri; return ErrNotImplemented }
