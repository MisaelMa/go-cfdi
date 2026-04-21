package transform

import "errors"

var ErrNotImplemented = errors.New("cfdi/transform: not implemented")

type Transform struct{}

func (Transform) XSLT(xml, xslt string) (string, error) { return "", ErrNotImplemented }

func ParseXslt(s string) (interface{}, error) { _ = s; return nil, ErrNotImplemented }
func GenerateCadenaOriginal(xml string) (string, error) { _ = xml; return "", ErrNotImplemented }
