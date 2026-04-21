package xsd

import "errors"

var ErrNotImplemented = errors.New("cfdi/xsd: not implemented")

type Schema struct{}

func Load(path string) (*Schema, error) {
	_ = path
	return nil, ErrNotImplemented
}
