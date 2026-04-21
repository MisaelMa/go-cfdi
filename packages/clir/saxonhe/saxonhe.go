package saxonhe

import "errors"

var ErrNotImplemented = errors.New("clir/saxonhe: not implemented")

type Transform struct{}

func (Transform) Apply(xml, xslt string) (string, error) {
	return "", ErrNotImplemented
}

type Query struct{}

func (Query) Run(xml, xpath string) (string, error) {
	return "", ErrNotImplemented
}
